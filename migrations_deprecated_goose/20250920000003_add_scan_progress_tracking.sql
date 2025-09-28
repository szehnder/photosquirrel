-- +goose Up
-- +goose StatementBegin

-- Add progress tracking fields to scan_passes table
ALTER TABLE scan_passes
ADD COLUMN images_processed BIGINT DEFAULT 0,
ADD COLUMN status VARCHAR(50) DEFAULT 'pending',
ADD COLUMN current_step TEXT;

-- Create index for faster status queries
CREATE INDEX IF NOT EXISTS idx_scan_passes_status ON scan_passes(status);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Remove progress tracking fields
DROP INDEX IF EXISTS idx_scan_passes_status;
ALTER TABLE scan_passes
DROP COLUMN IF EXISTS current_step,
DROP COLUMN IF EXISTS status,
DROP COLUMN IF EXISTS images_processed;

-- +goose StatementEnd