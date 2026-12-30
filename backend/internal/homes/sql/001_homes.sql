-- +goose Up
CREATE TABLE homes (
    id       text PRIMARY KEY,
    host_id  text NOT NULL,
    title    text NOT NULL,
    kind     text NOT NULL,
    place    text NOT NULL,
    area     text NOT NULL DEFAULT '',
    lat      double precision NOT NULL,
    lng      double precision NOT NULL,
    guests   int NOT NULL CHECK (guests BETWEEN 1 AND 16),
    bedrooms int NOT NULL DEFAULT 1,
    beds     int NOT NULL DEFAULT 1,
    baths    int NOT NULL DEFAULT 1,
    about    text NOT NULL DEFAULT '',
    photos   jsonb NOT NULL DEFAULT '[]',
    perks    text[] NOT NULL DEFAULT '{}',
    facts    jsonb NOT NULL DEFAULT '{}',
    price    jsonb NOT NULL,
    policy   text NOT NULL DEFAULT 'MEDIUM',
    ask      boolean NOT NULL DEFAULT false,
    live     boolean NOT NULL DEFAULT false,
    rating   double precision NOT NULL DEFAULT 0,
    reviews  int NOT NULL DEFAULT 0,
    made     timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX homes_place ON homes (place) WHERE live;
CREATE INDEX homes_host ON homes (host_id);

-- Nights that are gone. A copy of what the trips service says, so the search does not have to ask it.
CREATE TABLE busy (
    trip_id  text PRIMARY KEY,
    home_id  text NOT NULL,
    from_day date NOT NULL,
    to_day   date NOT NULL
);
CREATE INDEX busy_home ON busy USING btree (home_id, to_day);

-- Copies of people, for names under reviews and in lists.
CREATE TABLE people (
    id    text PRIMARY KEY,
    body  jsonb NOT NULL
);

-- Who may write a review: guests whose stay is over.
CREATE TABLE stays (
    trip_id  text PRIMARY KEY,
    home_id  text NOT NULL,
    guest_id text NOT NULL,
    until    date NOT NULL
);

CREATE TABLE reviews (
    id        text PRIMARY KEY,
    home_id   text NOT NULL REFERENCES homes ON DELETE CASCADE,
    trip_id   text NOT NULL UNIQUE,
    person_id text NOT NULL,
    stars     int NOT NULL CHECK (stars BETWEEN 1 AND 5),
    text      text NOT NULL,
    facts_ok  boolean NOT NULL DEFAULT true,
    at        timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX reviews_home ON reviews (home_id, at DESC);

CREATE TABLE lists (
    id     text PRIMARY KEY,
    owner  text NOT NULL,
    name   text NOT NULL,
    token  text NOT NULL UNIQUE,
    made   timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE list_people (
    list_id   text NOT NULL REFERENCES lists ON DELETE CASCADE,
    person_id text NOT NULL,
    PRIMARY KEY (list_id, person_id)
);
CREATE TABLE list_homes (
    list_id text NOT NULL REFERENCES lists ON DELETE CASCADE,
    home_id text NOT NULL REFERENCES homes ON DELETE CASCADE,
    note    text NOT NULL DEFAULT '',
    made    timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (list_id, home_id)
);
CREATE TABLE votes (
    list_id   text NOT NULL,
    home_id   text NOT NULL,
    person_id text NOT NULL,
    yes       boolean NOT NULL,
    PRIMARY KEY (list_id, home_id, person_id),
    FOREIGN KEY (list_id, home_id) REFERENCES list_homes ON DELETE CASCADE
);

CREATE TABLE photos (
    id      text PRIMARY KEY,
    owner   text NOT NULL,
    type    text NOT NULL,
    bytes   bytea NOT NULL,
    made    timestamptz NOT NULL DEFAULT now()
);
