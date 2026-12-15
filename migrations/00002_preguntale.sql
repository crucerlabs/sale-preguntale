-- +goose Up
-- Every payment of the merchant (all_payments). The concept is free text typed at the
-- register and no question needs it, so it is never stored.
CREATE TABLE payments (
    payment_id uuid NOT NULL,
    install_id uuid NOT NULL,
    amount_cents bigint NOT NULL,
    point_id uuid,
    point_name text NOT NULL DEFAULT '',
    payer_ref text NOT NULL DEFAULT '',
    paid_at timestamptz NOT NULL,
    -- Per install, so one installation can never block another's copy of a payment.
    PRIMARY KEY (install_id, payment_id)
);
CREATE INDEX payments_by_install ON payments (install_id, paid_at);
CREATE INDEX payments_by_payer ON payments (install_id, payer_ref) WHERE payer_ref <> '';

-- A forgotten payer_ref is kept for 24 hours so a late payment.paid does not bring it back.
CREATE TABLE forgotten_payers (
    install_id uuid NOT NULL,
    payer_ref text NOT NULL,
    forgotten_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (install_id, payer_ref)
);

CREATE TABLE questions (
    id uuid PRIMARY KEY,
    install_id uuid NOT NULL,
    asked_at timestamptz NOT NULL DEFAULT now(),
    question text NOT NULL,
    -- pending while the model works; answered or failed after.
    status text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'answered', 'failed')),
    answer text NOT NULL DEFAULT '',
    unverified text[] NOT NULL DEFAULT '{}',
    steps jsonb NOT NULL DEFAULT '[]',
    input_tokens bigint NOT NULL DEFAULT 0,
    output_tokens bigint NOT NULL DEFAULT 0
);
CREATE INDEX questions_by_install ON questions (install_id, asked_at);

-- +goose Down
DROP TABLE questions;
DROP TABLE forgotten_payers;
DROP TABLE payments;
