package hasher

import (
	"fmt"
	"image"

	"github.com/corona10/goimagehash"
)

// StandardHasher implements basic hashing algorithms
type StandardHasher struct {
	algorithm HashAlgorithm
}

// NewStandardHasher creates a new standard hasher
func NewStandardHasher(algorithm HashAlgorithm) *StandardHasher {
	return &StandardHasher{
		algorithm: algorithm,
	}
}

func (h *StandardHasher) ComputeHash(img image.Image) (*goimagehash.ImageHash, error) {
	switch h.algorithm {
	case AlgorithmAverage:
		return goimagehash.AverageHash(img)
	case AlgorithmDifference:
		return goimagehash.DifferenceHash(img)
	case AlgorithmPerception:
		return goimagehash.PerceptionHash(img)
	case AlgorithmWavelet:
		// WaveletHash is not available in goimagehash, fall back to PerceptionHash
		return goimagehash.PerceptionHash(img)
	default:
		return nil, fmt.Errorf("unsupported algorithm: %s", h.algorithm)
	}
}

func (h *StandardHasher) GetAlgorithm() HashAlgorithm {
	return h.algorithm
}

func (h *StandardHasher) GetHashSize() int {
	switch h.algorithm {
	case AlgorithmWavelet:
		return 64 // Wavelet hash is typically 64 bits
	default:
		return 64 // Most algorithms use 64 bits
	}
}

// HybridHasher computes multiple hashes and combines them
type HybridHasher struct {
	algorithms []HashAlgorithm
	hashers    map[HashAlgorithm]ImageHasher
}

// NewHybridHasher creates a new hybrid hasher
func NewHybridHasher(algorithms []HashAlgorithm) *HybridHasher {
	hashers := make(map[HashAlgorithm]ImageHasher)
	for _, algo := range algorithms {
		hashers[algo] = NewStandardHasher(algo)
	}

	return &HybridHasher{
		algorithms: algorithms,
		hashers:    hashers,
	}
}

func (h *HybridHasher) ComputeHash(img image.Image) (*goimagehash.ImageHash, error) {
	// For hybrid hashing, we'll use the first algorithm as the primary
	// and store additional hashes in metadata or a separate field
	if len(h.algorithms) == 0 {
		return nil, fmt.Errorf("no algorithms specified for hybrid hasher")
	}

	primaryHasher := h.hashers[h.algorithms[0]]
	return primaryHasher.ComputeHash(img)
}

func (h *HybridHasher) ComputeMultipleHashes(img image.Image) (map[HashAlgorithm]*goimagehash.ImageHash, error) {
	results := make(map[HashAlgorithm]*goimagehash.ImageHash)

	for _, algo := range h.algorithms {
		hasher := h.hashers[algo]
		hash, err := hasher.ComputeHash(img)
		if err != nil {
			return nil, fmt.Errorf("failed to compute %s hash: %w", algo, err)
		}
		results[algo] = hash
	}

	return results, nil
}

func (h *HybridHasher) GetSupportedAlgorithms() []HashAlgorithm {
	return h.algorithms
}

func (h *HybridHasher) GetAlgorithm() HashAlgorithm {
	return AlgorithmHybrid
}

func (h *HybridHasher) GetHashSize() int {
	// For hybrid, return the size of the primary algorithm
	if len(h.algorithms) > 0 {
		return h.hashers[h.algorithms[0]].GetHashSize()
	}
	return 64
}

// SmartHashSelector selects algorithms based on image characteristics
type SmartHashSelector struct {
	defaultAlgorithm HashAlgorithm
}

// NewSmartHashSelector creates a new smart hash selector
func NewSmartHashSelector(defaultAlgorithm HashAlgorithm) *SmartHashSelector {
	return &SmartHashSelector{
		defaultAlgorithm: defaultAlgorithm,
	}
}

func (s *SmartHashSelector) SelectAlgorithm(imageInfo ImageInfo) HashAlgorithm {
	// Algorithm selection logic based on image characteristics

	// For screenshots and graphics, use difference hash (better for UI elements)
	if imageInfo.IsScreenshot || imageInfo.IsGraphic {
		return AlgorithmDifference
	}

	// For very large images, use average hash (faster)
	if imageInfo.Width*imageInfo.Height > 4000000 { // > 4MP
		return AlgorithmAverage
	}

	// For photos, use perception hash (better for natural images)
	if imageInfo.IsPhoto {
		return AlgorithmPerception
	}

	// For small images, use wavelet hash (more precise)
	if imageInfo.Width*imageInfo.Height < 100000 { // < 100K pixels
		return AlgorithmWavelet
	}

	return s.defaultAlgorithm
}

func (s *SmartHashSelector) SelectAlgorithms(imageInfo ImageInfo) []HashAlgorithm {
	// For hybrid hashing, select multiple complementary algorithms

	primary := s.SelectAlgorithm(imageInfo)
	algorithms := []HashAlgorithm{primary}

	// Add complementary algorithms based on image type
	if imageInfo.IsPhoto {
		// For photos, combine perception and wavelet for better accuracy
		if primary != AlgorithmWavelet {
			algorithms = append(algorithms, AlgorithmWavelet)
		}
		if primary != AlgorithmAverage {
			algorithms = append(algorithms, AlgorithmAverage)
		}
	} else if imageInfo.IsScreenshot {
		// For screenshots, combine difference and average
		if primary != AlgorithmAverage {
			algorithms = append(algorithms, AlgorithmAverage)
		}
	} else {
		// For other types, use a balanced approach
		if primary != AlgorithmPerception {
			algorithms = append(algorithms, AlgorithmPerception)
		}
	}

	return algorithms
}

// AdvancedHashComparator provides enhanced hash comparison
type AdvancedHashComparator struct {
	weights map[HashAlgorithm]float64
}

// NewAdvancedHashComparator creates a new advanced hash comparator
func NewAdvancedHashComparator() *AdvancedHashComparator {
	// Default weights for different algorithms
	weights := map[HashAlgorithm]float64{
		AlgorithmAverage:    1.0,
		AlgorithmDifference: 1.2, // Slightly higher weight for UI elements
		AlgorithmPerception: 1.1, // Good for photos
		AlgorithmWavelet:    0.9, // More sensitive, lower weight
	}

	return &AdvancedHashComparator{
		weights: weights,
	}
}

func (c *AdvancedHashComparator) Compare(hash1, hash2 *goimagehash.ImageHash) (int, error) {
	return hash1.Distance(hash2)
}

func (c *AdvancedHashComparator) CompareMultiple(hashes1, hashes2 map[HashAlgorithm]*goimagehash.ImageHash) (float64, error) {
	if len(hashes1) == 0 || len(hashes2) == 0 {
		return 0, fmt.Errorf("empty hash maps provided")
	}

	var totalDistance float64
	var totalWeight float64

	// Compare each pair of hashes and weight them
	for algo, hash1 := range hashes1 {
		hash2, exists := hashes2[algo]
		if !exists {
			continue
		}

		distance, err := hash1.Distance(hash2)
		if err != nil {
			return 0, fmt.Errorf("failed to compare %s hashes: %w", algo, err)
		}

		weight := c.weights[algo]
		totalDistance += float64(distance) * weight
		totalWeight += weight
	}

	if totalWeight == 0 {
		return 0, fmt.Errorf("no common algorithms found")
	}

	// Return weighted average distance
	return totalDistance / totalWeight, nil
}

// SetAlgorithmWeight sets the weight for a specific algorithm
func (c *AdvancedHashComparator) SetAlgorithmWeight(algorithm HashAlgorithm, weight float64) {
	c.weights[algorithm] = weight
}