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

INSERT INTO public.users (username,"password",created_at,updated_at,region_id, name) VALUES
	 ('region0','f4f64eefefb35847c7e5060aa5969be641d9359c422dac059c0774edcb98b645','2025-01-14 17:41:28.739547','2025-01-14 17:41:28.739547','{0}', 'Неизвестный регион'),
	 ('astana','c312e99bce5d77123e99b49857481723e7c95ac84a02e7aae842d19bc191723c','2025-01-14 17:41:43.154236','2025-01-14 17:41:43.154236','{1}', 'г.Астана'),
	 ('ulytau','5f90a2337825160e00edaa73e89f82fa82b432be0bdd5ad95eadfd937f6bbd54','2025-01-14 17:46:04.741483','2025-01-14 17:46:04.741483','{20}', 'область Ұлытау'),
     ('MamyrkulovD','2e5faaf5756345b0e0af6dbd9230f241caeee0f58655c9b28ed1eb3099f998f9','2025-03-05 17:56:36.801','2025-03-05 17:56:36.801','{0,1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20}', 'MamyrkulovD'),
     ('DevOpsNariman','7b16915c66b5d88d271724252855bc86a7c7dfdc9b6e955d1a6265acf13f4736','2025-03-05 17:57:44.263','2025-03-05 17:57:44.263','{0,1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20}', 'DevOpsNariman');

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
--
-- DROP TABLE IF EXISTS users;
--
-- +goose StatementEnd
