-- +goose Up
-- La usa kit/sale para descartar eventos repetidos.
CREATE TABLE received_events (
    module text NOT NULL,
    event_id text NOT NULL,
    received_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (module, event_id)
);

-- +goose Down
DROP TABLE received_events;
