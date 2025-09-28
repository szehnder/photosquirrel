package image_classifier

import "github.com/szehnder/imagehoarder/pkg/interfaces"

// Re-export interfaces for backward compatibility
type ClassificationProvider = interfaces.ClassificationProvider
type ClassificationConfig = interfaces.ClassificationConfig
type ClassificationResult = interfaces.ClassificationResult