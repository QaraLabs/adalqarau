-- +goose Up
-- +goose StatementBegin
UPDATE regions
SET values = array_append(values, 'Астана')
WHERE region_id = 1;

UPDATE regions
SET values = array_append(values, 'Актау')
WHERE region_id = 16;

UPDATE regions
SET values = array_append(values, 'Жезказган')
WHERE region_id = 20;

UPDATE regions
SET values = array_append(values, 'Караганда')
WHERE region_id = 13;

UPDATE regions
SET values = array_append(values, 'Талдыкорган')
WHERE region_id = 11;

UPDATE regions
SET values = array_append(values, 'Самарское')
WHERE region_id = 9;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
UPDATE regions
SET values = array_remove(values, 'Астана')
WHERE region_id = 1;

UPDATE regions
SET values = array_remove(values, 'Актау')
WHERE region_id = 16;

UPDATE regions
SET values = array_remove(values, 'Жезказган')
WHERE region_id = 20;

UPDATE regions
SET values = array_remove(values, 'Караганда')
WHERE region_id = 13;

UPDATE regions
SET values = array_remove(values, 'Талдыкорган')
WHERE region_id = 11;

UPDATE regions
SET values = array_remove(values, 'Самарское')
WHERE region_id = 9;
-- +goose StatementEnd
