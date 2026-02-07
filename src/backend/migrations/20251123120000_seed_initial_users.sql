-- +goose Up
-- +goose StatementBegin
-- Seed initial users from production database
-- This migration inserts existing users to ensure consistency across environments

INSERT INTO users (id, username, password, created_at, updated_at, region_id, name, role_ids, telegram_id)
VALUES
    (1, 'region0', 'f4f64eefefb35847c7e5060aa5969be641d9359c422dac059c0774edcb98b645', '2025-06-02 05:04:56.460828', '2025-06-02 05:04:56.460828', ARRAY[0], 'Неизвестный регион', ARRAY[1], NULL),
    (2, 'KazbekovaA', '$2a$12$pHzWBP6Z7DriEWVFOtS01OOH4gWAV2LbHB25npAVJ4eSJqkLWGPRq', '2025-06-02 05:04:56.460828', '2025-06-02 05:04:56.460828', ARRAY[0,1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20], 'Айсулу Болатовна', ARRAY[1], NULL),
    (3, 'MamyrkulovD', '$2a$12$1YyyTTXDfzhZ0AfGUmXq7enTTVDmohES0aZUsG5QjObagnRYGrp9i', '2025-06-02 05:04:56.460828', '2025-06-02 05:04:56.460828', ARRAY[0,1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20], 'Даурен', ARRAY[1,2], NULL),
    (4, 'OrynbekA', '$2a$12$tucs6/9kugL0WsMgUvwzo.UmLeLbbIUqECmcypquPUwogcYcfauKq', '2025-06-02 05:04:56.460828', '2025-09-12 07:47:21.460685', ARRAY[0,1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20], 'Алибек Сарсембекович', ARRAY[1], 571794915),
    (5, 'TyulkovA', 'eefa670d0abb1507df0062e4f7387b4b18d6419d319a01a95e0b4592c45ccf4c', '2025-06-02 05:04:56.460828', '2025-06-02 05:04:56.460828', ARRAY[0,1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20], 'Александр Тюльков', ARRAY[1], NULL),
    (6, 'ValovV', '1bc44dff9c9a4f1760d21f8f2be63976e47821b0ea755b1826c4f13d57547dcf', '2025-06-02 05:04:56.460828', '2025-06-02 05:04:56.460828', ARRAY[0,1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20], 'Вадим Валов', ARRAY[1], NULL),
    (7, 'VassilchenkoA', '$2a$12$YHP1kkXbIoSjktHr/zIaHurO7/YFXn5UtLdKqZzTg6EcteorQSMMa', '2025-06-02 05:04:56.460828', '2025-07-29 14:35:39.810066', ARRAY[0,1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20], 'Роман Васильченко', ARRAY[2], 478427115),
    (8, 'wsehl', '$2a$12$wfMzsMGievJ/c1mLSG5EPOQbJsGBaDpo3Rvd6bO0AHhcFKRktytZy', '2025-06-02 05:04:56.460828', '2025-07-06 22:09:00.520821', ARRAY[0,1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20], 'Саня Мэн', ARRAY[1], 342858247),
    (9, 'astana', '$2a$12$xcMiEG2lDiSfOVWryMbCa.d3wVqrPi4lgoV5pGqXHLkrEvqtsEdPq', '2025-06-02 05:04:56.460828', '2025-07-15 06:48:18.283184', ARRAY[1], 'г.Астана', ARRAY[1], 2055566354),
    (10, 'almaty', '77951296e5fefc3843ce18d122c26608834e84cb5be91aa728ad492f25a6b22d', '2025-06-02 05:04:56.460828', '2025-06-02 05:04:56.460828', ARRAY[2], 'г.Алматы', ARRAY[1], NULL),
    (11, 'shymkent', 'd7dc7760fbd0331094bb5032c7281ad0eb8373d5c8d632d59fa1ddef13e74bb1', '2025-06-02 05:04:56.460828', '2025-06-02 05:04:56.460828', ARRAY[3], 'г.Шымкент', ARRAY[1], NULL),
    (12, 'abay', '2d64c2f86a33d96425724de26534443c0f4f49d1b912315ad0c698956faed6f5', '2025-06-02 05:04:56.460828', '2025-06-02 05:04:56.460828', ARRAY[4], 'область Абай', ARRAY[1], NULL),
    (13, 'akmola', '814cfa8766d171e572e67937ab890216a01115a0a2045c6dd90889bc38285c64', '2025-06-02 05:04:56.460828', '2025-06-02 05:04:56.460828', ARRAY[5], 'Акмолинская область', ARRAY[1], NULL),
    (14, 'aktyubinsk', '8a0a549849b588a07586ae60d3142dccbc6df1b96fd0a1255205c54ce8821e10', '2025-06-02 05:04:56.460828', '2025-06-02 05:04:56.460828', ARRAY[6], 'Актюбинская область', ARRAY[1], NULL),
    (15, 'almatinskaya', 'd60ad1ace9a63167c8335cf8073690ef6a4ba59e5cadb5a37222db201260fef7', '2025-06-02 05:04:56.460828', '2025-06-02 05:04:56.460828', ARRAY[7], 'Алматинская область', ARRAY[1], NULL),
    (16, 'atyrau', 'efbde7b1545e8edb7adab3ccd08329a92944c00be9c4fe3a80ebdc3bda91b0b5', '2025-06-02 05:04:56.460828', '2025-06-02 05:04:56.460828', ARRAY[8], 'г.Атырау', ARRAY[1], NULL),
    (17, 'vko', '63ceaaaa457687b405682632250d593833b669c1c0043ea78aa8c78f6aedf879', '2025-06-02 05:04:56.460828', '2025-06-02 05:04:56.460828', ARRAY[9], 'ВКО', ARRAY[1], NULL),
    (18, 'zhambyl', '397a0cdcd9ccf7ef4176e1f6270594f4e8c31a5b367310dbc392390a322c71b3', '2025-06-02 05:04:56.460828', '2025-06-02 05:04:56.460828', ARRAY[10], 'Жамбылская область', ARRAY[1], NULL),
    (19, 'zhetysu', 'ece23d2a20879704c47386fd3c503f20b7b611010f74c7a37b2e85fd337380e0', '2025-06-02 05:04:56.460828', '2025-06-02 05:04:56.460828', ARRAY[11], 'Жетісу', ARRAY[1], NULL),
    (20, 'zko', '$2a$12$LgU0KcwrUJefsysU9uKtQOXk2Rfz6cSdVvCIjzDBMzEDiNAA2E28m', '2025-06-02 05:04:56.460828', '2025-06-02 05:04:56.460828', ARRAY[12], 'ЗКО', ARRAY[1], NULL),
    (21, 'karaganda', '045e24ef3986713fc3ec885851b52e9c9944fa923c99af49789d4d89c2ca9794', '2025-06-02 05:04:56.460828', '2025-06-02 05:04:56.460828', ARRAY[13], 'Карагандинская область', ARRAY[1], NULL),
    (22, 'kostanay', 'b72045329b97a58bc7de09496aa19d648686a2cbd1eb251aaee44cc761da234d', '2025-06-02 05:04:56.460828', '2025-06-02 05:04:56.460828', ARRAY[14], 'Костанайская область', ARRAY[1], NULL),
    (23, 'kyzylorda', '09d6271d85c1ab6a497f34c3ad7c305fc826c4ef9cc29b31a9859de09bb238a4', '2025-06-02 05:04:56.460828', '2025-06-02 05:04:56.460828', ARRAY[15], 'Кызылординская область', ARRAY[1], NULL),
    (24, 'mangystau', '$2a$12$9Zs0zDUg/OrXef9vosmwJOeh2yyLxrphwquWd/.eRxHUYSZV31BbK', '2025-06-02 05:04:56.460828', '2025-06-02 05:04:56.460828', ARRAY[16], 'Мангистауская область', ARRAY[1], NULL),
    (25, 'pavlodar', '$2a$12$qL0lp2jFckOMtF0yH62GdeMQYc6Tk2b6BvFicj41ApKq9dG1.lcGO', '2025-06-02 05:04:56.460828', '2025-06-02 05:04:56.460828', ARRAY[17], 'Павлодарская область', ARRAY[1], NULL),
    (26, 'sko', '16a66ab66e2571363f985b35438bad12a1ecf208cb8c08dd411aff17ae123f03', '2025-06-02 05:04:56.460828', '2025-06-02 05:04:56.460828', ARRAY[18], 'СКО', ARRAY[1], NULL),
    (27, 'turkestan', 'ae11dc16f09ec5985bef4c951fa9c15b4afed9b4ea203391a1f6e03395c83217', '2025-06-02 05:04:56.460828', '2025-06-02 05:04:56.460828', ARRAY[19], 'Туркестанская область', ARRAY[1], NULL),
    (28, 'ulytau', '5f90a2337825160e00edaa73e89f82fa82b432be0bdd5ad95eadfd937f6bbd54', '2025-06-02 05:04:56.460828', '2025-06-02 05:04:56.460828', ARRAY[20], 'Ұлытау', ARRAY[1], NULL),
    (29, 'Tazhgulov', '156afd7c97c0cb2f908d77bbde9b35fcbb30aa5aedf83483412975baeb8ad50f', '2025-06-06 22:25:42.162347', '2025-06-06 22:25:42.162347', ARRAY[13], 'Тажигулов', ARRAY[1], NULL),
    (30, 'Bukenesov', '$2a$12$Tjpwy5sOiOHLuzUH29hEbO65RYlh4lbQ.KuEP0J/Ooj3HA.J8IN9q', '2025-06-06 22:25:42.364126', '2025-06-06 22:25:42.364126', ARRAY[2], 'Букенесов', ARRAY[1], NULL),
    (31, 'Temirbekov', '3b19a982c6fd6dab03101795d7467dea71506e51c84d15639d557585c119a85a', '2025-06-06 22:25:42.526198', '2025-06-06 22:25:42.526198', ARRAY[10], 'Темирбеков', ARRAY[1], NULL),
    (32, 'Khamitov', '2290b6130894781f03fb8f1cd044e7fe13d78f823b6dcba0661bc33d40d47927', '2025-06-06 22:25:42.681126', '2025-06-06 22:25:42.681126', ARRAY[20], 'Хамитов', ARRAY[1], NULL),
    (33, 'AnanyanK', '8e794578f5fb23aa29e471547df37c9403958ae0ae08244474e4de0ab2377262', '2025-06-09 10:05:20.534813', '2025-06-09 10:05:20.534813', ARRAY[0,1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20], 'Карен Ананян', ARRAY[1], NULL),
    (60, 'BLyamov', '$2a$12$HOocSUR8TvC4MPTIgQYL8ubWVb22bnUiXxqPrN5Tzf37Tk18ud.tK', '2025-09-25 06:25:43.235523', '2025-09-25 06:25:43.235523', ARRAY[5], 'Лямов Б.', ARRAY[1], NULL),
    (62, 'Mahmudov', '$2a$12$B9v4wgVTLov0t/UpUkAlvOaiuaWB/fc9h61qUQgvqI5ZLVmjqLV92', '2025-09-25 18:55:36.566435', '2025-09-25 18:55:36.566435', ARRAY[4], 'Махмудов', ARRAY[1], NULL),
    (63, 'IseevA', '$2a$12$9Zs0zDUg/OrXef9vosmwJOeh2yyLxrphwquWd/.eRxHUYSZV31BbK', '2025-10-24 12:04:39.301119', '2025-10-24 12:04:39.301119', ARRAY[2], 'Алмаз Исеев', ARRAY[1], NULL)
ON CONFLICT (username) DO NOTHING;

-- Update the sequence to prevent ID conflicts with future inserts
SELECT setval('users_id_seq', (SELECT MAX(id) FROM users));

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Remove seeded users
DELETE FROM users WHERE username IN (
    'region0', 'KazbekovaA', 'MamyrkulovD', 'OrynbekA', 'TyulkovA',
    'ValovV', 'VassilchenkoA', 'wsehl', 'astana', 'almaty',
    'shymkent', 'abay', 'akmola', 'aktyubinsk', 'almatinskaya',
    'atyrau', 'vko', 'zhambyl', 'zhetysu', 'zko',
    'karaganda', 'kostanay', 'kyzylorda', 'mangystau', 'pavlodar',
    'sko', 'turkestan', 'ulytau', 'Tazhgulov', 'Bukenesov',
    'Temirbekov', 'Khamitov', 'AnanyanK', 'BLyamov', 'Mahmudov',
    'IseevA'
);
-- +goose StatementEnd
