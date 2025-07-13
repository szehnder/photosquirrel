-- +goose Up
-- +goose StatementBegin

-- Add image dimensions to image_files table
ALTER TABLE image_files ADD COLUMN IF NOT EXISTS width INTEGER;
ALTER TABLE image_files ADD COLUMN IF NOT EXISTS height INTEGER;
ALTER TABLE image_files ADD COLUMN IF NOT EXISTS aspect_ratio DECIMAL(10,6);

-- Add indexes for better performance
CREATE INDEX IF NOT EXISTS idx_image_files_width ON image_files(width);
CREATE INDEX IF NOT EXISTS idx_image_files_height ON image_files(height);
CREATE INDEX IF NOT EXISTS idx_image_files_aspect_ratio ON image_files(aspect_ratio);

-- Create a function to calculate advanced confidence scores
CREATE OR REPLACE FUNCTION calculate_advanced_confidence(
    target_hash BIGINT,
    match_hash BIGINT,
    target_size BIGINT,
    match_size BIGINT,
    target_width INTEGER,
    target_height INTEGER,
    match_width INTEGER,
    match_height INTEGER,
    target_name TEXT,
    match_name TEXT
) RETURNS JSON AS $$
DECLARE
    hash_distance INTEGER;
    size_ratio DECIMAL;
    dimension_ratio DECIMAL;
    pixel_ratio DECIMAL;
    name_similarity DECIMAL;
    confidence_score INTEGER;
    recommendation TEXT;
    score_breakdown JSON;
BEGIN
    -- Calculate hash distance (Hamming distance)
    hash_distance := abs(target_hash - match_hash);
    
    -- Calculate size ratio (larger file is usually better)
    IF target_size > 0 AND match_size > 0 THEN
        size_ratio := LEAST(target_size::DECIMAL / match_size::DECIMAL, match_size::DECIMAL / target_size::DECIMAL);
    ELSE
        size_ratio := 0;
    END IF;
    
    -- Calculate dimension ratio
    IF target_width > 0 AND target_height > 0 AND match_width > 0 AND match_height > 0 THEN
        dimension_ratio := LEAST(
            (target_width::DECIMAL * target_height::DECIMAL) / (match_width::DECIMAL * match_height::DECIMAL),
            (match_width::DECIMAL * match_height::DECIMAL) / (target_width::DECIMAL * target_height::DECIMAL)
        );
    ELSE
        dimension_ratio := 0;
    END IF;
    
    -- Calculate pixel ratio (total pixels)
    IF target_width > 0 AND target_height > 0 AND match_width > 0 AND match_height > 0 THEN
        pixel_ratio := LEAST(
            (target_width * target_height)::DECIMAL / (match_width * match_height)::DECIMAL,
            (match_width * match_height)::DECIMAL / (target_width * target_height)::DECIMAL
        );
    ELSE
        pixel_ratio := 0;
    END IF;
    
    -- Calculate name similarity (simple string similarity)
    IF target_name IS NOT NULL AND match_name IS NOT NULL THEN
        name_similarity := CASE 
            WHEN target_name = match_name THEN 1.0
            WHEN target_name ILIKE '%' || match_name || '%' OR match_name ILIKE '%' || target_name || '%' THEN 0.8
            ELSE 0.0
        END;
    ELSE
        name_similarity := 0;
    END IF;
    
    -- Calculate confidence score using weighted factors
    confidence_score := 0;
    
    -- Hash similarity (40% weight)
    IF hash_distance = 0 THEN
        confidence_score := confidence_score + 40;
    ELSIF hash_distance <= 5 THEN
        confidence_score := confidence_score + 35;
    ELSIF hash_distance <= 10 THEN
        confidence_score := confidence_score + 25;
    ELSIF hash_distance <= 15 THEN
        confidence_score := confidence_score + 15;
    ELSE
        confidence_score := confidence_score + 5;
    END IF;
    
    -- Size similarity (20% weight)
    IF size_ratio >= 0.95 THEN
        confidence_score := confidence_score + 20;
    ELSIF size_ratio >= 0.8 THEN
        confidence_score := confidence_score + 15;
    ELSIF size_ratio >= 0.6 THEN
        confidence_score := confidence_score + 10;
    ELSIF size_ratio >= 0.4 THEN
        confidence_score := confidence_score + 5;
    END IF;
    
    -- Dimension similarity (20% weight)
    IF dimension_ratio >= 0.95 THEN
        confidence_score := confidence_score + 20;
    ELSIF dimension_ratio >= 0.8 THEN
        confidence_score := confidence_score + 15;
    ELSIF dimension_ratio >= 0.6 THEN
        confidence_score := confidence_score + 10;
    ELSIF dimension_ratio >= 0.4 THEN
        confidence_score := confidence_score + 5;
    END IF;
    
    -- Pixel similarity (15% weight)
    IF pixel_ratio >= 0.95 THEN
        confidence_score := confidence_score + 15;
    ELSIF pixel_ratio >= 0.8 THEN
        confidence_score := confidence_score + 12;
    ELSIF pixel_ratio >= 0.6 THEN
        confidence_score := confidence_score + 8;
    ELSIF pixel_ratio >= 0.4 THEN
        confidence_score := confidence_score + 4;
    END IF;
    
    -- Name similarity (5% weight)
    confidence_score := confidence_score + (name_similarity * 5)::INTEGER;
    
    -- Determine recommendation
    IF hash_distance = 0 AND size_ratio >= 0.95 AND dimension_ratio >= 0.95 THEN
        recommendation := 'identical';
    ELSIF target_size > match_size AND target_width * target_height > match_width * match_height THEN
        recommendation := 'keep_target';
    ELSIF match_size > target_size AND match_width * match_height > target_width * target_height THEN
        recommendation := 'keep_match';
    ELSIF target_size > match_size THEN
        recommendation := 'keep_target';
    ELSIF match_size > target_size THEN
        recommendation := 'keep_match';
    ELSE
        recommendation := 'manual_review';
    END IF;
    
    -- Create score breakdown
    score_breakdown := json_build_object(
        'hash_distance', hash_distance,
        'hash_score', CASE 
            WHEN hash_distance = 0 THEN 40
            WHEN hash_distance <= 5 THEN 35
            WHEN hash_distance <= 10 THEN 25
            WHEN hash_distance <= 15 THEN 15
            ELSE 5
        END,
        'size_ratio', size_ratio,
        'size_score', CASE 
            WHEN size_ratio >= 0.95 THEN 20
            WHEN size_ratio >= 0.8 THEN 15
            WHEN size_ratio >= 0.6 THEN 10
            WHEN size_ratio >= 0.4 THEN 5
            ELSE 0
        END,
        'dimension_ratio', dimension_ratio,
        'dimension_score', CASE 
            WHEN dimension_ratio >= 0.95 THEN 20
            WHEN dimension_ratio >= 0.8 THEN 15
            WHEN dimension_ratio >= 0.6 THEN 10
            WHEN dimension_ratio >= 0.4 THEN 5
            ELSE 0
        END,
        'pixel_ratio', pixel_ratio,
        'pixel_score', CASE 
            WHEN pixel_ratio >= 0.95 THEN 15
            WHEN pixel_ratio >= 0.8 THEN 12
            WHEN pixel_ratio >= 0.6 THEN 8
            WHEN pixel_ratio >= 0.4 THEN 4
            ELSE 0
        END,
        'name_similarity', name_similarity,
        'name_score', (name_similarity * 5)::INTEGER
    );
    
    RETURN json_build_object(
        'confidence', confidence_score,
        'recommendation', recommendation,
        'breakdown', score_breakdown
    );
END;
$$ LANGUAGE plpgsql;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Drop the function
DROP FUNCTION IF EXISTS calculate_advanced_confidence;

-- Remove indexes
DROP INDEX IF EXISTS idx_image_files_aspect_ratio;
DROP INDEX IF EXISTS idx_image_files_height;
DROP INDEX IF EXISTS idx_image_files_width;

-- Remove columns
ALTER TABLE image_files DROP COLUMN IF EXISTS aspect_ratio;
ALTER TABLE image_files DROP COLUMN IF EXISTS height;
ALTER TABLE image_files DROP COLUMN IF EXISTS width;

-- +goose StatementEnd 