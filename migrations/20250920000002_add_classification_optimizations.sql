-- +goose Up
-- +goose StatementBegin

-- Now that classification column exists, add the performance optimizations

-- Classification index
CREATE INDEX IF NOT EXISTS idx_image_files_classification
ON image_files (classification) WHERE classification IS NOT NULL;

-- Classification summary materialized view
CREATE MATERIALIZED VIEW IF NOT EXISTS classification_summary AS
SELECT
    classification,
    COUNT(*) as image_count,
    ROUND(COUNT(*)::decimal / (SELECT COUNT(*) FROM image_files WHERE classification IS NOT NULL) * 100, 2) as percentage,
    SUM(file_size) as total_size_bytes,
    AVG(file_size) as avg_file_size,
    MIN(created_at) as first_classified,
    MAX(updated_at) as last_updated
FROM image_files
WHERE classification IS NOT NULL AND classification != ''
GROUP BY classification
ORDER BY image_count DESC;

-- Create indexes on the materialized view
CREATE INDEX IF NOT EXISTS idx_class_summary_classification ON classification_summary(classification);
CREATE INDEX IF NOT EXISTS idx_class_summary_count ON classification_summary(image_count DESC);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Drop classification optimizations
DROP INDEX IF EXISTS idx_class_summary_count;
DROP INDEX IF EXISTS idx_class_summary_classification;
DROP MATERIALIZED VIEW IF EXISTS classification_summary;
DROP INDEX IF EXISTS idx_image_files_classification;

-- +goose StatementEnd