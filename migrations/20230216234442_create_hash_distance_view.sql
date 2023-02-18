-- +goose Up
-- +goose StatementBegin
DROP VIEW if exists hash_distance;
CREATE VIEW hash_distance as (
                             select if1.scan_pass_id, if1.id as target, if2.id as comparison,
                                    if1.hash # if2.hash as distance,
                                    abs(if1.hash # if2.hash) as abs_distance
                             from image_files if1
                                      inner join image_files if2
                                                 on if1.id <> if2.id AND
                                                    if1.scan_pass_id=if2.scan_pass_id
                             order by abs_distance);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP VIEW if exists hash_distance;
-- +goose StatementEnd
