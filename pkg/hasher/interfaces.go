package hasher

import (
	"image"

	"github.com/corona10/goimagehash"
)

// HashAlgorithm represents different hashing algorithms
type HashAlgorithm string

const (
	AlgorithmAverage    HashAlgorithm = "average"
	AlgorithmDifference HashAlgorithm = "difference"
	AlgorithmPerception HashAlgorithm = "perception"
	AlgorithmWavelet    HashAlgorithm = "wavelet"
	AlgorithmHybrid     HashAlgorithm = "hybrid"
)

// ImageHasher defines the interface for image hashing
type ImageHasher interface {
	// ComputeHash generates a hash for the given image
	ComputeHash(img image.Image) (*goimagehash.ImageHash, error)

	// GetAlgorithm returns the algorithm used by this hasher
	GetAlgorithm() HashAlgorithm

	// GetHashSize returns the size of the hash in bits
	GetHashSize() int
}

// MultiHasher can compute multiple hashes for an image
type MultiHasher interface {
	// ComputeMultipleHashes generates multiple hashes using different algorithms
	ComputeMultipleHashes(img image.Image) (map[HashAlgorithm]*goimagehash.ImageHash, error)

	// GetSupportedAlgorithms returns the list of supported algorithms
	GetSupportedAlgorithms() []HashAlgorithm
}

// HashSelector determines which algorithm to use for a given image
type HashSelector interface {
	// SelectAlgorithm chooses the best algorithm for the given image characteristics
	SelectAlgorithm(imageInfo ImageInfo) HashAlgorithm

	// SelectAlgorithms chooses multiple algorithms for hybrid hashing
	SelectAlgorithms(imageInfo ImageInfo) []HashAlgorithm
}

// ImageInfo contains metadata about an image for algorithm selection
type ImageInfo struct {
	Width       int
	Height      int
	Size        int64
	Format      string
	IsPhoto     bool
	IsScreenshot bool
	IsGraphic   bool
}

// HashComparator provides methods for comparing hashes
type HashComparator interface {
	// Compare computes the distance between two hashes
	Compare(hash1, hash2 *goimagehash.ImageHash) (int, error)

	// CompareMultiple computes distances for multiple hash pairs and combines them
	CompareMultiple(hashes1, hashes2 map[HashAlgorithm]*goimagehash.ImageHash) (float64, error)
}