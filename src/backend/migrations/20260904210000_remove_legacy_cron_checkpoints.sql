-- +goose Up
DELETE FROM cron_info
WHERE entity_type = ANY (ARRAY[
    'contract_2016',
    'contract_2017',
    'contract_2018',
    'contract_2019',
    'contract_2020',
    'contract_2021',
    'contract_2022',
    'contract_2023',
    'contract_2024',
    'contract_2025',
    'contract_2026',
    'enstru_price_data'
]::text[]);

-- +goose Down
-- Intentionally irreversible: obsolete checkpoints must not be restored.
SELECT 1;
