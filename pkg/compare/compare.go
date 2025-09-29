package compare

import (
	"fmt"
	"log"
	"strconv"

	"github.com/hibiken/asynq"
	"github.com/samber/do"
	"github.com/szehnder/imagehoarder/pkg/clustering"
	"github.com/szehnder/imagehoarder/pkg/config"
	"github.com/szehnder/imagehoarder/pkg/models"
	"github.com/szehnder/imagehoarder/pkg/tasks"
	"gorm.io/gorm"
)

func Run(args ...interface{}) error {
	var injector *do.Injector
	var err error

	if len(args) > 0 {
		if inj, ok := args[len(args)-1].(*do.Injector); ok {
			injector = inj
			args = args[:len(args)-1]
		}
	}

	if injector == nil {
		injector, err = config.SetupDependencies(false)
		if err != nil {
			log.Fatalf("Failed to setup dependencies: %v", err)
		}
	}

	conf := do.MustInvoke[config.AppConfig](injector)

	scanPassId, err := getScanPassId(injector, conf, args...)
	if err != nil {
		return err
	}
	return enqueueTasks(injector, scanPassId)
}

func getScanPassId(injector *do.Injector, conf config.AppConfig, args ...interface{}) (uint, error) {
	if len(args) == 0 {
		fmt.Println("No scan_pass_id provided, so looking for most recent...")

		// Get database from injector
		db := do.MustInvoke[*gorm.DB](injector)

		var imageResult models.ImageFile
		query := db.Limit(1).Order("scan_pass_id desc").First(&imageResult)
		if query.Error != nil {
			return 0, query.Error
		}
		return uint(imageResult.ScanPassID), nil
	} else {
		strArgs := make([]string, len(args))
		for i, v := range args {
			strArgs[i] = fmt.Sprintf("%v", v)
		}
		mId, err := strconv.Atoi(strArgs[0])
		if err != nil {
			return 0, err
		}
		return uint(mId), nil
	}
}

func enqueueTasks(injector *do.Injector, scanPassId uint) error {
	conf := do.MustInvoke[config.AppConfig](injector)
	db, err := config.SetupDB(injector)
	if err != nil {
		return err
	}

	// Check if clustering is enabled
	clusteringEnabled := conf.Clustering.Enabled
	if clusteringEnabled {
		return enqueueClusteringTasks(injector, db, conf, scanPassId)
	}

	// Fall back to traditional comparison if clustering is disabled
	return enqueueLegacyTasks(injector, db, conf, scanPassId)
}

// enqueueClusteringTasks uses the new clustering-based approach
func enqueueClusteringTasks(injector *do.Injector, db *gorm.DB, conf config.AppConfig, scanPassId uint) error {
	log.Printf("Using clustering-based comparison for scan pass %d", scanPassId)

	// Load clustering configuration from database
	var clusteringConfig clustering.ClusteringConfig
	err := db.Table("clustering_config").Where("is_active = true").First(&clusteringConfig).Error
	if err != nil {
		// Use default config if none found
		clusteringConfig = clustering.ClusteringConfig{
			SimilarityThreshold: 0.85,
			HashPrefixBits:      16,
			NumHashFunctions:    5,
			MinClusterSize:      2,
			MaxClusterSize:      50,
			IsActive:            true,
		}
		log.Printf("Using default clustering configuration")
	}

	// Create continuous processor
	processor := clustering.NewContinuousProcessor(
		db,
		conf.RedisAddr(),
		conf.Redis.Password,
		clusteringConfig,
	)

	// Start the processor if not already running
	if !processor.IsRunning() {
		if err := processor.Start(); err != nil {
			return fmt.Errorf("failed to start clustering processor: %w", err)
		}
	}

	// Get images for this scan pass
	var imageResults []models.ImageFile
	query := db.Model(&models.ImageFile{}).Where("scan_pass_id=?", scanPassId).Find(&imageResults)
	if query.Error != nil {
		return query.Error
	}

	if len(imageResults) == 0 {
		log.Printf("No images found for scan pass %d", scanPassId)
		return nil
	}

	// Check if this is initial clustering or incremental
	var existingClusters int64
	db.Table("duplicate_clusters").Where("scan_pass_id = ?", scanPassId).Count(&existingClusters)

	if existingClusters == 0 {
		// Initial clustering - process all images in batches
		log.Printf("Starting initial clustering for %d images", len(imageResults))
		clusterBuilder := clustering.NewClusterBuilder(db, clusteringConfig)

		batchSize := 100
		for i := 0; i < len(imageResults); i += batchSize {
			end := i + batchSize
			if end > len(imageResults) {
				end = len(imageResults)
			}

			batch := imageResults[i:end]
			_, err := clusterBuilder.ProcessBatch(batch)
			if err != nil {
				log.Printf("Error processing batch %d-%d: %v", i, end, err)
				continue
			}

			log.Printf("Processed batch %d-%d of %d images", i, end, len(imageResults))
		}
	} else {
		// Incremental clustering - add new images to existing clusters
		log.Printf("Starting incremental clustering for %d images", len(imageResults))
		imageIDs := make([]uint, len(imageResults))
		for i, img := range imageResults {
			imageIDs[i] = img.ID
		}

		// Enqueue incremental processing job
		if err := processor.EnqueueNewImages(scanPassId, imageIDs); err != nil {
			return fmt.Errorf("failed to enqueue new images job: %w", err)
		}
	}

	// Schedule cross-cluster comparison for optimization
	var clusterIDs []uint
	err = db.Table("duplicate_clusters").Where("scan_pass_id = ?", scanPassId).Pluck("id", &clusterIDs).Error
	if err == nil && len(clusterIDs) > 1 {
		if err := processor.EnqueueCrossClusterComparison(clusterIDs); err != nil {
			log.Printf("Failed to enqueue cross-cluster comparison: %v", err)
		}
	}

	// Schedule refinement
	if err := processor.EnqueueRefinement(scanPassId); err != nil {
		log.Printf("Failed to enqueue refinement: %v", err)
	}

	log.Printf("Clustering tasks enqueued for scan pass %d", scanPassId)
	return nil
}

// enqueueLegacyTasks uses the original comparison approach
func enqueueLegacyTasks(injector *do.Injector, db *gorm.DB, conf config.AppConfig, scanPassId uint) error {
	log.Printf("Using legacy comparison for scan pass %d", scanPassId)

	client := asynq.NewClient(asynq.RedisClientOpt{
		Addr:     conf.RedisAddr(),
		Password: conf.Redis.Password,
	})
	defer client.Close()

	var imageResults []models.ImageFile
	query := db.Model(&models.ImageFile{}).Where("scan_pass_id=?", scanPassId).Find(&imageResults)
	if query.Error != nil {
		return query.Error
	}

	for _, imageResult := range imageResults {
		task, err := tasks.NewImageComparisonTask(imageResult.ID,
			imageResult.ScanPassID, imageResult.ImageHash, uint(imageResult.HashKind))
		if err != nil {
			return err
		}
		info, err := client.Enqueue(task)
		if err != nil {
			return err
		}
		log.Printf("enqueued task: id=%s queue=%s", info.ID, info.Queue)
	}

	return nil
}
