-- +goose Up
-- +goose StatementBegin

-- Add fields to scan_passes table for incremental scanning support
ALTER TABLE scan_passes
ADD COLUMN previous_scan_id INTEGER REFERENCES scan_passes(id),
ADD COLUMN scan_type VARCHAR(50) DEFAULT 'full',
ADD COLUMN baseline_created BOOLEAN DEFAULT false;

-- Create folder scan history table
CREATE TABLE folder_scan_histories (
    id SERIAL PRIMARY KEY,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    folder_path VARCHAR(1000) NOT NULL UNIQUE,
    last_scan_id INTEGER NOT NULL REFERENCES scan_passes(id),
    last_scan_date TIMESTAMP NOT NULL,
    file_count BIGINT NOT NULL,
    image_count BIGINT NOT NULL
);

-- Add indexes for performance
CREATE INDEX IF NOT EXISTS idx_image_files_filepath ON image_files(file_path);
CREATE INDEX IF NOT EXISTS idx_image_files_modified_at ON image_files(modified_at);
CREATE INDEX IF NOT EXISTS idx_folder_scan_histories_path ON folder_scan_histories(folder_path);
CREATE INDEX IF NOT EXISTS idx_scan_passes_previous ON scan_passes(previous_scan_id);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Drop indexes
DROP INDEX IF EXISTS idx_scan_passes_previous;
DROP INDEX IF EXISTS idx_folder_scan_histories_path;
DROP INDEX IF EXISTS idx_image_files_modified_at;
DROP INDEX IF EXISTS idx_image_files_filepath;

-- Drop table
DROP TABLE IF EXISTS folder_scan_histories;

-- Remove columns from scan_passes
ALTER TABLE scan_passes
DROP COLUMN IF EXISTS baseline_created,
DROP COLUMN IF EXISTS scan_type,
DROP COLUMN IF EXISTS previous_scan_id;

-- +goose StatementEnd