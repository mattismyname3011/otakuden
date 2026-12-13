-- +goose Up
-- Colour of the welcome text on the front home page card, like #ffffff.
-- Empty means automatic: dark on the yellow card, white on a picture.
ALTER TABLE site_settings ADD COLUMN hero_text_color TEXT NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE site_settings DROP COLUMN hero_text_color;
