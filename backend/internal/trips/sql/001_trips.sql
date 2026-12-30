-- +goose Up
CREATE EXTENSION IF NOT EXISTS btree_gist;

-- Copies of homes and people, sent by their own services.
CREATE TABLE homes (
    id   text PRIMARY KEY,
    body jsonb NOT NULL
);
CREATE TABLE people (
    id   text PRIMARY KEY,
    body jsonb NOT NULL
);

CREATE TABLE trips (
    id       text PRIMARY KEY,
    code     text NOT NULL,
    home_id  text NOT NULL,
    host_id  text NOT NULL,
    guest_id text NOT NULL DEFAULT '',
    guest    text NOT NULL DEFAULT '',
    home     text NOT NULL,
    place    text NOT NULL,
    photo    text NOT NULL DEFAULT '',
    from_day date NOT NULL,
    to_day   date NOT NULL,
    guests   int NOT NULL DEFAULT 1,
    state    text NOT NULL,
    price    jsonb NOT NULL DEFAULT '{}',
    policy   text NOT NULL DEFAULT 'MEDIUM',
    friends  text[] NOT NULL DEFAULT '{}',
    until    timestamptz,
    refund   int NOT NULL DEFAULT 0,
    why      text NOT NULL DEFAULT '',
    reminded boolean NOT NULL DEFAULT false,
    reviewed boolean NOT NULL DEFAULT false,
    made     timestamptz NOT NULL DEFAULT now(),
    CHECK (from_day < to_day),
    -- The promise of the whole project: one home, one night, one trip. The database itself says no to a second one,
    -- even when two people press the button in the same millisecond.
    CONSTRAINT one_trip_a_night EXCLUDE USING gist (home_id WITH =, daterange(from_day, to_day) WITH &&)
        WHERE (state IN ('ASKED', 'HELD', 'CONFIRMED', 'BLOCKED', 'DONE'))
);
CREATE INDEX trips_guest ON trips (guest_id, from_day);
CREATE INDEX trips_host ON trips (host_id, from_day);
CREATE INDEX trips_until ON trips (until) WHERE state IN ('ASKED', 'HELD');

CREATE TABLE steps (
    trip_id text NOT NULL REFERENCES trips ON DELETE CASCADE,
    at      timestamptz NOT NULL DEFAULT clock_timestamp(),
    text    text NOT NULL
);
CREATE INDEX steps_trip ON steps (trip_id, at);

CREATE TABLE waiting (
    id       text PRIMARY KEY,
    home_id  text NOT NULL,
    person   text NOT NULL,
    name     text NOT NULL,
    from_day date NOT NULL,
    to_day   date NOT NULL,
    guests   int NOT NULL,
    trip_id  text NOT NULL DEFAULT '',
    made     timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX waiting_home ON waiting (home_id, made) WHERE trip_id = '';

CREATE TABLE guides (
    home_id text PRIMARY KEY,
    body    jsonb NOT NULL
);
CREATE TABLE key_shares (
    token   text PRIMARY KEY,
    trip_id text NOT NULL REFERENCES trips ON DELETE CASCADE,
    name    text NOT NULL,
    made    timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE openings (
    trip_id text NOT NULL REFERENCES trips ON DELETE CASCADE,
    who     text NOT NULL,
    at      timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX openings_trip ON openings (trip_id, at DESC);
