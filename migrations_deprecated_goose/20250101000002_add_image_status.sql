-- +goose Up
-- +goose StatementBegin
-- ALTER TABLE image_files ADD COLUMN status VARCHAR(20) DEFAULT 'active' NOT NULL;
CREATE INDEX idx_image_files_status ON image_files(status);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_image_files_status;
ALTER TABLE image_files DROP COLUMN IF EXISTS status;
-- +goose StatementEnd 