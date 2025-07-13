-- +goose Up
-- +goose StatementBegin
-- ALTER TABLE image_files ADD COLUMN classification TEXT;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE image_files DROP COLUMN IF EXISTS classification;
-- +goose StatementEnd 