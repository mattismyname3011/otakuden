-- +goose Up
-- Optional pictures for the two cards next to the home page headline.
-- Empty means the built-in design is shown.
ALTER TABLE site_settings
    ADD COLUMN hero_image_front TEXT NOT NULL DEFAULT '',
    ADD COLUMN hero_image_back  TEXT NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE site_settings
    DROP COLUMN hero_image_back,
    DROP COLUMN hero_image_front;
