-- +goose Up
-- Social media links, shown on the home page and in the footer.
CREATE TABLE social_links (
    id         BIGSERIAL PRIMARY KEY,
    name       TEXT NOT NULL,
    url        TEXT NOT NULL,
    sort_order INT  NOT NULL DEFAULT 0
);

INSERT INTO social_links (name, url, sort_order) VALUES
    ('Instagram', 'https://instagram.com/', 1),
    ('TikTok',    'https://tiktok.com/',    2),
    ('YouTube',   'https://youtube.com/',   3),
    ('Discord',   'https://discord.com/',   4);

-- Site texts you can change on the admin Settings page. Always exactly one row.
CREATE TABLE site_settings (
    id            INT  PRIMARY KEY DEFAULT 1 CHECK (id = 1),
    hero_title    TEXT NOT NULL,
    hero_text     TEXT NOT NULL,
    footer_text   TEXT NOT NULL,
    contact_email TEXT NOT NULL
);

INSERT INTO site_settings (hero_title, hero_text, footer_text, contact_email) VALUES (
    'Your cozy corner of the otaku world.',
    'Reviews, recommendations, hauls and hot takes for people who never really stop thinking about their favourite series. Pull up a beanbag and stay a while.',
    '© My Otaku Den. Made by fans, for fans.',
    'hello@example.com'
);

-- +goose Down
DROP TABLE site_settings;
DROP TABLE social_links;
