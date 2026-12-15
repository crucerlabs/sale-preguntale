-- +goose Up
CREATE TABLE tip_settings (
    install_id uuid PRIMARY KEY,
    percents integer[] NOT NULL CHECK (cardinality(percents) BETWEEN 1 AND 4)
);

CREATE TABLE tips (
    id uuid PRIMARY KEY,
    install_id uuid NOT NULL,
    bill_cents bigint NOT NULL CHECK (bill_cents > 0),
    tip_cents bigint NOT NULL CHECK (tip_cents >= 0),
    created_at timestamptz NOT NULL DEFAULT now(),
    payment_id uuid UNIQUE,
    paid_at timestamptz,
    CHECK ((payment_id IS NULL) = (paid_at IS NULL))
);
CREATE INDEX tips_paid ON tips (install_id, paid_at) WHERE paid_at IS NOT NULL;

-- +goose Down
DROP TABLE tips;
DROP TABLE tip_settings;
