package queue

// QueueMetadata holds display information and descriptions for queues
type QueueMetadata struct {
	ID          string
	DisplayName string
	Description string
	Order       int
}

var queueMetadataMap = map[string]QueueMetadata{
	"hash_processing": {
		ID:          "hash_processing",
		DisplayName: "Image Fingerprint",
		Description: "Generates unique fingerprints for each image using perceptual hashing. These fingerprints allow us to identify similar images even if they've been resized, compressed, or slightly modified. Think of it like creating a DNA signature for each photo.",
		Order:       1,
	},
	"comparison": {
		ID:          "comparison",
		DisplayName: "Smart Comparison",
		Description: "Groups similar images together by comparing their fingerprints. This finds potential duplicates, different quality versions of the same photo, crops, and variations. The clustering algorithm identifies which images are likely the same scene or subject.",
		Order:       2,
	},
	"exif_processing": {
		ID:          "exif_processing",
		DisplayName: "Metadata Extraction",
		Description: "Extracts detailed information embedded in your images such as camera model, date taken, location (GPS), dimensions, and other technical details. This metadata helps identify original photos and understand when and where they were captured.",
		Order:       3,
	},
	"classification": {
		ID:          "classification",
		DisplayName: "AI Classification",
		Description: "Uses artificial intelligence to automatically categorize images by content type (photos, screenshots, logos, documents, etc.). This helps you quickly filter and organize your image collection by identifying what each image contains.",
		Order:       4,
	},
}

// GetQueueMetadata returns metadata for a queue by name
func GetQueueMetadata(queueName string) QueueMetadata {
	if meta, exists := queueMetadataMap[queueName]; exists {
		return meta
	}
	// Return default metadata if not found
	return QueueMetadata{
		ID:          queueName,
		DisplayName: queueName,
		Description: "Processing queue for " + queueName,
		Order:       999,
	}
}

// GetOrderedQueueNames returns queue names in display order
func GetOrderedQueueNames() []string {
	return []string{
		"hash_processing",
		"comparison",
		"exif_processing",
		"classification",
	}
}

// GetQueueMetadataMap returns all queue metadata
func GetQueueMetadataMap() map[string]QueueMetadata {
	return queueMetadataMap
}
