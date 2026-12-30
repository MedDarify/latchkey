-- +goose Up
-- Copies of homes and people, sent by their own services.
CREATE TABLE homes (
    id   text PRIMARY KEY,
    body jsonb NOT NULL
);
CREATE TABLE people (
    id   text PRIMARY KEY,
    body jsonb NOT NULL
);

CREATE TABLE threads (
    id       text PRIMARY KEY,
    home_id  text NOT NULL,
    guest_id text NOT NULL,
    host_id  text NOT NULL,
    made     timestamptz NOT NULL DEFAULT now(),
    UNIQUE (home_id, guest_id)
);
CREATE INDEX threads_guest ON threads (guest_id);
CREATE INDEX threads_host ON threads (host_id);

CREATE TABLE messages (
    id        text PRIMARY KEY,
    thread_id text NOT NULL REFERENCES threads ON DELETE CASCADE,
    sender    text NOT NULL,
    receiver  text NOT NULL,
    text      text NOT NULL,
    auto      boolean NOT NULL DEFAULT false,
    read      boolean NOT NULL DEFAULT false,
    at        timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE INDEX messages_thread ON messages (thread_id, at);
CREATE INDEX messages_unread ON messages (receiver) WHERE NOT read;

CREATE TABLE notices (
    id     text PRIMARY KEY,
    person text NOT NULL,
    kind   text NOT NULL,
    title  text NOT NULL,
    text   text NOT NULL,
    link   text NOT NULL,
    about  text NOT NULL DEFAULT '',
    read   boolean NOT NULL DEFAULT false,
    at     timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE INDEX notices_person ON notices (person, at DESC);
