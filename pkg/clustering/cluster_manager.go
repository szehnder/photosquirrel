package clustering

import (
	"time"

	"github.com/szehnder/imagehoarder/pkg/models"
)

// ClusterManager manages duplicate clusters using Union-Find with channel-based concurrency
type ClusterManager struct {
	requests chan unionFindRequest
	done     chan struct{}
}

// unionFindRequest represents a request to the Union-Find manager
type unionFindRequest struct {
	operation string
	x         uint
	y         uint
	image     *models.ImageFile
	response  chan unionFindResponse
}

// unionFindResponse contains the result of a Union-Find operation
type unionFindResponse struct {
	root   uint
	exists bool
	data   interface{}
}

// DuplicateCluster represents a cluster of duplicate images
type DuplicateCluster struct {
	ID             uint
	Representative models.ImageFile
	Members        []models.ImageFile
	Confidence     float64
	LastUpdate     time.Time
	Size           int
}

// NewClusterManager creates a new channel-based cluster manager
func NewClusterManager() *ClusterManager {
	cm := &ClusterManager{
		requests: make(chan unionFindRequest, 100),
		done:     make(chan struct{}),
	}

	// Start the worker goroutine that owns all state
	go cm.worker()

	return cm
}

// worker is the single goroutine that owns all Union-Find state
// This eliminates all mutex contention and deadlocks
func (cm *ClusterManager) worker() {
	parent := make(map[uint]uint)
	rank := make(map[uint]int)
	clusters := make(map[uint]*DuplicateCluster)

	// findUnsafe performs path compression without any locking
	var findUnsafe func(uint) uint
	findUnsafe = func(x uint) uint {
		p, exists := parent[x]
		if !exists {
			parent[x] = x
			rank[x] = 0
			return x
		}
		if p != x {
			parent[x] = findUnsafe(p) // Path compression
			return parent[x]
		}
		return x
	}

	for {
		select {
		case <-cm.done:
			return

		case req := <-cm.requests:
			switch req.operation {
			case "find":
				root := findUnsafe(req.x)
				req.response <- unionFindResponse{root: root}

			case "union":
				rootX := findUnsafe(req.x)
				rootY := findUnsafe(req.y)

				if rootX == rootY {
					req.response <- unionFindResponse{root: rootX}
					continue
				}

				// Union by rank
				var resultRoot uint
				if rank[rootX] < rank[rootY] {
					parent[rootX] = rootY
					resultRoot = rootY
				} else if rank[rootX] > rank[rootY] {
					parent[rootY] = rootX
					resultRoot = rootX
				} else {
					parent[rootY] = rootX
					rank[rootX]++
					resultRoot = rootX
				}

				req.response <- unionFindResponse{root: resultRoot}

			case "add_image":
				image := req.image
				clusterID := req.x

				if cluster, exists := clusters[clusterID]; exists {
					cluster.Members = append(cluster.Members, *image)
					cluster.Size = len(cluster.Members)
					cluster.LastUpdate = time.Now()

					if isHigherQuality(*image, cluster.Representative) {
						cluster.Representative = *image
					}
				} else {
					clusters[clusterID] = &DuplicateCluster{
						ID:             clusterID,
						Representative: *image,
						Members:        []models.ImageFile{*image},
						Confidence:     1.0,
						LastUpdate:     time.Now(),
						Size:           1,
					}
				}

				parent[image.ID] = clusterID
				req.response <- unionFindResponse{exists: true}

			case "get_cluster":
				cluster, exists := clusters[req.x]
				req.response <- unionFindResponse{exists: exists, data: cluster}

			case "get_all_clusters":
				result := make(map[uint]*DuplicateCluster, len(clusters))
				for id, cluster := range clusters {
					result[id] = cluster
				}
				req.response <- unionFindResponse{data: result}

			case "get_stats":
				totalClusters := len(clusters)
				totalImages := 0
				largestCluster := 0

				for _, cluster := range clusters {
					totalImages += cluster.Size
					if cluster.Size > largestCluster {
						largestCluster = cluster.Size
					}
				}

				avgClusterSize := 0.0
				if totalClusters > 0 {
					avgClusterSize = float64(totalImages) / float64(totalClusters)
				}

				stats := map[string]interface{}{
					"total_clusters":   totalClusters,
					"total_images":     totalImages,
					"largest_cluster":  largestCluster,
					"avg_cluster_size": avgClusterSize,
				}
				req.response <- unionFindResponse{data: stats}
			}
		}
	}
}

// Find finds the root of the set containing x (with path compression)
func (cm *ClusterManager) Find(x uint) uint {
	response := make(chan unionFindResponse, 1)
	cm.requests <- unionFindRequest{
		operation: "find",
		x:         x,
		response:  response,
	}
	result := <-response
	return result.root
}

// Union merges the sets containing x and y
func (cm *ClusterManager) Union(x, y uint) uint {
	response := make(chan unionFindResponse, 1)
	cm.requests <- unionFindRequest{
		operation: "union",
		x:         x,
		y:         y,
		response:  response,
	}
	result := <-response
	return result.root
}

// AddImage adds an image to a cluster or creates a new cluster
func (cm *ClusterManager) AddImage(image models.ImageFile, clusterID uint) {
	response := make(chan unionFindResponse, 1)
	cm.requests <- unionFindRequest{
		operation: "add_image",
		x:         clusterID,
		image:     &image,
		response:  response,
	}
	<-response
}

// GetCluster retrieves a cluster by ID
func (cm *ClusterManager) GetCluster(clusterID uint) (*DuplicateCluster, bool) {
	response := make(chan unionFindResponse, 1)
	cm.requests <- unionFindRequest{
		operation: "get_cluster",
		x:         clusterID,
		response:  response,
	}
	result := <-response
	if !result.exists {
		return nil, false
	}
	return result.data.(*DuplicateCluster), true
}

// GetAllClusters returns all clusters
func (cm *ClusterManager) GetAllClusters() map[uint]*DuplicateCluster {
	response := make(chan unionFindResponse, 1)
	cm.requests <- unionFindRequest{
		operation: "get_all_clusters",
		response:  response,
	}
	result := <-response
	return result.data.(map[uint]*DuplicateCluster)
}

// GetClusterForImage finds which cluster an image belongs to
func (cm *ClusterManager) GetClusterForImage(imageID uint) (uint, bool) {
	clusterID := cm.Find(imageID)
	_, exists := cm.GetCluster(clusterID)
	return clusterID, exists
}

// GetStats returns statistics about the cluster manager
func (cm *ClusterManager) GetStats() map[string]interface{} {
	response := make(chan unionFindResponse, 1)
	cm.requests <- unionFindRequest{
		operation: "get_stats",
		response:  response,
	}
	result := <-response
	return result.data.(map[string]interface{})
}

// Close shuts down the worker goroutine
func (cm *ClusterManager) Close() {
	close(cm.done)
}

// isHigherQuality determines if image1 is higher quality than image2
func isHigherQuality(image1, image2 models.ImageFile) bool {
	if image1.FileSize != image2.FileSize {
		return image1.FileSize > image2.FileSize
	}
	return image1.ModifiedAt.After(image2.ModifiedAt)
}
