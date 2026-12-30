-- +goose Up
CREATE TABLE homes (
    id   text PRIMARY KEY,
    body jsonb NOT NULL
);
CREATE TABLE busy (
    trip_id  text PRIMARY KEY,
    home_id  text NOT NULL,
    from_day date NOT NULL,
    to_day   date NOT NULL
);
CREATE INDEX busy_home ON busy (home_id, to_day);

-- One person who looks ten times for the same night counts once.
CREATE TABLE looks (
    place  text NOT NULL,
    night  date NOT NULL,
    person text NOT NULL,
    PRIMARY KEY (place, night, person)
);
CREATE TABLE counts (
    place  text NOT NULL,
    night  date NOT NULL,
    people int NOT NULL DEFAULT 0,
    PRIMARY KEY (place, night)
);
CREATE TABLE views (
    home_id text NOT NULL,
    day     date NOT NULL,
    n       int NOT NULL DEFAULT 0,
    PRIMARY KEY (home_id, day)
);

CREATE TABLE advice (
    id       text PRIMARY KEY,
    home_id  text NOT NULL,
    host_id  text NOT NULL,
    home     text NOT NULL,
    photo    text NOT NULL,
    from_day date NOT NULL,
    to_day   date NOT NULL,
    price    int NOT NULL,
    better   int NOT NULL,
    why      text NOT NULL,
    state    text NOT NULL DEFAULT 'OPEN',
    made     timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX advice_host ON advice (host_id) WHERE state = 'OPEN';
CREATE INDEX advice_home ON advice (home_id);
