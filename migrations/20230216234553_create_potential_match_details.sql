-- +goose Up
-- +goose StatementBegin
DROP VIEW IF EXISTS potential_match_details;
CREATE VIEW potential_match_details as (
                                       select target.id as target_id,
                                              target.file_name as target_filename,
                                              target.file_path as target_filepath,
                                              target.file_size as target_filesize,
                                              target.extension as target_extension,
                                              target.scan_pass_id as target_scan_pass_id,
                                              target.exif_data as target_exif_data,
                                              target.image_hash as target_hash,
                                              target.hash_kind as target_hashkind,
                                              target.width as target_width,
                                              target.height as target_height,
                                              target.status as target_status,
                                              match.id as match_id,
                                              match.file_name as match_filename,
                                              match.file_path as match_filepath,
                                              match.file_size as match_filesize,
                                              match.extension as match_extension,
                                              match.scan_pass_id as match_scan_pass_id,
                                              match.exif_data as match_exif_data,
                                              match.image_hash as match_hash,
                                              match.hash_kind as match_hashkind,
                                              match.width as match_width,
                                              match.height as match_height,
                                              match.status as match_status,
                                              pm.confidence,
                                              pm.match_details,
                                              pm.selected_image_id,
                                              pm.moved_image_id,
                                              pm.decision_type,
                                              pm.decision_made_at
                                       from potential_matches pm
                                                join image_files target on target.ID=pm.target
                                                join image_files match on match.ID=pm.match
                                       where target.status = 'active' and match.status = 'active'
                                       ORDER BY confidence desc);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP VIEW IF EXISTS potential_match_details;
-- +goose StatementEnd
