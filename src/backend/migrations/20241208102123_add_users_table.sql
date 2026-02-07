-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    username TEXT NOT NULL UNIQUE,
    password TEXT NOT NULL,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    region_id INT[] NOT NULL DEFAULT ARRAY[0]::INT[],
    name TEXT DEFAULT ''
);

INSERT INTO public.users (username, password, created_at, updated_at, region_id, name) VALUES
('region0',          'f4f64eefefb35847c7e5060aa5969be641d9359c422dac059c0774edcb98b645', NOW(), NOW(), ARRAY[0], 'Неизвестный регион'),
('KazbekovaA',       '1c7a257849a4295017536d4445be15bcc58de1e6cd67daeb7532c91b8974f258', NOW(), NOW(), '{0,1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20}', 'Айсулу Болатовна'),
('MamyrkulovD',      '2e5faaf5756345b0e0af6dbd9230f241caeee0f58655c9b28ed1eb3099f998f9', NOW(), NOW(), '{0,1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20}', 'Даурен'),
('OrynbekA',         '3db85e72ca4bc9143032a9672bf8e8b18d27993453cb6534c2df67c13892646c', NOW(), NOW(), '{0,1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20}', 'Алибек Сарсембекович'),
('TyulkovA',         'eefa670d0abb1507df0062e4f7387b4b18d6419d319a01a95e0b4592c45ccf4c', NOW(), NOW(), '{0,1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20}', ''),
('ValovV',           '1bc44dff9c9a4f1760d21f8f2be63976e47821b0ea755b1826c4f13d57547dcf', NOW(), NOW(), '{0,1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20}', 'Вадим Валов'),
('VassilchenkoA',    '50c0e287036a0a8b6e9ef8aec5e542d6ad3031b88dec2d45955cd56075d632d9', NOW(), NOW(), '{0,1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20}', 'Роман Васильченко'),
('wsehl',            'd903105a311e904e91c787c41a255bd263cabdbebdde946bf3354f93f78bc42b', NOW(), NOW(), '{0,1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20}', ''),
('astana',           'c312e99bce5d77123e99b49857481723e7c95ac84a02e7aae842d19bc191723c', NOW(), NOW(), ARRAY[1], 'г.Астана'),
('almaty',           '77951296e5fefc3843ce18d122c26608834e84cb5be91aa728ad492f25a6b22d', NOW(), NOW(), ARRAY[2], 'г.Алматы'),
('shymkent',         'd7dc7760fbd0331094bb5032c7281ad0eb8373d5c8d632d59fa1ddef13e74bb1', NOW(), NOW(), ARRAY[3], 'г.Шымкент'),
('abay',             '2d64c2f86a33d96425724de26534443c0f4f49d1b912315ad0c698956faed6f5', NOW(), NOW(), ARRAY[4], 'область Абай'),
('akmola',           '814cfa8766d171e572e67937ab890216a01115a0a2045c6dd90889bc38285c64', NOW(), NOW(), ARRAY[5], 'Акмолинская область'),
('aktyubinsk',       '8a0a549849b588a07586ae60d3142dccbc6df1b96fd0a1255205c54ce8821e10', NOW(), NOW(), ARRAY[6], 'Актюбинская область'),
('almatinskaya',     'd60ad1ace9a63167c8335cf8073690ef6a4ba59e5cadb5a37222db201260fef7', NOW(), NOW(), ARRAY[7], 'Алматинская область'),
('atyrau',           'efbde7b1545e8edb7adab3ccd08329a92944c00be9c4fe3a80ebdc3bda91b0b5', NOW(), NOW(), ARRAY[8], 'г.Атырау'),
('vko',              '63ceaaaa457687b405682632250d593833b669c1c0043ea78aa8c78f6aedf879', NOW(), NOW(), ARRAY[9], 'ВКО'),
('zhambyl',          '397a0cdcd9ccf7ef4176e1f6270594f4e8c31a5b367310dbc392390a322c71b3', NOW(), NOW(), ARRAY[10], 'Жамбылская область'),
('zhetysu',          'ece23d2a20879704c47386fd3c503f20b7b611010f74c7a37b2e85fd337380e0', NOW(), NOW(), ARRAY[11], 'Жетісу'),
('zko',              'e4a3056528883361381b5b2a6c56a83276b8b63056c1ce492354bf57dda6014e', NOW(), NOW(), ARRAY[12], 'ЗКО'),
('karaganda',        '045e24ef3986713fc3ec885851b52e9c9944fa923c99af49789d4d89c2ca9794', NOW(), NOW(), ARRAY[13], 'Карагандинская область'),
('kostanay',         'b72045329b97a58bc7de09496aa19d648686a2cbd1eb251aaee44cc761da234d', NOW(), NOW(), ARRAY[14], 'Костанайская область'),
('kyzylorda',        '09d6271d85c1ab6a497f34c3ad7c305fc826c4ef9cc29b31a9859de09bb238a4', NOW(), NOW(), ARRAY[15], 'Кызылординская область'),
('mangystau',        'a33f7ab394b5772f39a772445d87673fa7cc66d27a1de46f477fe7199f27aea3', NOW(), NOW(), ARRAY[16], 'Мангистауская область'),
('pavlodar',         '097605f8babc40988c9bcaad28f46bfaa93ffdde8afc8a4a10e1f8241243c933', NOW(), NOW(), ARRAY[17], 'Павлодарская область'),
('sko',              '16a66ab66e2571363f985b35438bad12a1ecf208cb8c08dd411aff17ae123f03', NOW(), NOW(), ARRAY[18], 'СКО'),
('turkestan',        'ae11dc16f09ec5985bef4c951fa9c15b4afed9b4ea203391a1f6e03395c83217', NOW(), NOW(), ARRAY[19], 'Туркестанская область'),
('ulytau',           '5f90a2337825160e00edaa73e89f82fa82b432be0bdd5ad95eadfd937f6bbd54', NOW(), NOW(), ARRAY[20], 'Ұлытау');


-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
--
-- DROP TABLE IF EXISTS users;
--
-- +goose StatementEnd
