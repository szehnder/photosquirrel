package clustering

import (
	"sync"
	"time"

	"github.com/szehnder/imagehoarder/pkg/models"
)

// ClusterManager manages duplicate clusters using Union-Find data structure
type ClusterManager struct {
	mu       sync.RWMutex
	parent   map[uint]uint                 // Union-Find parent pointers
	rank     map[uint]int                  // Union-Find rank for optimization
	clusters map[uint]*DuplicateCluster    // cluster_id -> cluster data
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

// NewClusterManager creates a new cluster manager
func NewClusterManager() *ClusterManager {
	return &ClusterManager{
		parent:   make(map[uint]uint),
		rank:     make(map[uint]int),
		clusters: make(map[uint]*DuplicateCluster),
	}
}

// Find finds the root of the set containing x (with path compression)
func (cm *ClusterManager) Find(x uint) uint {
	cm.mu.RLock()
	parent, exists := cm.parent[x]
	cm.mu.RUnlock()

	if !exists {
		cm.mu.Lock()
		cm.parent[x] = x
		cm.rank[x] = 0
		cm.mu.Unlock()
		return x
	}

	if parent != x {
		cm.mu.Lock()
		cm.parent[x] = cm.Find(parent) // Path compression
		cm.mu.Unlock()
		return cm.parent[x]
	}

	return x
}

// Union merges the sets containing x and y
func (cm *ClusterManager) Union(x, y uint) uint {
	rootX := cm.Find(x)
	rootY := cm.Find(y)

	if rootX == rootY {
		return rootX // Already in same cluster
	}

	cm.mu.Lock()
	defer cm.mu.Unlock()

	// Union by rank for optimization
	if cm.rank[rootX] < cm.rank[rootY] {
		cm.parent[rootX] = rootY
		return rootY
	} else if cm.rank[rootX] > cm.rank[rootY] {
		cm.parent[rootY] = rootX
		return rootX
	} else {
		cm.parent[rootY] = rootX
		cm.rank[rootX]++
		return rootX
	}
}

// AddImage adds an image to a cluster or creates a new cluster
func (cm *ClusterManager) AddImage(image models.ImageFile, clusterID uint) {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	if cluster, exists := cm.clusters[clusterID]; exists {
		cluster.Members = append(cluster.Members, image)
		cluster.Size = len(cluster.Members)
		cluster.LastUpdate = time.Now()

		// Update representative if this image is higher quality
		if cm.isHigherQuality(image, cluster.Representative) {
			cluster.Representative = image
		}
	} else {
		// Create new cluster
		cm.clusters[clusterID] = &DuplicateCluster{
			ID:             clusterID,
			Representative: image,
			Members:        []models.ImageFile{image},
			Confidence:     1.0,
			LastUpdate:     time.Now(),
			Size:           1,
		}
	}

	// Update Union-Find structure
	cm.parent[image.ID] = clusterID
}

// isHigherQuality determines if image1 is higher quality than image2
func (cm *ClusterManager) isHigherQuality(image1, image2 models.ImageFile) bool {
	// Priority: file size (larger is better for images)
	if image1.FileSize != image2.FileSize {
		return image1.FileSize > image2.FileSize
	}

	// Secondary: newer modification time
	return image1.ModifiedAt.After(image2.ModifiedAt)
}

// GetCluster retrieves a cluster by ID
func (cm *ClusterManager) GetCluster(clusterID uint) (*DuplicateCluster, bool) {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	cluster, exists := cm.clusters[clusterID]
	return cluster, exists
}

// GetAllClusters returns all clusters
func (cm *ClusterManager) GetAllClusters() map[uint]*DuplicateCluster {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	// Return a copy to avoid race conditions
	result := make(map[uint]*DuplicateCluster)
	for id, cluster := range cm.clusters {
		result[id] = cluster
	}
	return result
}

// GetClusterForImage finds which cluster an image belongs to
func (cm *ClusterManager) GetClusterForImage(imageID uint) (uint, bool) {
	clusterID := cm.Find(imageID)

	cm.mu.RLock()
	_, exists := cm.clusters[clusterID]
	cm.mu.RUnlock()

	return clusterID, exists
}

// RemoveImage removes an image from its cluster
func (cm *ClusterManager) RemoveImage(imageID uint) bool {
	clusterID := cm.Find(imageID)

	cm.mu.Lock()
	defer cm.mu.Unlock()

	cluster, exists := cm.clusters[clusterID]
	if !exists {
		return false
	}

	// Remove from members
	for i, member := range cluster.Members {
		if member.ID == imageID {
			cluster.Members = append(cluster.Members[:i], cluster.Members[i+1:]...)
			cluster.Size = len(cluster.Members)
			cluster.LastUpdate = time.Now()

			// If this was the representative, choose a new one
			if member.ID == cluster.Representative.ID && len(cluster.Members) > 0 {
				cluster.Representative = cm.chooseNewRepresentative(cluster.Members)
			}

			// If cluster is now empty, remove it
			if len(cluster.Members) == 0 {
				delete(cm.clusters, clusterID)
			}

			// Remove from Union-Find
			delete(cm.parent, imageID)
			delete(cm.rank, imageID)

			return true
		}
	}

	return false
}

// chooseNewRepresentative selects the best representative from members
func (cm *ClusterManager) chooseNewRepresentative(members []models.ImageFile) models.ImageFile {
	if len(members) == 0 {
		return models.ImageFile{}
	}

	best := members[0]
	for _, member := range members[1:] {
		if cm.isHigherQuality(member, best) {
			best = member
		}
	}
	return best
}

// MergeClusters merges two clusters
func (cm *ClusterManager) MergeClusters(clusterID1, clusterID2 uint) uint {
	if clusterID1 == clusterID2 {
		return clusterID1
	}

	cm.mu.Lock()
	defer cm.mu.Unlock()

	cluster1, exists1 := cm.clusters[clusterID1]
	cluster2, exists2 := cm.clusters[clusterID2]

	if !exists1 || !exists2 {
		return 0 // Invalid merge
	}

	// Merge into the larger cluster
	var targetCluster, sourceCluster *DuplicateCluster
	var targetID, sourceID uint

	if cluster1.Size >= cluster2.Size {
		targetCluster, sourceCluster = cluster1, cluster2
		targetID, sourceID = clusterID1, clusterID2
	} else {
		targetCluster, sourceCluster = cluster2, cluster1
		targetID, sourceID = clusterID2, clusterID1
	}

	// Merge members
	targetCluster.Members = append(targetCluster.Members, sourceCluster.Members...)
	targetCluster.Size = len(targetCluster.Members)
	targetCluster.LastUpdate = time.Now()

	// Update representative if needed
	if cm.isHigherQuality(sourceCluster.Representative, targetCluster.Representative) {
		targetCluster.Representative = sourceCluster.Representative
	}

	// Update Union-Find for all members of source cluster
	for _, member := range sourceCluster.Members {
		cm.parent[member.ID] = targetID
	}

	// Remove source cluster
	delete(cm.clusters, sourceID)

	return targetID
}

// GetStats returns statistics about the cluster manager
func (cm *ClusterManager) GetStats() map[string]interface{} {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	totalClusters := len(cm.clusters)
	totalImages := 0
	largestCluster := 0

	for _, cluster := range cm.clusters {
		totalImages += cluster.Size
		if cluster.Size > largestCluster {
			largestCluster = cluster.Size
		}
	}

	avgClusterSize := 0.0
	if totalClusters > 0 {
		avgClusterSize = float64(totalImages) / float64(totalClusters)
	}

	return map[string]interface{}{
		"total_clusters":    totalClusters,
		"total_images":      totalImages,
		"largest_cluster":   largestCluster,
		"avg_cluster_size":  avgClusterSize,
	}
}