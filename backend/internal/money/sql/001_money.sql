-- +goose Up
CREATE TABLE bills (
    trip_id  text PRIMARY KEY,
    guest_id text NOT NULL,
    host_id  text NOT NULL,
    guest    text NOT NULL,
    home     text NOT NULL,
    place    text NOT NULL,
    photo    text NOT NULL DEFAULT '',
    from_day date NOT NULL,
    to_day   date NOT NULL,
    total    int NOT NULL CHECK (total > 0),
    host_get int NOT NULL,
    state    text NOT NULL DEFAULT 'OPEN',
    until    timestamptz,
    latest   text NOT NULL DEFAULT '',
    made     timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX bills_guest ON bills (guest_id);

CREATE TABLE shares (
    token   text PRIMARY KEY,
    trip_id text NOT NULL REFERENCES bills ON DELETE CASCADE,
    pos     int NOT NULL,
    name    text NOT NULL,
    amount  int NOT NULL CHECK (amount > 0),
    state   text NOT NULL DEFAULT 'OPEN',
    card    text NOT NULL DEFAULT '', -- only the last four digits, never the number
    back    int NOT NULL DEFAULT 0 CHECK (back <= amount),
    paid_at timestamptz,
    UNIQUE (trip_id, pos)
);

CREATE TABLE payouts (
    trip_id text PRIMARY KEY,
    host_id text NOT NULL,
    guest   text NOT NULL,
    home    text NOT NULL,
    amount  int NOT NULL,
    due     date NOT NULL,
    state   text NOT NULL DEFAULT 'PLANNED'
);
CREATE INDEX payouts_host ON payouts (host_id, due);
CREATE INDEX payouts_due ON payouts (due) WHERE state = 'PLANNED';
