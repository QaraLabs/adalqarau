-- +goose Up
CREATE TABLE
    IF NOT EXISTS contract_plans (
        id BIGINT,
        contract_id BIGINT,
        rootrecord_id BIGINT,
        ref_trade_methods_id BIGINT,
        ref_units_code TEXT,
        code_gu TEXT,
        count FLOAT8,
        price NUMERIC,
        amount NUMERIC,
        ref_months_id BIGINT,
        ref_pln_point_status_id BIGINT,
        ref_subject_type_id BIGINT,
        ref_enstru_code TEXT,
        ref_enstru_id BIGINT,
        date_create TIMESTAMP,
        timestamp TIMESTAMP,
        ref_point_type_id BIGINT,
        desc_ru TEXT,
        extra_desc_ru TEXT,
        sum1 NUMERIC,
        supply_date_ru TEXT,
        prepayment NUMERIC,
        ref_justification_id BIGINT,
        ref_amendment_agreem_type_id BIGINT,
        createdin_act_id BIGINT,
        is_active INT,
        active_act_id BIGINT,
        is_deleted INT,
        pln_point_year INT,
        ref_amendm_agreem_justif_id BIGINT,
        PRIMARY KEY (id, contract_id)
    );

-- +goose Down
DROP TABLE IF EXISTS contract_plans;
