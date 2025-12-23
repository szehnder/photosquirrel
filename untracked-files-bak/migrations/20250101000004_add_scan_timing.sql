-- +goose Up
-- +goose StatementBegin
CREATE TABLE scan_timings (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    scan_pass_id BIGINT NOT NULL REFERENCES scan_passes(id) ON DELETE CASCADE,
    
    -- Overall scan timing
    total_duration BIGINT NOT NULL DEFAULT 0, -- nanoseconds
    
    -- File discovery phase
    file_discovery_start TIMESTAMP WITH TIME ZONE,
    file_discovery_end TIMESTAMP WITH TIME ZONE,
    file_discovery_duration BIGINT NOT NULL DEFAULT 0, -- nanoseconds
    
    -- Database operations
    db_enqueue_start TIMESTAMP WITH TIME ZONE,
    db_enqueue_end TIMESTAMP WITH TIME ZONE,
    db_enqueue_duration BIGINT NOT NULL DEFAULT 0, -- nanoseconds
    
    -- Image processing phase
    processing_start TIMESTAMP WITH TIME ZONE,
    processing_end TIMESTAMP WITH TIME ZONE,
    processing_duration BIGINT NOT NULL DEFAULT 0, -- nanoseconds
    
    -- Hash generation timing
    hash_generation_start TIMESTAMP WITH TIME ZONE,
    hash_generation_end TIMESTAMP WITH TIME ZONE,
    hash_generation_duration BIGINT NOT NULL DEFAULT 0, -- nanoseconds
    
    -- EXIF extraction timing
    exif_extraction_start TIMESTAMP WITH TIME ZONE,
    exif_extraction_end TIMESTAMP WITH TIME ZONE,
    exif_extraction_duration BIGINT NOT NULL DEFAULT 0, -- nanoseconds
    
    -- Dimension extraction timing
    dimension_extraction_start TIMESTAMP WITH TIME ZONE,
    dimension_extraction_end TIMESTAMP WITH TIME ZONE,
    dimension_extraction_duration BIGINT NOT NULL DEFAULT 0, -- nanoseconds
    
    -- Duplicate detection phase
    duplicate_detection_start TIMESTAMP WITH TIME ZONE,
    duplicate_detection_end TIMESTAMP WITH TIME ZONE,
    duplicate_detection_duration BIGINT NOT NULL DEFAULT 0, -- nanoseconds
    
    -- Classification phase (if enabled)
    classification_start TIMESTAMP WITH TIME ZONE,
    classification_end TIMESTAMP WITH TIME ZONE,
    classification_duration BIGINT NOT NULL DEFAULT 0, -- nanoseconds
    
    -- Performance metrics
    images_per_second DOUBLE PRECISION NOT NULL DEFAULT 0,
    average_hash_time BIGINT NOT NULL DEFAULT 0, -- nanoseconds per image
    average_exif_time BIGINT NOT NULL DEFAULT 0, -- nanoseconds per image
    average_dimension_time BIGINT NOT NULL DEFAULT 0, -- nanoseconds per image
    average_classification_time BIGINT NOT NULL DEFAULT 0, -- nanoseconds per image
    
    -- Worker pool metrics
    concurrent_workers INTEGER NOT NULL DEFAULT 0,
    worker_utilization DOUBLE PRECISION NOT NULL DEFAULT 0, -- percentage
    
    -- Error tracking
    hash_errors INTEGER NOT NULL DEFAULT 0,
    exif_errors INTEGER NOT NULL DEFAULT 0,
    dimension_errors INTEGER NOT NULL DEFAULT 0,
    classification_errors INTEGER NOT NULL DEFAULT 0,
    
    -- Memory and resource usage (if available)
    peak_memory_usage BIGINT NOT NULL DEFAULT 0, -- bytes
    average_cpu_usage DOUBLE PRECISION NOT NULL DEFAULT 0 -- percentage
);

-- Create indexes for performance
CREATE INDEX idx_scan_timings_scan_pass_id ON scan_timings(scan_pass_id);
CREATE INDEX idx_scan_timings_created_at ON scan_timings(created_at);
CREATE INDEX idx_scan_timings_total_duration ON scan_timings(total_duration);

-- Create a view for timing summaries
CREATE VIEW scan_timing_summaries AS
SELECT 
    st.scan_pass_id,
    sp.target,
    sp.images_found,
    sp.potential_matches,
    st.total_duration,
    st.file_discovery_duration,
    st.processing_duration,
    st.duplicate_detection_duration,
    st.classification_duration,
    st.images_per_second,
    st.concurrent_workers,
    st.hash_errors + st.exif_errors + st.dimension_errors + st.classification_errors as total_errors,
    CASE 
        WHEN sp.images_found > 0 THEN 
            (st.hash_errors + st.exif_errors + st.dimension_errors + st.classification_errors)::float / sp.images_found * 100
        ELSE 0 
    END as error_rate,
    st.created_at
FROM scan_timings st
JOIN scan_passes sp ON st.scan_pass_id = sp.id
ORDER BY st.created_at DESC;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP VIEW IF EXISTS scan_timing_summaries;
DROP TABLE IF EXISTS scan_timings;
-- +goose StatementEnd 