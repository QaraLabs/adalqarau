-- +goose Up
-- +goose StatementBegin
CREATE TABLE monitoring_info (
    id SERIAL PRIMARY KEY,
    contract_count INTEGER NOT NULL,
    contract_diff_count INTEGER NOT NULL,
    customer_supplier_pairs_count INTEGER NOT NULL,
    problematic_contracts_count INTEGER NOT NULL,
    calculated_at TIMESTAMP WITH TIME ZONE NOT NULL
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE monitoring_info;
-- +goose StatementEnd
