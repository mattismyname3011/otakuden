-- Categories ----------------------------------------------------------------

-- name: ListCategoriesWithCounts :many
SELECT c.id, c.name, c.slug, c.sort_order, count(p.id) AS post_count
FROM categories c
LEFT JOIN posts p ON p.category_id = c.id
GROUP BY c.id
ORDER BY c.sort_order, c.name;

-- name: GetCategory :one
SELECT * FROM categories WHERE id = $1;

-- name: CategoryIDBySlug :one
SELECT id FROM categories WHERE slug = $1;

-- name: CategoryIDByName :one
SELECT id FROM categories WHERE lower(name) = lower(sqlc.arg(name));

-- name: CreateCategory :exec
INSERT INTO categories (name, slug, sort_order)
VALUES ($1, $2, (SELECT COALESCE(max(sort_order), 0) + 1 FROM categories));

-- name: UpdateCategory :exec
UPDATE categories SET name = $2, slug = $3 WHERE id = $1;

-- name: SetCategoryOrder :exec
UPDATE categories SET sort_order = $2 WHERE id = $1;

-- name: DeleteCategory :exec
DELETE FROM categories WHERE id = $1;

-- Social links --------------------------------------------------------------

-- name: ListSocialLinks :many
SELECT * FROM social_links ORDER BY sort_order, id;

-- name: GetSocialLink :one
SELECT * FROM social_links WHERE id = $1;

-- name: CreateSocialLink :exec
INSERT INTO social_links (name, url, sort_order)
VALUES ($1, $2, (SELECT COALESCE(max(sort_order), 0) + 1 FROM social_links));

-- name: UpdateSocialLink :exec
UPDATE social_links SET name = $2, url = $3 WHERE id = $1;

-- name: SetSocialLinkOrder :exec
UPDATE social_links SET sort_order = $2 WHERE id = $1;

-- name: DeleteSocialLink :exec
DELETE FROM social_links WHERE id = $1;

-- Settings ------------------------------------------------------------------

-- name: GetSiteSettings :one
SELECT * FROM site_settings WHERE id = 1;

-- name: UpdateSiteSettings :exec
UPDATE site_settings
SET hero_title = $1, hero_text = $2, footer_text = $3, contact_email = $4
WHERE id = 1;

-- name: UpdateHeroImages :exec
UPDATE site_settings
SET hero_image_front = $1, hero_image_back = $2, hero_text_color = $3
WHERE id = 1;

-- Admin account -------------------------------------------------------------

-- name: GetAdmin :one
SELECT * FROM admins WHERE id = $1;

-- name: UpdateAdminLogin :exec
UPDATE admins SET email = lower(sqlc.arg(email)), password_hash = sqlc.arg(password_hash) WHERE id = sqlc.arg(id);
