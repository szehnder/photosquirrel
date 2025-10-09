package clustering

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strconv"
	"time"

	"github.com/hibiken/asynq"
	"github.com/szehnder/imagehoarder/pkg/models"
	"gorm.io/gorm"
)

// ContinuousProcessor manages background clustering operations
type ContinuousProcessor struct {
	db              *gorm.DB
	client          *asynq.Client
	server          *asynq.Server
	progressStreamer *ProgressStreamer
	config          ClusteringConfig
	isRunning       bool
	ctx             context.Context
	cancel          context.CancelFunc
}

// JobType represents different types of clustering jobs
type JobType string

const (
	JobNewImages      JobType = "new_images"
	JobCrossCluster   JobType = "cross_cluster"
	JobRefinement     JobType = "refinement"
	JobMaintenance    JobType = "maintenance"
)

// ComparisonJob represents a clustering job
type ComparisonJob struct {
	Type        JobType `json:"type"`
	Priority    int     `json:"priority"`
	ScanPassID  uint    `json:"scan_pass_id"`
	ImageIDs    []uint  `json:"image_ids,omitempty"`
	ClusterIDs  []uint  `json:"cluster_ids,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

// ComparisonResult represents the result of a clustering job
type ComparisonResult struct {
	JobType         JobType           `json:"job_type"`
	Success         bool              `json:"success"`
	ClustersCreated int               `json:"clusters_created"`
	ClustersMerged  int               `json:"clusters_merged"`
	ImagesProcessed int               `json:"images_processed"`
	ProcessingTime  time.Duration     `json:"processing_time"`
	Error           string            `json:"error,omitempty"`
	ClusterSummaries []ClusterSummary `json:"cluster_summaries,omitempty"`
}

// NewContinuousProcessor creates a new continuous processor
func NewContinuousProcessor(db *gorm.DB, redisAddr, redisPassword string, config ClusteringConfig) *ContinuousProcessor {
	ctx, cancel := context.WithCancel(context.Background())

	client := asynq.NewClient(asynq.RedisClientOpt{
		Addr:     redisAddr,
		Password: redisPassword,
	})

	server := asynq.NewServer(asynq.RedisClientOpt{
		Addr:     redisAddr,
		Password: redisPassword,
	}, asynq.Config{
		Concurrency: 4,
		Queues: map[string]int{
			"critical": 6,  // New images (highest priority)
			"default":  3,  // Cross-cluster comparison
			"low":      1,  // Refinement and maintenance
		},
	})

	return &ContinuousProcessor{
		db:              db,
		client:          client,
		server:          server,
		progressStreamer: NewProgressStreamer(),
		config:          config,
		ctx:             ctx,
		cancel:          cancel,
	}
}

// Start begins the continuous processing
func (cp *ContinuousProcessor) Start() error {
	if cp.isRunning {
		return fmt.Errorf("processor is already running")
	}

	// Register task handlers
	mux := asynq.NewServeMux()
	mux.HandleFunc("clustering:new_images", cp.handleNewImagesJob)
	mux.HandleFunc("clustering:cross_cluster", cp.handleCrossClusterJob)
	mux.HandleFunc("clustering:refinement", cp.handleRefinementJob)
	mux.HandleFunc("clustering:maintenance", cp.handleMaintenanceJob)

	// Start the server
	go func() {
		if err := cp.server.Run(mux); err != nil {
			log.Printf("Clustering server error: %v", err)
		}
	}()

	// Start background scheduler
	go cp.runScheduler()

	cp.isRunning = true
	log.Println("Continuous clustering processor started")
	return nil
}

// Stop stops the continuous processing
func (cp *ContinuousProcessor) Stop() error {
	if !cp.isRunning {
		return nil
	}

	cp.cancel()
	cp.server.Shutdown()
	cp.client.Close()
	cp.isRunning = false

	log.Println("Continuous clustering processor stopped")
	return nil
}

// EnqueueNewImages queues processing for new images
func (cp *ContinuousProcessor) EnqueueNewImages(scanPassID uint, imageIDs []uint) error {
	job := ComparisonJob{
		Type:       JobNewImages,
		Priority:   10, // Highest priority
		ScanPassID: scanPassID,
		ImageIDs:   imageIDs,
		CreatedAt:  time.Now(),
	}

	task, err := cp.createTask("clustering:new_images", job)
	if err != nil {
		return err
	}

	_, err = cp.client.Enqueue(task, asynq.Queue("critical"))
	return err
}

// EnqueueCrossClusterComparison queues cross-cluster comparison
func (cp *ContinuousProcessor) EnqueueCrossClusterComparison(clusterIDs []uint) error {
	job := ComparisonJob{
		Type:       JobCrossCluster,
		Priority:   5, // Medium priority
		ClusterIDs: clusterIDs,
		CreatedAt:  time.Now(),
	}

	task, err := cp.createTask("clustering:cross_cluster", job)
	if err != nil {
		return err
	}

	_, err = cp.client.Enqueue(task, asynq.Queue("default"))
	return err
}

// EnqueueRefinement queues cluster refinement
func (cp *ContinuousProcessor) EnqueueRefinement(scanPassID uint) error {
	job := ComparisonJob{
		Type:       JobRefinement,
		Priority:   2, // Low priority
		ScanPassID: scanPassID,
		CreatedAt:  time.Now(),
	}

	task, err := cp.createTask("clustering:refinement", job)
	if err != nil {
		return err
	}

	_, err = cp.client.Enqueue(task, asynq.Queue("low"))
	return err
}

// createTask creates an asynq task from a comparison job
func (cp *ContinuousProcessor) createTask(taskType string, job ComparisonJob) (*asynq.Task, error) {
	payload, err := json.Marshal(job)
	if err != nil {
		return nil, err
	}
	return asynq.NewTask(taskType, payload), nil
}

// handleNewImagesJob processes new images against existing clusters
func (cp *ContinuousProcessor) handleNewImagesJob(ctx context.Context, t *asynq.Task) error {
	var job ComparisonJob
	if err := json.Unmarshal(t.Payload(), &job); err != nil {
		return err
	}

	startTime := time.Now()
	log.Printf("Processing new images job: %d images", len(job.ImageIDs))

	// Create progress tracker
	tracker := cp.progressStreamer.CreateTracker(job.ScanPassID, len(job.ImageIDs))
	tracker.SetStatus(StatusClustering, "Processing new images")

	// Load images
	var images []models.ImageFile
	if err := cp.db.Where("id IN ?", job.ImageIDs).Find(&images).Error; err != nil {
		tracker.SetStatus(StatusError, fmt.Sprintf("Failed to load images: %v", err))
		return err
	}

	// Create cluster builder
	builder := NewClusterBuilder(cp.db, cp.config)

	// Process incrementally
	if err := builder.ProcessIncremental(images); err != nil {
		tracker.SetStatus(StatusError, fmt.Sprintf("Failed to process images: %v", err))
		return err
	}

	processingTime := time.Since(startTime)
	tracker.UpdateProgress(len(images), fmt.Sprintf("Completed in %v", processingTime))
	tracker.SetStatus(StatusComplete, "New images processed successfully")

	log.Printf("New images job completed in %v", processingTime)
	return nil
}

// handleCrossClusterJob processes cross-cluster comparisons
func (cp *ContinuousProcessor) handleCrossClusterJob(ctx context.Context, t *asynq.Task) error {
	var job ComparisonJob
	if err := json.Unmarshal(t.Payload(), &job); err != nil {
		return err
	}

	startTime := time.Now()
	log.Printf("Processing cross-cluster comparison job: %d clusters", len(job.ClusterIDs))

	// Load cluster representatives
	var representatives []models.ImageFile
	err := cp.db.Table("image_files").
		Joins("INNER JOIN duplicate_clusters ON image_files.id = duplicate_clusters.representative_image_id").
		Where("duplicate_clusters.id IN ?", job.ClusterIDs).
		Find(&representatives).Error
	if err != nil {
		return err
	}

	// Compare representatives for potential merging
	clustersMerged := 0
	builder := NewClusterBuilder(cp.db, cp.config)

	for i, rep1 := range representatives {
		for j := i + 1; j < len(representatives); j++ {
			rep2 := representatives[j]

			// Convert decimal hashes to uint64
			hash1Value, err := strconv.ParseUint(rep1.ImageHash.String(), 10, 64)
			if err != nil {
				log.Printf("Warning: failed to parse hash for rep1 image %d: %v", rep1.ID, err)
				continue
			}
			hash2Value, err := strconv.ParseUint(rep2.ImageHash.String(), 10, 64)
			if err != nil {
				log.Printf("Warning: failed to parse hash for rep2 image %d: %v", rep2.ID, err)
				continue
			}
			distance := HammingDistance(hash1Value, hash2Value)

			if distance <= builder.threshold {
				// Merge clusters
				if err := cp.mergeClusters(rep1.ID, rep2.ID); err != nil {
					log.Printf("Error merging clusters: %v", err)
				} else {
					clustersMerged++
				}
			}
		}
	}

	processingTime := time.Since(startTime)
	log.Printf("Cross-cluster job completed: %d merges in %v", clustersMerged, processingTime)
	return nil
}

// handleRefinementJob processes cluster refinement
func (cp *ContinuousProcessor) handleRefinementJob(ctx context.Context, t *asynq.Task) error {
	var job ComparisonJob
	if err := json.Unmarshal(t.Payload(), &job); err != nil {
		return err
	}

	startTime := time.Now()
	log.Printf("Processing refinement job for scan pass %d", job.ScanPassID)

	// Perform various refinement operations
	refined := 0

	// 1. Update representatives based on quality
	if err := cp.updateRepresentatives(job.ScanPassID); err != nil {
		log.Printf("Error updating representatives: %v", err)
	} else {
		refined++
	}

	// 2. Remove single-image clusters that should be merged
	if err := cp.consolidateClusters(job.ScanPassID); err != nil {
		log.Printf("Error consolidating clusters: %v", err)
	} else {
		refined++
	}

	// 3. Clean up LSH index
	if err := cp.refreshLSHIndex(job.ScanPassID); err != nil {
		log.Printf("Error refreshing LSH index: %v", err)
	} else {
		refined++
	}

	processingTime := time.Since(startTime)
	log.Printf("Refinement job completed: %d operations in %v", refined, processingTime)
	return nil
}

// handleMaintenanceJob processes maintenance tasks
func (cp *ContinuousProcessor) handleMaintenanceJob(ctx context.Context, t *asynq.Task) error {
	var job ComparisonJob
	if err := json.Unmarshal(t.Payload(), &job); err != nil {
		return err
	}

	startTime := time.Now()
	log.Printf("Processing maintenance job")

	// Perform maintenance operations
	operations := 0

	// 1. Clean up orphaned cluster members
	result := cp.db.Exec(`
		DELETE FROM cluster_members
		WHERE image_id NOT IN (SELECT id FROM image_files)
	`)
	if result.Error == nil {
		log.Printf("Cleaned up %d orphaned cluster members", result.RowsAffected)
		operations++
	}

	// 2. Remove empty clusters
	result = cp.db.Exec(`
		DELETE FROM duplicate_clusters
		WHERE id NOT IN (SELECT DISTINCT cluster_id FROM cluster_members)
	`)
	if result.Error == nil {
		log.Printf("Removed %d empty clusters", result.RowsAffected)
		operations++
	}

	// 3. Update cluster sizes
	result = cp.db.Exec(`
		UPDATE duplicate_clusters
		SET size_count = (
			SELECT COUNT(*) FROM cluster_members
			WHERE cluster_id = duplicate_clusters.id
		)
	`)
	if result.Error == nil {
		log.Printf("Updated cluster sizes")
		operations++
	}

	processingTime := time.Since(startTime)
	log.Printf("Maintenance job completed: %d operations in %v", operations, processingTime)
	return nil
}

// mergeClusters merges two clusters based on their representative images
func (cp *ContinuousProcessor) mergeClusters(rep1ID, rep2ID uint) error {
	return cp.db.Transaction(func(tx *gorm.DB) error {
		// Find cluster IDs
		var cluster1ID, cluster2ID uint
		if err := tx.Table("duplicate_clusters").Where("representative_image_id = ?", rep1ID).Select("id").Scan(&cluster1ID).Error; err != nil {
			return err
		}
		if err := tx.Table("duplicate_clusters").Where("representative_image_id = ?", rep2ID).Select("id").Scan(&cluster2ID).Error; err != nil {
			return err
		}

		// Get cluster sizes to determine merge direction
		var size1, size2 int
		if err := tx.Table("duplicate_clusters").Where("id = ?", cluster1ID).Select("size_count").Scan(&size1).Error; err != nil {
			return err
		}
		if err := tx.Table("duplicate_clusters").Where("id = ?", cluster2ID).Select("size_count").Scan(&size2).Error; err != nil {
			return err
		}

		// Merge smaller cluster into larger one
		var targetCluster, sourceCluster uint
		if size1 >= size2 {
			targetCluster, sourceCluster = cluster1ID, cluster2ID
		} else {
			targetCluster, sourceCluster = cluster2ID, cluster1ID
		}

		// Move members from source to target cluster
		if err := tx.Table("cluster_members").Where("cluster_id = ?", sourceCluster).Update("cluster_id", targetCluster).Error; err != nil {
			return err
		}

		// Update target cluster size
		newSize := size1 + size2
		if err := tx.Table("duplicate_clusters").Where("id = ?", targetCluster).Update("size_count", newSize).Error; err != nil {
			return err
		}

		// Remove source cluster
		if err := tx.Table("duplicate_clusters").Where("id = ?", sourceCluster).Delete(nil).Error; err != nil {
			return err
		}

		return nil
	})
}

// updateRepresentatives updates cluster representatives based on quality
func (cp *ContinuousProcessor) updateRepresentatives(scanPassID uint) error {
	// Find clusters that need representative updates
	var clusters []struct {
		ClusterID uint
		RepID     uint
	}

	err := cp.db.Raw(`
		SELECT
			c.id as cluster_id,
			c.representative_image_id as rep_id
		FROM duplicate_clusters c
		WHERE c.scan_pass_id = ?
	`, scanPassID).Scan(&clusters).Error

	if err != nil {
		return err
	}

	builder := NewClusterBuilder(cp.db, cp.config)

	for _, cluster := range clusters {
		// Get all members of the cluster
		var members []models.ImageFile
		err := cp.db.Table("image_files").
			Joins("INNER JOIN cluster_members ON image_files.id = cluster_members.image_id").
			Where("cluster_members.cluster_id = ?", cluster.ClusterID).
			Find(&members).Error

		if err != nil {
			continue
		}

		// Find best representative
		if len(members) > 0 {
			bestRep := builder.chooseRepresentative(members)
			if bestRep.ID != cluster.RepID {
				// Update representative
				cp.db.Transaction(func(tx *gorm.DB) error {
					// Update cluster table
					tx.Table("duplicate_clusters").Where("id = ?", cluster.ClusterID).Update("representative_image_id", bestRep.ID)
					// Update cluster members
					tx.Table("cluster_members").Where("cluster_id = ? AND is_representative = true", cluster.ClusterID).Update("is_representative", false)
					tx.Table("cluster_members").Where("cluster_id = ? AND image_id = ?", cluster.ClusterID, bestRep.ID).Update("is_representative", true)
					return nil
				})
			}
		}
	}

	return nil
}

// consolidateClusters consolidates single-image clusters that should be merged
func (cp *ContinuousProcessor) consolidateClusters(scanPassID uint) error {
	// This is a simplified version - in practice, you'd implement more sophisticated logic
	log.Printf("Consolidating clusters for scan pass %d", scanPassID)
	return nil
}

// refreshLSHIndex refreshes the LSH index for better performance
func (cp *ContinuousProcessor) refreshLSHIndex(scanPassID uint) error {
	// Clean up old LSH bucket entries
	return cp.db.Exec(`
		DELETE FROM lsh_buckets
		WHERE image_id IN (
			SELECT id FROM image_files WHERE scan_pass_id = ?
		)
	`, scanPassID).Error
}

// runScheduler runs background scheduling of maintenance tasks
func (cp *ContinuousProcessor) runScheduler() {
	ticker := time.NewTicker(30 * time.Minute) // Run maintenance every 30 minutes
	defer ticker.Stop()

	for {
		select {
		case <-cp.ctx.Done():
			return
		case <-ticker.C:
			// Schedule maintenance job
			job := ComparisonJob{
				Type:      JobMaintenance,
				Priority:  1,
				CreatedAt: time.Now(),
			}

			task, err := cp.createTask("clustering:maintenance", job)
			if err != nil {
				log.Printf("Error creating maintenance task: %v", err)
				continue
			}

			_, err = cp.client.Enqueue(task, asynq.Queue("low"))
			if err != nil {
				log.Printf("Error enqueuing maintenance task: %v", err)
			}
		}
	}
}

// GetProgressStreamer returns the progress streamer for external access
func (cp *ContinuousProcessor) GetProgressStreamer() *ProgressStreamer {
	return cp.progressStreamer
}

// IsRunning returns whether the processor is currently running
func (cp *ContinuousProcessor) IsRunning() bool {
	return cp.isRunning
}