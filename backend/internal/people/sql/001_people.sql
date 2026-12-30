-- +goose Up
CREATE TABLE people (
    id        text PRIMARY KEY,
    email     text NOT NULL,
    password  text NOT NULL,
    name      text NOT NULL,
    photo     text NOT NULL DEFAULT '',
    town      text NOT NULL DEFAULT '',
    about     text NOT NULL DEFAULT '',
    languages text[] NOT NULL DEFAULT '{}',
    host      boolean NOT NULL DEFAULT false,
    since     timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX people_email ON people (lower(email));
