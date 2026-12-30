-- +goose Up
-- An event is written here in the same transaction as the change it tells about, and then sent to Kafka.
CREATE TABLE outbox (
    seq     bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    id      text NOT NULL,
    name    text NOT NULL,
    key     text NOT NULL,
    at      timestamptz NOT NULL DEFAULT now(),
    trace   text NOT NULL DEFAULT '',
    body    jsonb NOT NULL
);
-- Kafka may bring an event twice. What was handled is remembered here.
CREATE TABLE seen (
    id text PRIMARY KEY,
    at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX seen_at ON seen (at);
