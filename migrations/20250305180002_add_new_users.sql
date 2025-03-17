-- +goose Up
-- +goose StatementBegin
INSERT INTO public.users (username,"password",created_at,updated_at,region_id) VALUES
    ('MamyrkulovD','2e5faaf5756345b0e0af6dbd9230f241caeee0f58655c9b28ed1eb3099f998f9','2025-03-05 17:56:36.801','2025-03-05 17:56:36.801','{0,1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20}'),
    ('KazbekovaA','1c7a257849a4295017536d4445be15bcc58de1e6cd67daeb7532c91b8974f258','2025-03-05 17:56:47.671','2025-03-05 17:56:47.671','{0,1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20}'),
    ('OrynbekA','3db85e72ca4bc9143032a9672bf8e8b18d27993453cb6534c2df67c13892646c','2025-03-05 17:56:55.705','2025-03-05 17:56:55.705','{0,1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20}'),
    ('VassilchenkoA','50c0e287036a0a8b6e9ef8aec5e542d6ad3031b88dec2d45955cd56075d632d9','2025-03-05 17:57:05.908','2025-03-05 17:57:05.908','{0,1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20}'),
    ('ValovV','1bc44dff9c9a4f1760d21f8f2be63976e47821b0ea755b1826c4f13d57547dcf','2025-03-05 17:57:15.272','2025-03-05 17:57:15.272','{0,1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20}'),
    ('AnanyanK','1bc44dff9c9a4f1760d21f8f2be63976e47821b0ea755b1826c4f13d57547dcf','2025-03-05 17:57:23.916','2025-03-05 17:57:23.916','{0,1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20}'),
    ('TyulkovA','8e794578f5fb23aa29e471547df37c9403958ae0ae08244474e4de0ab2377262','2025-03-05 17:57:34.239','2025-03-05 17:57:34.239','{0,1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20}'),
    ('DevOpsNariman','7b16915c66b5d88d271724252855bc86a7c7dfdc9b6e955d1a6265acf13f4736','2025-03-05 17:57:44.263','2025-03-05 17:57:44.263','{0,1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20}');

DELETE FROM public.users WHERE username IN ('admin');
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM public.users WHERE username IN ('MamyrkulovD','KazbekovaA','OrynbekA','VassilchenkoA','ValovV','AnanyanK','TyulkovA','DevOpsNariman');
INSERT INTO public.users (username,"password",created_at,updated_at,region_id) VALUES
    ('admin','140c13971583ebe2a4bbec7929140747a01d28b492fdd40719123cea3ab8c86c','2024-12-17 17:06:09.561','2024-12-17 17:06:09.561','{0,1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20}');
-- +goose StatementEnd
