-- +goose Up
-- +goose StatementBegin

-- Add fields to track which image was selected and if it was moved
ALTER TABLE potential_matches ADD COLUMN IF NOT EXISTS selected_image_id BIGINT;
ALTER TABLE potential_matches ADD COLUMN IF NOT EXISTS moved_image_id BIGINT;
ALTER TABLE potential_matches ADD COLUMN IF NOT EXISTS decision_type VARCHAR(20); -- 'keep-original', 'keep-match', 'keep-both'
ALTER TABLE potential_matches ADD COLUMN IF NOT EXISTS decision_made_at TIMESTAMP;

-- Add indexes for better performance
CREATE INDEX IF NOT EXISTS idx_potential_matches_selected_image ON potential_matches(selected_image_id);
CREATE INDEX IF NOT EXISTS idx_potential_matches_moved_image ON potential_matches(moved_image_id);
CREATE INDEX IF NOT EXISTS idx_potential_matches_decision_type ON potential_matches(decision_type);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Remove the added columns
ALTER TABLE potential_matches DROP COLUMN IF EXISTS selected_image_id;
ALTER TABLE potential_matches DROP COLUMN IF EXISTS moved_image_id;
ALTER TABLE potential_matches DROP COLUMN IF EXISTS decision_type;
ALTER TABLE potential_matches DROP COLUMN IF EXISTS decision_made_at;

-- Remove the indexes
DROP INDEX IF EXISTS idx_potential_matches_selected_image;
DROP INDEX IF EXISTS idx_potential_matches_moved_image;
DROP INDEX IF EXISTS idx_potential_matches_decision_type;

-- +goose StatementEnd 