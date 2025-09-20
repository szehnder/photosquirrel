-- +goose Up
-- Database Performance Optimization: Advanced Index Creation

-- Composite indexes for common query patterns
CREATE INDEX IF NOT EXISTS idx_image_files_scan_status
ON image_files (scan_pass_id, status);

CREATE INDEX IF NOT EXISTS idx_potential_matches_confidence
ON potential_matches (confidence DESC, created_at);

-- Hash indexes for exact hash lookups (only if not already exists)
-- These columns don't exist yet, commenting out for now
-- CREATE INDEX IF NOT EXISTS idx_image_files_average_hash
-- ON image_files USING hash (average_hash) WHERE average_hash IS NOT NULL;

-- CREATE INDEX IF NOT EXISTS idx_image_files_difference_hash
-- ON image_files USING hash (difference_hash) WHERE difference_hash IS NOT NULL;

-- CREATE INDEX IF NOT EXISTS idx_image_files_perception_hash
-- ON image_files USING hash (perception_hash) WHERE perception_hash IS NOT NULL;

-- Partial indexes for filtered queries
CREATE INDEX IF NOT EXISTS idx_active_images
ON image_files (created_at) WHERE status = 'active';

CREATE INDEX IF NOT EXISTS idx_processed_images
ON image_files (scan_pass_id, updated_at) WHERE status = 'processed';

-- Covering indexes to avoid table lookups
CREATE INDEX IF NOT EXISTS idx_image_files_cover_basic
ON image_files (id) INCLUDE (file_path, file_size, created_at);

-- CREATE INDEX IF NOT EXISTS idx_image_files_cover_hashes
-- ON image_files (scan_pass_id) INCLUDE (average_hash, difference_hash, perception_hash);

-- Indexes for classification queries
-- Note: Classification column may not exist yet, will be added in a later migration
-- CREATE INDEX IF NOT EXISTS idx_image_files_classification
-- ON image_files (classification) WHERE classification IS NOT NULL;

-- Indexes for duplicate detection
CREATE INDEX IF NOT EXISTS idx_potential_matches_lookup
ON potential_matches (target, match);

CREATE INDEX IF NOT EXISTS idx_potential_matches_reverse
ON potential_matches (match, target);

-- Indexes for temporal queries
CREATE INDEX IF NOT EXISTS idx_scan_passes_created
ON scan_passes (created_at DESC);

CREATE INDEX IF NOT EXISTS idx_image_files_modified
ON image_files (modified_at);

-- Composite index for duplicate detection workflow
CREATE INDEX IF NOT EXISTS idx_image_files_duplicate_workflow
ON image_files (scan_pass_id, image_hash, file_size) WHERE status = 'processed';

-- +goose Down
-- Drop all created indexes
DROP INDEX IF EXISTS idx_image_files_scan_status;
DROP INDEX IF EXISTS idx_potential_matches_confidence;
-- DROP INDEX IF EXISTS idx_image_files_average_hash;
-- DROP INDEX IF EXISTS idx_image_files_difference_hash;
-- DROP INDEX IF EXISTS idx_image_files_perception_hash;
DROP INDEX IF EXISTS idx_active_images;
DROP INDEX IF EXISTS idx_processed_images;
DROP INDEX IF EXISTS idx_image_files_cover_basic;
-- DROP INDEX IF EXISTS idx_image_files_cover_hashes;
-- DROP INDEX IF EXISTS idx_image_files_classification;
DROP INDEX IF EXISTS idx_potential_matches_lookup;
DROP INDEX IF EXISTS idx_potential_matches_reverse;
DROP INDEX IF EXISTS idx_scan_passes_created;
DROP INDEX IF EXISTS idx_image_files_modified;
DROP INDEX IF EXISTS idx_image_files_duplicate_workflow;