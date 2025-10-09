package clustering

import (
	"fmt"
	"log"
	"math/bits"
	"strconv"

	"github.com/szehnder/imagehoarder/pkg/models"
)

// LSHIndex implements Locality Sensitive Hashing for fast similarity lookups
type LSHIndex struct {
	buckets   map[string][]uint          // bucket_hash -> image_ids
	hashFuncs []HashFunction             // hash functions for bucketing
	threshold int                        // similarity threshold
}

// HashFunction represents a hash function for LSH
type HashFunction struct {
	mask uint64 // bit mask for extracting hash bits
	bits int    // number of bits to extract
}

// ImageRef represents a lightweight reference to an image
type ImageRef struct {
	ID   uint
	Hash uint64
}

// NewLSHIndex creates a new LSH index with specified parameters
func NewLSHIndex(numHashFunctions int, threshold int) *LSHIndex {
	hashFuncs := make([]HashFunction, numHashFunctions)

	// Create hash functions with different bit patterns
	for i := 0; i < numHashFunctions; i++ {
		// Use different bit patterns for each hash function
		// This distributes similar images across multiple buckets
		mask := createMask(16, i*8) // 16 bits starting at different offsets
		hashFuncs[i] = HashFunction{
			mask: mask,
			bits: 16,
		}
	}

	return &LSHIndex{
		buckets:   make(map[string][]uint),
		hashFuncs: hashFuncs,
		threshold: threshold,
	}
}

// createMask creates a bitmask for hash function
func createMask(numBits int, offset int) uint64 {
	mask := uint64((1 << numBits) - 1)
	return mask << (offset % 48) // Ensure we don't exceed 64 bits
}

// Add adds an image to the LSH index
func (lsh *LSHIndex) Add(imageRef ImageRef) {
	for _, hashFunc := range lsh.hashFuncs {
		bucketKey := lsh.getBucketKey(imageRef.Hash, hashFunc)
		lsh.buckets[bucketKey] = append(lsh.buckets[bucketKey], imageRef.ID)
	}
}

// getBucketKey extracts bucket key using hash function
func (lsh *LSHIndex) getBucketKey(hash uint64, hashFunc HashFunction) string {
	// Extract the bits using the mask, then shift to get the offset position
	// The mask is already positioned at the correct offset (see createMask)
	extracted := hash & hashFunc.mask
	return fmt.Sprintf("%x", extracted)
}

// FindSimilar finds images similar to the given image
func (lsh *LSHIndex) FindSimilar(imageRef ImageRef) []uint {
	candidateSet := make(map[uint]bool)

	// Check all relevant buckets
	for _, hashFunc := range lsh.hashFuncs {
		bucketKey := lsh.getBucketKey(imageRef.Hash, hashFunc)
		if candidates, exists := lsh.buckets[bucketKey]; exists {
			for _, candidateID := range candidates {
				if candidateID != imageRef.ID {
					candidateSet[candidateID] = true
				}
			}
		}
	}

	// Convert set to slice
	result := make([]uint, 0, len(candidateSet))
	for id := range candidateSet {
		result = append(result, id)
	}

	return result
}

// Remove removes an image from the LSH index
func (lsh *LSHIndex) Remove(imageRef ImageRef) {
	for _, hashFunc := range lsh.hashFuncs {
		bucketKey := lsh.getBucketKey(imageRef.Hash, hashFunc)
		if bucket, exists := lsh.buckets[bucketKey]; exists {
			// Remove the ID from the bucket
			for i, id := range bucket {
				if id == imageRef.ID {
					lsh.buckets[bucketKey] = append(bucket[:i], bucket[i+1:]...)
					break
				}
			}
			// Clean up empty buckets
			if len(lsh.buckets[bucketKey]) == 0 {
				delete(lsh.buckets, bucketKey)
			}
		}
	}
}

// GetBucketStats returns statistics about the LSH index
func (lsh *LSHIndex) GetBucketStats() map[string]interface{} {
	totalBuckets := len(lsh.buckets)
	totalImages := 0
	maxBucketSize := 0

	for _, bucket := range lsh.buckets {
		totalImages += len(bucket)
		if len(bucket) > maxBucketSize {
			maxBucketSize = len(bucket)
		}
	}

	avgBucketSize := 0.0
	if totalBuckets > 0 {
		avgBucketSize = float64(totalImages) / float64(totalBuckets)
	}

	return map[string]interface{}{
		"total_buckets":    totalBuckets,
		"total_images":     totalImages,
		"max_bucket_size":  maxBucketSize,
		"avg_bucket_size":  avgBucketSize,
		"hash_functions":   len(lsh.hashFuncs),
		"threshold":        lsh.threshold,
	}
}

// HammingDistance calculates the Hamming distance between two hashes
func HammingDistance(hash1, hash2 uint64) int {
	return bits.OnesCount64(hash1 ^ hash2)
}

// FromImageFiles creates ImageRef slice from ImageFile models
func FromImageFiles(images []models.ImageFile) []ImageRef {
	refs := make([]ImageRef, 0, len(images))
	for _, img := range images {
		if !img.ImageHash.IsZero() {
			hashValue, err := strconv.ParseUint(img.ImageHash.String(), 10, 64)
			if err != nil {
				log.Printf("Warning: failed to parse hash for image %d: %v", img.ID, err)
				continue
			}
			refs = append(refs, ImageRef{
				ID:   img.ID,
				Hash: hashValue,
			})
		}
	}
	return refs
}