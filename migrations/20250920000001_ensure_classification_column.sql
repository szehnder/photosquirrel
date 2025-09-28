-- +goose Up
-- +goose StatementBegin
-- Ensure classification column exists (safe to run multiple times)
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_name = 'image_files' AND column_name = 'classification'
    ) THEN
        ALTER TABLE image_files ADD COLUMN classification TEXT;
    END IF;
END $$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- This is safe because we only drop if we added it
-- ALTER TABLE image_files DROP COLUMN IF EXISTS classification;
-- +goose StatementEnd