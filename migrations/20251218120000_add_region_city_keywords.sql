-- +goose Up
-- +goose StatementBegin

-- Add city keywords to regions for better contract-to-region matching
-- Verified via Wikipedia and official sources on 2024-12-18

-- Region 4 - Абайская область (Abai Oblast)
-- Adding: Семей (capital), Маканчи
UPDATE regions SET values = array_cat(values, ARRAY['Семей', 'Маканчи'])
WHERE region_id = 4;

-- Region 7 - Алматинская область (Almaty Region)
-- Adding: Конаев (formerly Капшагай, administrative center), Талгар, Есик, Отеген-Батыр, Кеген
-- Note: Konayev is in Almaty Region, NOT Zhetysu (confirmed via Wikipedia)
UPDATE regions SET values = array_cat(values, ARRAY['Конаев', 'Капшагай', 'Талгар', 'Есик', 'Отеген-Батыр', 'Кеген'])
WHERE region_id = 7;

-- Region 9 - Восточно-Казахстанская область (East Kazakhstan)
-- Adding: Усть-Каменогорск (capital), Риддер
UPDATE regions SET values = array_cat(values, ARRAY['Усть-Каменогорск', 'Риддер'])
WHERE region_id = 9;

-- Region 10 - Жамбылская область (Zhambyl Oblast)
-- Adding: Тараз (capital), Жанатас
UPDATE regions SET values = array_cat(values, ARRAY['Тараз', 'Жанатас'])
WHERE region_id = 10;

-- Region 11 - Жетісу (Zhetysu Oblast)
-- Adding: Жаркент
-- Note: Талдыкорган already exists
UPDATE regions SET values = array_cat(values, ARRAY['Жаркент'])
WHERE region_id = 11;

-- Region 12 - Западно-Казахстанская область (West Kazakhstan)
-- Adding: Уральск (capital)
UPDATE regions SET values = array_cat(values, ARRAY['Уральск'])
WHERE region_id = 12;

-- Region 13 - Карагандинская область (Karaganda Oblast)
-- Adding: Темиртау, Ботакара, Балхаш
-- Note: Караганда already exists
UPDATE regions SET values = array_cat(values, ARRAY['Темиртау', 'Ботакара', 'Балхаш'])
WHERE region_id = 13;

-- Region 14 - Костанайская область (Kostanay Oblast)
-- Adding: Костанай (capital), Тобыл
UPDATE regions SET values = array_cat(values, ARRAY['Костанай', 'Тобыл'])
WHERE region_id = 14;

-- Region 16 - Мангистауская область (Mangystau Oblast)
-- Adding: Шетпе
-- Note: Актау already exists
UPDATE regions SET values = array_cat(values, ARRAY['Шетпе'])
WHERE region_id = 16;

-- Region 17 - Павлодарская область (Pavlodar Oblast)
-- Adding: Аксу, Экибастуз
-- Note: Павлодар already exists
UPDATE regions SET values = array_cat(values, ARRAY['Аксу', 'Экибастуз'])
WHERE region_id = 17;

-- Region 18 - Северо-Казахстанская область (North Kazakhstan)
-- Adding: Петропавловск (capital), Тайынша
UPDATE regions SET values = array_cat(values, ARRAY['Петропавловск', 'Тайынша'])
WHERE region_id = 18;

-- Region 19 - Туркестанская область (Turkestan Oblast)
-- Adding: Жетысай, Шардара, Ленгер, Мырзакент, Кентау
UPDATE regions SET values = array_cat(values, ARRAY['Жетысай', 'Шардара', 'Ленгер', 'Мырзакент', 'Кентау'])
WHERE region_id = 19;

-- Region 20 - Ұлытау (Ulytau Oblast)
-- Adding: Сатпаев
-- Note: Жезказган already exists
UPDATE regions SET values = array_cat(values, ARRAY['Сатпаев'])
WHERE region_id = 20;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Remove added city keywords (restore to previous state)

UPDATE regions SET values = array_remove(values, 'Семей') WHERE region_id = 4;
UPDATE regions SET values = array_remove(values, 'Маканчи') WHERE region_id = 4;

UPDATE regions SET values = array_remove(values, 'Конаев') WHERE region_id = 7;
UPDATE regions SET values = array_remove(values, 'Капшагай') WHERE region_id = 7;
UPDATE regions SET values = array_remove(values, 'Талгар') WHERE region_id = 7;
UPDATE regions SET values = array_remove(values, 'Есик') WHERE region_id = 7;
UPDATE regions SET values = array_remove(values, 'Отеген-Батыр') WHERE region_id = 7;
UPDATE regions SET values = array_remove(values, 'Кеген') WHERE region_id = 7;

UPDATE regions SET values = array_remove(values, 'Усть-Каменогорск') WHERE region_id = 9;
UPDATE regions SET values = array_remove(values, 'Риддер') WHERE region_id = 9;

UPDATE regions SET values = array_remove(values, 'Тараз') WHERE region_id = 10;
UPDATE regions SET values = array_remove(values, 'Жанатас') WHERE region_id = 10;

UPDATE regions SET values = array_remove(values, 'Жаркент') WHERE region_id = 11;

UPDATE regions SET values = array_remove(values, 'Уральск') WHERE region_id = 12;

UPDATE regions SET values = array_remove(values, 'Темиртау') WHERE region_id = 13;
UPDATE regions SET values = array_remove(values, 'Ботакара') WHERE region_id = 13;
UPDATE regions SET values = array_remove(values, 'Балхаш') WHERE region_id = 13;

UPDATE regions SET values = array_remove(values, 'Костанай') WHERE region_id = 14;
UPDATE regions SET values = array_remove(values, 'Тобыл') WHERE region_id = 14;

UPDATE regions SET values = array_remove(values, 'Шетпе') WHERE region_id = 16;

UPDATE regions SET values = array_remove(values, 'Аксу') WHERE region_id = 17;
UPDATE regions SET values = array_remove(values, 'Экибастуз') WHERE region_id = 17;

UPDATE regions SET values = array_remove(values, 'Петропавловск') WHERE region_id = 18;
UPDATE regions SET values = array_remove(values, 'Тайынша') WHERE region_id = 18;

UPDATE regions SET values = array_remove(values, 'Жетысай') WHERE region_id = 19;
UPDATE regions SET values = array_remove(values, 'Шардара') WHERE region_id = 19;
UPDATE regions SET values = array_remove(values, 'Ленгер') WHERE region_id = 19;
UPDATE regions SET values = array_remove(values, 'Мырзакент') WHERE region_id = 19;
UPDATE regions SET values = array_remove(values, 'Кентау') WHERE region_id = 19;

UPDATE regions SET values = array_remove(values, 'Сатпаев') WHERE region_id = 20;

-- +goose StatementEnd
