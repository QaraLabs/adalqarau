-- +goose Up
-- +goose StatementBegin
CREATE TABLE regions (
    region_id INT PRIMARY KEY,
    values TEXT[] NOT NULL
);

INSERT INTO regions (region_id, values) VALUES
(0, ARRAY[]::TEXT[]),
(1, ARRAY['г.Астана', 'г.Нур-Султан']),
(2, ARRAY['г.Алматы']),
(3, ARRAY['г.Шымкент']),
(4, ARRAY['область Абай']),
(5, ARRAY['Акмолинская область']),
(6, ARRAY['Актюбинская область']),
(7, ARRAY['Алматинская область']),
(8, ARRAY['Атырау', 'Атырауская область']),
(9, ARRAY['Восточно-Казахстанская область']),
(10, ARRAY['Жамбылская область']),
(11, ARRAY['область Жетісу']),
(12, ARRAY['Западно-Казахстанская область']),
(13, ARRAY['Карагандинская область']),
(14, ARRAY['Костанайская область']),
(15, ARRAY['Кызылординская область']),
(16, ARRAY['Мангистауская область']),
(17, ARRAY['Павлодарская область']),
(18, ARRAY['Северо-Казахстанская область']),
(19, ARRAY['Туркестанская область']),
(20, ARRAY['область Ұлытау']);

ALTER TABLE contracts
ADD COLUMN region_id INT NOT NULL DEFAULT 0;

ALTER TABLE contract_diffs
ADD COLUMN region_id INT NOT NULL DEFAULT 0;

ALTER TABLE customer_supplier_pairs
ADD COLUMN region_id INT NOT NULL DEFAULT 0;

ALTER TABLE problematic_contracts
ADD COLUMN region_id INT NOT NULL DEFAULT 0;

ALTER TABLE users
ADD COLUMN region_id INT[] NOT NULL DEFAULT ARRAY[0]::INT[];
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE problematic_contracts
DROP COLUMN region_id;

ALTER TABLE customer_supplier_pairs
DROP COLUMN region_id;

ALTER TABLE contract_diffs
DROP COLUMN region_id;

ALTER TABLE contracts
DROP COLUMN region_id;

ALTER TABLE users
DROP COLUMN region_id;

DROP TABLE regions;
-- +goose StatementEnd
