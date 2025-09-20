-- +goose Up
-- +goose StatementBegin
CREATE INDEX idx_image_files_file_name ON image_files (file_name);
CREATE INDEX idx_image_files_file_size ON image_files (file_size);
CREATE INDEX idx_image_files_created_at ON image_files (created_at);
CREATE INDEX idx_image_files_modified_at ON image_files (modified_at);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX idx_image_files_file_name;
DROP INDEX idx_image_files_file_size;
DROP INDEX idx_image_files_created_at;
DROP INDEX idx_image_files_modified_at;
-- +goose StatementEnd
