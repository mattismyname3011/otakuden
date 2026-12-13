-- +goose Up
CREATE TABLE categories (
    id         BIGSERIAL PRIMARY KEY,
    name       TEXT NOT NULL UNIQUE,
    slug       TEXT NOT NULL UNIQUE,
    sort_order INT  NOT NULL DEFAULT 0
);

INSERT INTO categories (name, slug, sort_order) VALUES
    ('Anime reviews', 'anime-reviews', 1),
    ('Manga picks',   'manga-picks',   2),
    ('Figure hauls',  'figure-hauls',  3),
    ('Watchlists',    'watchlists',    4),
    ('News',          'news',          5),
    ('Memes',         'memes',         6);

CREATE TABLE posts (
    id           BIGSERIAL PRIMARY KEY,
    title        TEXT        NOT NULL,
    slug         TEXT        NOT NULL UNIQUE,
    summary      TEXT        NOT NULL DEFAULT '',
    body         TEXT        NOT NULL DEFAULT '',
    cover_url    TEXT        NOT NULL DEFAULT '',
    category_id  BIGINT      REFERENCES categories (id) ON DELETE SET NULL,
    status       TEXT        NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'published')),
    featured     BOOLEAN     NOT NULL DEFAULT false,
    score        SMALLINT    CHECK (score BETWEEN 0 AND 10),
    published_at TIMESTAMPTZ,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX posts_public_idx ON posts (status, published_at DESC);

CREATE TABLE subscribers (
    id         BIGSERIAL PRIMARY KEY,
    email      TEXT        NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE admins (
    id            BIGSERIAL PRIMARY KEY,
    email         TEXT        NOT NULL UNIQUE,
    password_hash TEXT        NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Login sessions (used by the scs session library).
CREATE TABLE sessions (
    token  TEXT PRIMARY KEY,
    data   BYTEA NOT NULL,
    expiry TIMESTAMPTZ NOT NULL
);
CREATE INDEX sessions_expiry_idx ON sessions (expiry);

-- One row per page view, for the visitor statistics page.
-- visitor_hash is an anonymous daily ID: no IP addresses are stored.
CREATE TABLE page_views (
    id           BIGSERIAL PRIMARY KEY,
    path         TEXT        NOT NULL,
    post_id      BIGINT      REFERENCES posts (id) ON DELETE SET NULL,
    visitor_hash TEXT        NOT NULL,
    source       TEXT        NOT NULL,
    device       TEXT        NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX page_views_created_idx ON page_views (created_at);

-- +goose Down
DROP TABLE page_views;
DROP TABLE sessions;
DROP TABLE admins;
DROP TABLE subscribers;
DROP TABLE posts;
DROP TABLE categories;
