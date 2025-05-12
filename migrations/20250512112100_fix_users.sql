-- +goose Up
-- +goose StatementBegin

-- 1. Добавляем колонку `name`
ALTER TABLE users ADD COLUMN name TEXT DEFAULT '';

-- 2. Обновляем name и password по username
UPDATE users SET
    name = CASE username
        WHEN 'region0' THEN 'Неизвестный регион'
        WHEN 'astana' THEN 'г.Астана'
        WHEN 'almaty' THEN 'г.Алматы'
        WHEN 'shymkent' THEN 'г.Шымкент'
        WHEN 'abay' THEN 'Область Абай'
        WHEN 'akmola' THEN 'Акмолинская область'
        WHEN 'aktyubinsk' THEN 'Актюбинская область'
        WHEN 'almatinskaya' THEN 'Алматинская область'
        WHEN 'atyrau' THEN 'г.Атырау'
        WHEN 'vko' THEN 'Восточно-Казахстанская область'
        WHEN 'zhambyl' THEN 'Жамбылская область'
        WHEN 'zhetysu' THEN 'область Жетісу'
        WHEN 'zko' THEN 'Западно-Казахстанская область'
        WHEN 'karaganda' THEN 'Карагандинская область'
        WHEN 'kostanay' THEN 'Костанайская область'
        WHEN 'kyzylorda' THEN 'Кызылординская область'
        WHEN 'mangystau' THEN 'Мангистауская область'
        WHEN 'pavlodar' THEN 'Павлодарская область'
        WHEN 'sko' THEN 'Северо-Казахстанская область'
        WHEN 'turkestan' THEN 'Туркестанская область'
        WHEN 'ulytau' THEN 'область Ұлытау'
        WHEN 'MamyrkulovD' THEN 'Даурен Мамиркулов'
        WHEN 'KazbekovaA' THEN 'Айсулу Болатовна'
        WHEN 'OrynbekA' THEN 'Алибек Орынбек'
        WHEN 'VassilchenkoA' THEN 'Роман Васильченко'
        WHEN 'ValovV' THEN 'Вадим Валов'
        WHEN 'AnanyanK' THEN 'Карен Ананян'
        WHEN 'DevOpsNariman' THEN 'Нариман Сайлаубек'
        WHEN 'TyulkovA' THEN 'Александр Тюльков'
        WHEN 'wsehl' THEN 'DEV Wsehl'
        ELSE name
    END,
    password = CASE username
        WHEN 'region0' THEN 'f4f64eefefb35847c7e5060aa5969be641d9359c422dac059c0774edcb98b645'
        WHEN 'astana' THEN 'c312e99bce5d77123e99b49857481723e7c95ac84a02e7aae842d19bc191723c'
        WHEN 'almaty' THEN '77951296e5fefc3843ce18d122c26608834e84cb5be91aa728ad492f25a6b22d'
        WHEN 'shymkent' THEN 'd7dc7760fbd0331094bb5032c7281ad0eb8373d5c8d632d59fa1ddef13e74bb1'
        WHEN 'abay' THEN '2d64c2f86a33d96425724de26534443c0f4f49d1b912315ad0c698956faed6f5'
        WHEN 'akmola' THEN '814cfa8766d171e572e67937ab890216a01115a0a2045c6dd90889bc38285c64'
        WHEN 'aktyubinsk' THEN '8a0a549849b588a07586ae60d3142dccbc6df1b96fd0a1255205c54ce8821e10'
        WHEN 'almatinskaya' THEN 'd60ad1ace9a63167c8335cf8073690ef6a4ba59e5cadb5a37222db201260fef7'
        WHEN 'atyrau' THEN 'efbde7b1545e8edb7adab3ccd08329a92944c00be9c4fe3a80ebdc3bda91b0b5'
        WHEN 'vko' THEN '63ceaaaa457687b405682632250d593833b669c1c0043ea78aa8c78f6aedf879'
        WHEN 'zhambyl' THEN '397a0cdcd9ccf7ef4176e1f6270594f4e8c31a5b367310dbc392390a322c71b3'
        WHEN 'zhetysu' THEN 'ece23d2a20879704c47386fd3c503f20b7b611010f74c7a37b2e85fd337380e0'
        WHEN 'zko' THEN 'e4a3056528883361381b5b2a6c56a83276b8b63056c1ce492354bf57dda6014e'
        WHEN 'karaganda' THEN '045e24ef3986713fc3ec885851b52e9c9944fa923c99af49789d4d89c2ca9794'
        WHEN 'kostanay' THEN 'b72045329b97a58bc7de09496aa19d648686a2cbd1eb251aaee44cc761da234d'
        WHEN 'kyzylorda' THEN '09d6271d85c1ab6a497f34c3ad7c305fc826c4ef9cc29b31a9859de09bb238a4'
        WHEN 'mangystau' THEN 'a33f7ab394b5772f39a772445d87673fa7cc66d27a1de46f477fe7199f27aea3'
        WHEN 'pavlodar' THEN '097605f8babc40988c9bcaad28f46bfaa93ffdde8afc8a4a10e1f8241243c933'
        WHEN 'sko' THEN '16a66ab66e2571363f985b35438bad12a1ecf208cb8c08dd411aff17ae123f03'
        WHEN 'turkestan' THEN 'ae11dc16f09ec5985bef4c951fa9c15b4afed9b4ea203391a1f6e03395c83217'
        WHEN 'ulytau' THEN '5f90a2337825160e00edaa73e89f82fa82b432be0bdd5ad95eadfd937f6bbd54'
        WHEN 'MamyrkulovD' THEN '2e5faaf5756345b0e0af6dbd9230f241caeee0f58655c9b28ed1eb3099f998f9'
        WHEN 'KazbekovaA' THEN '1c7a257849a4295017536d4445be15bcc58de1e6cd67daeb7532c91b8974f258'
        WHEN 'OrynbekA' THEN '3db85e72ca4bc9143032a9672bf8e8b18d27993453cb6534c2df67c13892646c'
        WHEN 'VassilchenkoA' THEN '50c0e287036a0a8b6e9ef8aec5e542d6ad3031b88dec2d45955cd56075d632d9'
        WHEN 'ValovV' THEN '1bc44dff9c9a4f1760d21f8f2be63976e47821b0ea755b1826c4f13d57547dcf'
        WHEN 'AnanyanK' THEN '8e794578f5fb23aa29e471547df37c9403958ae0ae08244474e4de0ab2377262'
        WHEN 'DevOpsNariman' THEN '7b16915c66b5d88d271724252855bc86a7c7dfdc9b6e955d1a6265acf13f4736'
        WHEN 'TyulkovA' THEN 'eefa670d0abb1507df0062e4f7387b4b18d6419d319a01a95e0b4592c45ccf4c'
        WHEN 'wsehl' THEN 'd903105a311e904e91c787c41a255bd263cabdbebdde946bf3354f93f78bc42b'
        ELSE password
    END;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE users DROP COLUMN name;
-- +goose StatementEnd
