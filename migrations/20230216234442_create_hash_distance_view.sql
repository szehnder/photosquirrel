-- +goose Up
-- +goose StatementBegin
DROP VIEW if exists hash_distance;
CREATE VIEW hash_distance as (
                             select if1.scan_pass_id, if1.id as target, if2.id as comparison,
                                    if1.image_hash-if2.image_hash as distance,
                                    abs(if1.image_hash-if2.image_hash) as abs_distance,
                                    if1.file_size as target_size, if2.file_size as comparison_size,
                                    if1.file_name as target_name, if2.file_name as comparison_name,
                                    if1.width as target_width, if2.width as comparison_width,
                                    if1.height as target_height, if2.height as comparison_height
                             from image_files if1
                                      inner join image_files if2
                                                 on if1.id <> if2.id AND
                                                    if1.scan_pass_id=if2.scan_pass_id
                             WHERE if1.image_hash!=0 AND if2.image_hash!=0
                             order by abs_distance);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP VIEW if exists hash_distance;
-- +goose StatementEnd
