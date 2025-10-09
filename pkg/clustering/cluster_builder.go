package clustering

import (
	"fmt"
	"log"
	"strconv"
	"time"

	"github.com/szehnder/imagehoarder/pkg/models"
	"gorm.io/gorm"
)

// ClusterBuilder builds clusters from images using LSH and Union-Find
type ClusterBuilder struct {
	lshIndex       *LSHIndex
	clusterManager *ClusterManager
	db             *gorm.DB
	threshold      int     // Hamming distance threshold
	confidence     float64 // Minimum confidence for clustering
}

// ClusteringConfig represents clustering configuration
type ClusteringConfig struct {
	SimilarityThreshold float64 `json:"similarity_threshold"`
	HashPrefixBits      int     `json:"hash_prefix_bits"`
	NumHashFunctions    int     `json:"num_hash_functions"`
	MinClusterSize      int     `json:"min_cluster_size"`
	MaxClusterSize      int     `json:"max_cluster_size"`
	IsActive            bool    `json:"is_active"`
}

// NewClusterBuilder creates a new cluster builder with configuration
func NewClusterBuilder(db *gorm.DB, config ClusteringConfig) *ClusterBuilder {
	lshIndex := NewLSHIndex(config.NumHashFunctions, int(config.SimilarityThreshold*100))
	clusterManager := NewClusterManager()

	return &ClusterBuilder{
		lshIndex:       lshIndex,
		clusterManager: clusterManager,
		db:             db,
		threshold:      int((1.0 - config.SimilarityThreshold) * 64), // Convert to Hamming distance
		confidence:     config.SimilarityThreshold,
	}
}

// ProcessBatch processes a batch of images and creates clusters
func (cb *ClusterBuilder) ProcessBatch(images []models.ImageFile) ([]DuplicateCluster, error) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("PANIC in ProcessBatch: %v", r)
		}
	}()

	log.Printf("DEBUG ProcessBatch: Starting batch processing with %d images", len(images))

	// Stage 1: Fast pre-filtering using LSH
	log.Printf("DEBUG ProcessBatch: Calling prefilterImages...")
	candidates := cb.prefilterImages(images)
	log.Printf("DEBUG ProcessBatch: prefilterImages returned %d candidate pairs", len(candidates))
	log.Printf("LSH pre-filtering found %d candidate pairs", len(candidates))

	// Stage 2: Precise similarity calculation and clustering
	log.Printf("DEBUG ProcessBatch: Calling formClusters with %d candidates...", len(candidates))
	sampleSize := 3
	if sampleSize > len(candidates) {
		sampleSize = len(candidates)
	}
	if sampleSize > 0 {
		log.Printf("DEBUG ProcessBatch: First %d candidates: %+v", sampleSize, candidates[0:sampleSize])
	}
	clusters := cb.formClusters(candidates)
	log.Printf("DEBUG ProcessBatch: formClusters returned %d clusters", len(clusters))
	log.Printf("Formed %d clusters from candidates", len(clusters))

	// Stage 3: Store clusters in database
	log.Printf("DEBUG ProcessBatch: Calling persistClusters with %d clusters for scan_pass_id=%d...", len(clusters), images[0].ScanPassID)
	if err := cb.persistClusters(clusters, images[0].ScanPassID); err != nil {
		log.Printf("ERROR ProcessBatch: persistClusters failed: %v", err)
		return nil, fmt.Errorf("failed to persist clusters: %w", err)
	}
	log.Printf("DEBUG ProcessBatch: persistClusters completed successfully")

	log.Printf("DEBUG ProcessBatch: Returning %d clusters", len(clusters))
	return clusters, nil
}

// prefilterImages uses LSH to find potential duplicate candidates
func (cb *ClusterBuilder) prefilterImages(images []models.ImageFile) []CandidatePair {
	candidates := make([]CandidatePair, 0)

	// Add all images to LSH index
	log.Printf("DEBUG LSH: Starting prefilter with %d images", len(images))
	addedCount := 0
	skippedCount := 0
	skippedSamples := make([]uint, 0, 5)

	for i, image := range images {
		if i < 5 {
			log.Printf("DEBUG LSH: Image %d - ID=%d, hash_is_zero=%v, hash_string='%s'",
				i, image.ID, image.ImageHash.IsZero(), image.ImageHash.String())
		}

		if !image.ImageHash.IsZero() {
			// Parse hash from decimal string representation
			hashStr := image.ImageHash.String()
			hashValue, err := strconv.ParseUint(hashStr, 10, 64)
			if err != nil {
				log.Printf("Warning: failed to parse hash for image %d (hash='%s'): %v", image.ID, hashStr, err)
				skippedCount++
				if len(skippedSamples) < 5 {
					skippedSamples = append(skippedSamples, image.ID)
				}
				continue
			}
			if addedCount < 5 {
				log.Printf("DEBUG LSH: Image %d hash='%s' parsed to uint64=%d", image.ID, hashStr, hashValue)
			}
			imageRef := ImageRef{
				ID:   image.ID,
				Hash: hashValue,
			}
			cb.lshIndex.Add(imageRef)
			addedCount++
		} else {
			skippedCount++
			if len(skippedSamples) < 5 {
				skippedSamples = append(skippedSamples, image.ID)
			}
		}
	}
	log.Printf("DEBUG LSH: Added %d images to index, skipped %d (samples: %v), bucket stats: %v",
		addedCount, skippedCount, skippedSamples, cb.lshIndex.GetBucketStats())

	// Find candidates for each image
	for _, image := range images {
		if image.ImageHash.IsZero() {
			continue
		}

		hashValue, err := strconv.ParseUint(image.ImageHash.String(), 10, 64)
		if err != nil {
			log.Printf("Warning: failed to parse hash for image %d: %v", image.ID, err)
			continue
		}
		imageRef := ImageRef{
			ID:   image.ID,
			Hash: hashValue,
		}

		similarIDs := cb.lshIndex.FindSimilar(imageRef)
		for _, similarID := range similarIDs {
			if image.ID < similarID { // Avoid duplicate pairs
				candidates = append(candidates, CandidatePair{
					Image1ID: image.ID,
					Image2ID: similarID,
					Hash1:    hashValue,
					Hash2:    cb.findImageHash(images, similarID),
				})
			}
		}
	}

	return candidates
}

// findImageHash finds the hash for a given image ID
func (cb *ClusterBuilder) findImageHash(images []models.ImageFile, imageID uint) uint64 {
	for _, image := range images {
		if image.ID == imageID {
			if !image.ImageHash.IsZero() {
				hashValue, err := strconv.ParseUint(image.ImageHash.String(), 10, 64)
				if err != nil {
					log.Printf("Warning: failed to parse hash for image %d: %v", image.ID, err)
					return 0
				}
				return hashValue
			}
		}
	}
	return 0
}

// formClusters forms clusters from candidate pairs using Union-Find
func (cb *ClusterBuilder) formClusters(candidates []CandidatePair) []DuplicateCluster {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("PANIC in formClusters: %v", r)
		}
	}()

	log.Printf("DEBUG formClusters: Starting with %d candidates, threshold=%d, confidence=%.2f",
		len(candidates), cb.threshold, cb.confidence)
	log.Printf("DEBUG formClusters: About to iterate through %d candidates", len(candidates))

	// Calculate precise distances and merge similar images
	passedThreshold := 0
	passedConfidence := 0
	candidateCount := len(candidates)
	log.Printf("DEBUG formClusters: candidateCount=%d, starting loop...", candidateCount)
	for i, candidate := range candidates {
		if i > 0 && i%100 == 0 {
			log.Printf("DEBUG formClusters: Processing candidate %d/%d (passed: threshold=%d, confidence=%d)",
				i, len(candidates), passedThreshold, passedConfidence)
		}

		distance := HammingDistance(candidate.Hash1, candidate.Hash2)
		if i < 5 {
			log.Printf("DEBUG formClusters: Candidate %d: img1=%d, img2=%d, hash1=%d, hash2=%d, distance=%d",
				i, candidate.Image1ID, candidate.Image2ID, candidate.Hash1, candidate.Hash2, distance)
		}
		if distance <= cb.threshold {
			passedThreshold++
			confidence := 1.0 - (float64(distance) / 64.0)
			if i < 5 {
				log.Printf("DEBUG formClusters: Candidate %d passed threshold (distance %d <= %d), confidence=%.3f (need %.3f)",
					i, distance, cb.threshold, confidence, cb.confidence)
			}
			if confidence >= cb.confidence {
				passedConfidence++
				// Merge the images into the same cluster
				if i < 5 {
					log.Printf("DEBUG formClusters: About to call Union(%d, %d)", candidate.Image1ID, candidate.Image2ID)
				}
				cb.clusterManager.Union(candidate.Image1ID, candidate.Image2ID)
				if i < 5 {
					log.Printf("DEBUG formClusters: Merged images %d and %d into cluster",
						candidate.Image1ID, candidate.Image2ID)
				}
			}
		}
	}
	log.Printf("DEBUG formClusters: %d/%d candidates passed threshold, %d/%d passed confidence",
		passedThreshold, len(candidates), passedConfidence, len(candidates))

	// Extract clusters from Union-Find structure
	clusterMap := make(map[uint][]uint)
	processedRoots := make(map[uint]bool)

	for _, candidate := range candidates {
		for _, imageID := range []uint{candidate.Image1ID, candidate.Image2ID} {
			root := cb.clusterManager.Find(imageID)
			if !processedRoots[root] {
				clusterMap[root] = append(clusterMap[root], imageID)
			}
		}
		// Mark both roots as processed
		root1 := cb.clusterManager.Find(candidate.Image1ID)
		root2 := cb.clusterManager.Find(candidate.Image2ID)
		processedRoots[root1] = true
		processedRoots[root2] = true
	}
	log.Printf("DEBUG formClusters: Extracted %d potential clusters from Union-Find", len(clusterMap))

	// Convert to DuplicateCluster structs
	clusters := make([]DuplicateCluster, 0, len(clusterMap))
	clusterID := uint(1)
	filteredBySize := 0

	for _, imageIDs := range clusterMap {
		if len(imageIDs) >= 2 { // Only create clusters with 2+ images
			cluster := DuplicateCluster{
				ID:          clusterID,
				Members:     cb.loadImageFiles(imageIDs),
				Confidence:  cb.confidence,
				LastUpdate:  time.Now(),
				Size:        len(imageIDs),
			}

			// Choose representative (highest quality)
			if len(cluster.Members) > 0 {
				cluster.Representative = cb.chooseRepresentative(cluster.Members)
			}

			clusters = append(clusters, cluster)
			clusterID++
		} else {
			filteredBySize++
		}
	}
	log.Printf("DEBUG formClusters: Filtered out %d clusters with < 2 images, returning %d valid clusters",
		filteredBySize, len(clusters))

	log.Printf("DEBUG formClusters: About to return %d clusters", len(clusters))
	return clusters
}

// loadImageFiles loads full image file data for given IDs
func (cb *ClusterBuilder) loadImageFiles(imageIDs []uint) []models.ImageFile {
	var images []models.ImageFile
	if err := cb.db.Where("id IN ?", imageIDs).Find(&images).Error; err != nil {
		log.Printf("Error loading image files: %v", err)
		return nil
	}
	return images
}

// chooseRepresentative selects the best representative from cluster members
func (cb *ClusterBuilder) chooseRepresentative(members []models.ImageFile) models.ImageFile {
	if len(members) == 0 {
		return models.ImageFile{}
	}

	best := members[0]
	for _, member := range members[1:] {
		if cb.isHigherQuality(member, best) {
			best = member
		}
	}
	return best
}

// isHigherQuality determines if image1 is higher quality than image2
func (cb *ClusterBuilder) isHigherQuality(image1, image2 models.ImageFile) bool {
	// Priority 1: File size (larger is generally better for images)
	if image1.FileSize != image2.FileSize {
		return image1.FileSize > image2.FileSize
	}

	// Priority 2: Resolution (width * height)
	var resolution1, resolution2 int64
	if image1.Width != nil && image1.Height != nil {
		resolution1 = int64(*image1.Width) * int64(*image1.Height)
	}
	if image2.Width != nil && image2.Height != nil {
		resolution2 = int64(*image2.Width) * int64(*image2.Height)
	}
	if resolution1 != resolution2 {
		return resolution1 > resolution2
	}

	// Priority 3: Newer modification time
	return image1.ModifiedAt.After(image2.ModifiedAt)
}

// persistClusters saves clusters to the database
func (cb *ClusterBuilder) persistClusters(clusters []DuplicateCluster, scanPassID uint) error {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("PANIC in persistClusters: %v", r)
		}
	}()

	log.Printf("DEBUG persistClusters: ENTRY - Starting to persist %d clusters for scan %d", len(clusters), scanPassID)

	if len(clusters) == 0 {
		log.Printf("DEBUG persistClusters: No clusters to persist, returning early")
		return nil
	}

	err := cb.db.Transaction(func(tx *gorm.DB) error {
		for i, cluster := range clusters {
			log.Printf("DEBUG persistClusters: Persisting cluster %d/%d: size=%d, rep_id=%d, confidence=%.3f",
				i+1, len(clusters), cluster.Size, cluster.Representative.ID, cluster.Confidence)

			// Create duplicate_clusters record
			dbCluster := map[string]interface{}{
				"representative_image_id": cluster.Representative.ID,
				"size_count":              cluster.Size,
				"confidence_score":        cluster.Confidence,
				"scan_pass_id":            scanPassID,
				"created_at":              time.Now(),
				"updated_at":              time.Now(),
			}

			var clusterID uint
			if err := tx.Table("duplicate_clusters").Create(dbCluster).Error; err != nil {
				log.Printf("ERROR persistClusters: Failed to create cluster record: %v", err)
				return fmt.Errorf("failed to create cluster: %w", err)
			}

			// Get the created cluster ID
			if err := tx.Table("duplicate_clusters").
				Where("representative_image_id = ? AND scan_pass_id = ?",
					cluster.Representative.ID, scanPassID).
				Select("id").
				Scan(&clusterID).Error; err != nil {
				log.Printf("ERROR persistClusters: Failed to get cluster ID: %v", err)
				return fmt.Errorf("failed to get cluster ID: %w", err)
			}

			log.Printf("DEBUG persistClusters: Created cluster with ID %d, creating %d members",
				clusterID, len(cluster.Members))

			// Create cluster_members records
			for j, member := range cluster.Members {
				clusterMember := map[string]interface{}{
					"cluster_id":        clusterID,
					"image_id":          member.ID,
					"confidence":        cluster.Confidence,
					"is_representative": member.ID == cluster.Representative.ID,
					"added_at":          time.Now(),
				}

				if err := tx.Table("cluster_members").Create(clusterMember).Error; err != nil {
					log.Printf("ERROR persistClusters: Failed to create cluster member %d/%d (image_id=%d): %v",
						j+1, len(cluster.Members), member.ID, err)
					return fmt.Errorf("failed to create cluster member: %w", err)
				}
			}
		}
		log.Printf("DEBUG persistClusters: Successfully persisted all %d clusters", len(clusters))
		return nil
	})

	if err != nil {
		log.Printf("ERROR persistClusters: Transaction failed: %v", err)
		return err
	}

	log.Printf("DEBUG persistClusters: Transaction committed successfully")
	log.Printf("DEBUG persistClusters: EXIT - Returning nil")
	return nil
}

// CandidatePair represents a pair of potentially similar images
type CandidatePair struct {
	Image1ID uint
	Image2ID uint
	Hash1    uint64
	Hash2    uint64
}

// ProcessIncremental processes new images against existing clusters
func (cb *ClusterBuilder) ProcessIncremental(newImages []models.ImageFile) error {
	// Load existing cluster representatives
	representatives, err := cb.loadClusterRepresentatives()
	if err != nil {
		return fmt.Errorf("failed to load cluster representatives: %w", err)
	}

	// Compare new images against representatives
	for _, newImage := range newImages {
		if newImage.ImageHash.IsZero() {
			continue
		}

		bestMatch, bestDistance := cb.findBestMatch(newImage, representatives)
		if bestDistance <= cb.threshold {
			// Add to existing cluster
			if err := cb.addToExistingCluster(newImage, bestMatch); err != nil {
				log.Printf("Error adding image %d to cluster: %v", newImage.ID, err)
			}
		} else {
			// Create new single-image cluster for potential future matches
			if err := cb.createSingleImageCluster(newImage); err != nil {
				log.Printf("Error creating cluster for image %d: %v", newImage.ID, err)
			}
		}
	}

	return nil
}

// loadClusterRepresentatives loads all cluster representatives
func (cb *ClusterBuilder) loadClusterRepresentatives() ([]models.ImageFile, error) {
	var representatives []models.ImageFile
	err := cb.db.Table("image_files").
		Joins("INNER JOIN duplicate_clusters ON image_files.id = duplicate_clusters.representative_image_id").
		Find(&representatives).Error
	return representatives, err
}

// findBestMatch finds the best matching representative for a new image
func (cb *ClusterBuilder) findBestMatch(newImage models.ImageFile, representatives []models.ImageFile) (models.ImageFile, int) {
	bestMatch := models.ImageFile{}
	bestDistance := 999

	newImageHashValue, err := strconv.ParseUint(newImage.ImageHash.String(), 10, 64)
	if err != nil {
		log.Printf("Warning: failed to parse hash for new image %d: %v", newImage.ID, err)
		return bestMatch, bestDistance
	}

	for _, rep := range representatives {
		if rep.ImageHash.IsZero() {
			continue
		}
		repHashValue, err := strconv.ParseUint(rep.ImageHash.String(), 10, 64)
		if err != nil {
			log.Printf("Warning: failed to parse hash for rep image %d: %v", rep.ID, err)
			continue
		}
		distance := HammingDistance(newImageHashValue, repHashValue)
		if distance < bestDistance {
			bestDistance = distance
			bestMatch = rep
		}
	}

	return bestMatch, bestDistance
}

// addToExistingCluster adds a new image to an existing cluster
func (cb *ClusterBuilder) addToExistingCluster(newImage models.ImageFile, representative models.ImageFile) error {
	// Find cluster ID for the representative
	var clusterID uint
	err := cb.db.Table("duplicate_clusters").
		Where("representative_image_id = ?", representative.ID).
		Select("id").
		Scan(&clusterID).Error
	if err != nil {
		return err
	}

	// Add member
	clusterMember := map[string]interface{}{
		"cluster_id":        clusterID,
		"image_id":          newImage.ID,
		"confidence":        cb.confidence,
		"is_representative": false,
		"added_at":          time.Now(),
	}

	if err := cb.db.Table("cluster_members").Create(clusterMember).Error; err != nil {
		return err
	}

	// Update cluster size and check if new image should be representative
	if cb.isHigherQuality(newImage, representative) {
		if err := cb.updateClusterRepresentative(clusterID, newImage.ID); err != nil {
			log.Printf("Error updating cluster representative: %v", err)
		}
	}

	// Update cluster size
	return cb.db.Table("duplicate_clusters").
		Where("id = ?", clusterID).
		UpdateColumn("size_count", gorm.Expr("size_count + 1")).
		Error
}

// updateClusterRepresentative updates the representative for a cluster
func (cb *ClusterBuilder) updateClusterRepresentative(clusterID, newRepID uint) error {
	return cb.db.Transaction(func(tx *gorm.DB) error {
		// Update old representative
		if err := tx.Table("cluster_members").
			Where("cluster_id = ? AND is_representative = true", clusterID).
			Update("is_representative", false).Error; err != nil {
			return err
		}

		// Set new representative
		if err := tx.Table("cluster_members").
			Where("cluster_id = ? AND image_id = ?", clusterID, newRepID).
			Update("is_representative", true).Error; err != nil {
			return err
		}

		// Update cluster table
		return tx.Table("duplicate_clusters").
			Where("id = ?", clusterID).
			Update("representative_image_id", newRepID).Error
	})
}

// createSingleImageCluster creates a new cluster with just one image
func (cb *ClusterBuilder) createSingleImageCluster(image models.ImageFile) error {
	dbCluster := map[string]interface{}{
		"representative_image_id": image.ID,
		"size_count":              1,
		"confidence_score":        1.0,
		"scan_pass_id":            image.ScanPassID,
		"created_at":              time.Now(),
		"updated_at":              time.Now(),
	}

	if err := cb.db.Table("duplicate_clusters").Create(dbCluster).Error; err != nil {
		return err
	}

	// Get cluster ID and create member record
	var clusterID uint
	if err := cb.db.Table("duplicate_clusters").
		Where("representative_image_id = ? AND scan_pass_id = ?",
			image.ID, image.ScanPassID).
		Select("id").
		Scan(&clusterID).Error; err != nil {
		return err
	}

	clusterMember := map[string]interface{}{
		"cluster_id":        clusterID,
		"image_id":          image.ID,
		"confidence":        1.0,
		"is_representative": true,
		"added_at":          time.Now(),
	}

	return cb.db.Table("cluster_members").Create(clusterMember).Error
}