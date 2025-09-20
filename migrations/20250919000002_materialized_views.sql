-- +goose Up
-- Performance Optimization: Materialized Views for Analytics

-- Materialized view for duplicate statistics by folder
CREATE MATERIALIZED VIEW IF NOT EXISTS duplicate_stats_by_folder AS
SELECT
    SUBSTRING(i.file_path FROM 1 FOR POSITION('/' IN REVERSE(i.file_path)) - 1) AS folder_path,
    COUNT(DISTINCT i.id) as total_images,
    COUNT(DISTINCT pm.id) as potential_duplicates,
    ROUND(COUNT(DISTINCT pm.id)::decimal / COUNT(DISTINCT i.id) * 100, 2) as duplicate_percentage,
    SUM(i.file_size) as total_size_bytes,
    AVG(i.file_size) as avg_file_size,
    MIN(i.created_at) as first_scan_date,
    MAX(i.updated_at) as last_updated
FROM image_files i
LEFT JOIN potential_matches pm ON (i.id = pm.target OR i.id = pm.match)
GROUP BY folder_path
HAVING COUNT(DISTINCT i.id) > 0;

-- Create index on the materialized view
CREATE INDEX IF NOT EXISTS idx_dup_stats_folder_path ON duplicate_stats_by_folder(folder_path);
CREATE INDEX IF NOT EXISTS idx_dup_stats_duplicate_pct ON duplicate_stats_by_folder(duplicate_percentage DESC);

-- Materialized view for classification summary
-- Note: Classification column may not exist yet, will be created in a later migration
-- CREATE MATERIALIZED VIEW IF NOT EXISTS classification_summary AS
-- SELECT
--     classification,
--     COUNT(*) as image_count,
--     ROUND(COUNT(*)::decimal / (SELECT COUNT(*) FROM image_files WHERE classification IS NOT NULL) * 100, 2) as percentage,
--     -- AVG(confidence) as avg_confidence, -- confidence column doesn't exist
--     SUM(file_size) as total_size_bytes,
--     AVG(file_size) as avg_file_size,
--     MIN(created_at) as first_classified,
--     MAX(updated_at) as last_updated
-- FROM image_files
-- WHERE classification IS NOT NULL AND classification != ''
-- GROUP BY classification
-- ORDER BY image_count DESC;

-- Create index on the materialized view
-- CREATE INDEX IF NOT EXISTS idx_class_summary_classification ON classification_summary(classification);
-- CREATE INDEX IF NOT EXISTS idx_class_summary_count ON classification_summary(image_count DESC);

-- Materialized view for scan pass performance metrics
CREATE MATERIALIZED VIEW IF NOT EXISTS scan_pass_metrics AS
SELECT
    sp.id as scan_pass_id,
    sp.target,
    sp.start_time,
    sp.finished_time,
    sp.duration,
    sp.files_found,
    sp.images_found,
    sp.potential_matches,
    CASE WHEN sp.files_found > 0 THEN ROUND(sp.images_found::decimal / sp.files_found * 100, 2) ELSE 0 END as processing_percentage,
    CASE WHEN sp.images_found > 0 THEN ROUND(sp.potential_matches::decimal / sp.images_found * 100, 2) ELSE 0 END as duplicate_rate,
    COUNT(DISTINCT i.id) as actual_images,
    SUM(i.file_size) as total_processed_bytes,
    AVG(i.file_size) as avg_file_size,
    COUNT(CASE WHEN i.hash_error IS NOT NULL THEN 1 END) as hash_errors,
    COUNT(CASE WHEN i.exif_error IS NOT NULL THEN 1 END) as exif_errors,
    COUNT(CASE WHEN i.decode_error IS NOT NULL THEN 1 END) as decode_errors
FROM scan_passes sp
LEFT JOIN image_files i ON sp.id = i.scan_pass_id
GROUP BY sp.id, sp.target, sp.start_time, sp.finished_time,
         sp.duration, sp.files_found, sp.images_found, sp.potential_matches;

-- Create indexes on scan pass metrics
CREATE INDEX IF NOT EXISTS idx_scan_metrics_scan_pass_id ON scan_pass_metrics(scan_pass_id);
CREATE INDEX IF NOT EXISTS idx_scan_metrics_target ON scan_pass_metrics(target);
CREATE INDEX IF NOT EXISTS idx_scan_metrics_duplicate_rate ON scan_pass_metrics(duplicate_rate DESC);

-- Materialized view for hash collision analysis (commented out - average_hash column doesn't exist yet)
-- CREATE MATERIALIZED VIEW IF NOT EXISTS hash_collision_analysis AS
-- SELECT
--     average_hash,
--     COUNT(*) as collision_count,
--     ARRAY_AGG(DISTINCT file_path ORDER BY file_path) as file_paths,
--     ARRAY_AGG(DISTINCT file_size ORDER by file_size) as file_sizes,
--     MIN(file_size) as min_file_size,
--     MAX(file_size) as max_file_size,
--     AVG(file_size) as avg_file_size,
--     MIN(created_at) as first_seen,
--     MAX(updated_at) as last_updated
-- FROM image_files
-- WHERE average_hash IS NOT NULL
-- GROUP BY average_hash
-- HAVING COUNT(*) > 1
-- ORDER BY collision_count DESC;

-- Create index on hash collision analysis
-- CREATE INDEX IF NOT EXISTS idx_hash_collision_hash ON hash_collision_analysis(average_hash);
-- CREATE INDEX IF NOT EXISTS idx_hash_collision_count ON hash_collision_analysis(collision_count DESC);

-- Function to refresh all materialized views (commented out for now)
-- CREATE OR REPLACE FUNCTION refresh_performance_views()
-- RETURNS void AS $$
-- BEGIN
--     REFRESH MATERIALIZED VIEW duplicate_stats_by_folder;
--     REFRESH MATERIALIZED VIEW classification_summary;
--     REFRESH MATERIALIZED VIEW scan_pass_metrics;
--     -- REFRESH MATERIALIZED VIEW hash_collision_analysis; -- commented out
-- END;
-- $$ LANGUAGE plpgsql;

-- Create a function to automatically refresh views (can be called by cron)
-- CREATE OR REPLACE FUNCTION auto_refresh_views()
-- RETURNS void AS $$
-- BEGIN
--     -- Only refresh if there have been recent changes
--     IF EXISTS (
--         SELECT 1 FROM image_files
--         WHERE updated_at > (
--             SELECT COALESCE(MAX(last_updated), '1970-01-01'::timestamp)
--             FROM scan_pass_metrics
--         )
--     ) THEN
--         PERFORM refresh_performance_views();
--     END IF;
-- END;
-- $$ LANGUAGE plpgsql;

-- +goose Down
-- Drop materialized views and functions
-- DROP FUNCTION IF EXISTS auto_refresh_views();
-- DROP FUNCTION IF EXISTS refresh_performance_views();

-- DROP MATERIALIZED VIEW IF EXISTS hash_collision_analysis;
DROP MATERIALIZED VIEW IF EXISTS scan_pass_metrics;
-- DROP MATERIALIZED VIEW IF EXISTS classification_summary;
DROP MATERIALIZED VIEW IF EXISTS duplicate_stats_by_folder;