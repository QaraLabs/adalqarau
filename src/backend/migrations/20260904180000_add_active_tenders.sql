-- +goose Up
CREATE TABLE active_tenders (
    id bigint PRIMARY KEY,
    number text NOT NULL,
    name_ru text NOT NULL DEFAULT '',
    name_kk text NOT NULL DEFAULT '',
    customer_bin text NOT NULL DEFAULT '',
    customer_name_ru text NOT NULL DEFAULT '',
    customer_name_kk text NOT NULL DEFAULT '',
    customer_region_id integer NOT NULL DEFAULT 0 CHECK (customer_region_id BETWEEN 0 AND 20),
    published_at timestamp with time zone NOT NULL,
    application_deadline timestamp with time zone NOT NULL,
    status_id integer NOT NULL,
    status_ru text NOT NULL DEFAULT '',
    status_kk text NOT NULL DEFAULT '',
    total_sum numeric NOT NULL DEFAULT 0,
    synced_at timestamp with time zone NOT NULL DEFAULT now()
);

CREATE INDEX active_tenders_open_idx
    ON active_tenders (customer_region_id, application_deadline, id);

CREATE TABLE active_tender_items (
    id bigint PRIMARY KEY,
    tender_id bigint NOT NULL REFERENCES active_tenders(id) ON DELETE CASCADE,
    name_ru text NOT NULL DEFAULT '',
    name_kk text NOT NULL DEFAULT '',
    enstru_code text NOT NULL DEFAULT '',
    unit_code text NOT NULL DEFAULT '',
    quantity double precision NOT NULL DEFAULT 0,
    amount numeric NOT NULL DEFAULT 0
);

CREATE INDEX active_tender_items_tender_idx ON active_tender_items (tender_id, id);

INSERT INTO user_roles (id, name) VALUES (4, 'participant') ON CONFLICT (id) DO UPDATE SET name = EXCLUDED.name;

INSERT INTO service_config (key, value, value_type, description)
VALUES
    ('active_tenders_sync_lookback_days', '365', 'int', 'Publication lookback for active tender reconciliation'),
    ('active_tenders_sync_max_pages', '50', 'int', 'Maximum 200-row OWS pages per active tender sync'),
    ('active_tenders_history_days', '1095', 'int', 'Historical contract-plan window for active tender average prices')
ON CONFLICT (key) DO NOTHING;
