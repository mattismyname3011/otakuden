-- Public site ---------------------------------------------------------------

-- name: ListPublishedPosts :many
SELECT p.id, p.title, p.slug, p.summary, p.cover_url, p.published_at, p.body,
       c.name AS category_name, c.slug AS category_slug
FROM posts p
LEFT JOIN categories c ON c.id = p.category_id
WHERE p.status = 'published'
  AND p.published_at <= now()
  AND (sqlc.narg(category_slug)::text IS NULL OR c.slug = sqlc.narg(category_slug)::text)
  AND (sqlc.narg(search)::text IS NULL OR p.title ILIKE '%' || sqlc.narg(search)::text || '%')
ORDER BY p.published_at DESC
LIMIT sqlc.arg(lim) OFFSET sqlc.arg(off);

-- name: CountPublishedPosts :one
SELECT count(*)
FROM posts p
LEFT JOIN categories c ON c.id = p.category_id
WHERE p.status = 'published'
  AND p.published_at <= now()
  AND (sqlc.narg(category_slug)::text IS NULL OR c.slug = sqlc.narg(category_slug)::text)
  AND (sqlc.narg(search)::text IS NULL OR p.title ILIKE '%' || sqlc.narg(search)::text || '%');

-- name: ListFeaturedPosts :many
SELECT p.id, p.title, p.slug, p.summary, p.cover_url, p.published_at, p.body,
       c.name AS category_name, c.slug AS category_slug
FROM posts p
LEFT JOIN categories c ON c.id = p.category_id
WHERE p.status = 'published' AND p.published_at <= now()
ORDER BY p.featured DESC, p.published_at DESC
LIMIT 3;

-- name: GetPublishedPostBySlug :one
SELECT p.*, c.name AS category_name, c.slug AS category_slug
FROM posts p
LEFT JOIN categories c ON c.id = p.category_id
WHERE p.slug = $1 AND p.status = 'published' AND p.published_at <= now();

-- name: ListRelatedPosts :many
SELECT p.id, p.title, p.slug, p.cover_url,
       c.name AS category_name
FROM posts p
LEFT JOIN categories c ON c.id = p.category_id
WHERE p.status = 'published' AND p.published_at <= now() AND p.id <> sqlc.arg(post_id)
ORDER BY (p.category_id IS NOT DISTINCT FROM sqlc.narg(category_id)) DESC, p.published_at DESC
LIMIT 3;

-- Admin ---------------------------------------------------------------------

-- name: ListAllPosts :many
SELECT p.id, p.title, p.slug, p.status, p.published_at, p.updated_at,
       c.name AS category_name
FROM posts p
LEFT JOIN categories c ON c.id = p.category_id
ORDER BY p.updated_at DESC
LIMIT sqlc.arg(lim);

-- name: GetPost :one
SELECT * FROM posts WHERE id = $1;

-- name: PostIDBySlug :one
SELECT id FROM posts WHERE slug = $1;

-- name: CreatePost :one
INSERT INTO posts (title, slug, summary, body, cover_url, category_id, status, featured, score, published_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
RETURNING id;

-- name: UpdatePost :exec
UPDATE posts
SET title = $2, slug = $3, summary = $4, body = $5, cover_url = $6, category_id = $7,
    status = $8, featured = $9, score = $10, published_at = $11, updated_at = now()
WHERE id = $1;

-- name: DeletePost :exec
DELETE FROM posts WHERE id = $1;

-- name: PostCounts :one
SELECT
    count(*) FILTER (WHERE status = 'published' AND published_at <= now()) AS published,
    count(*) FILTER (WHERE status = 'published' AND published_at > now())  AS scheduled,
    count(*) FILTER (WHERE status = 'draft')                               AS drafts
FROM posts;

-- name: ListSitemapPosts :many
SELECT slug, updated_at, published_at
FROM posts
WHERE status = 'published' AND published_at <= now()
ORDER BY published_at DESC;

-- name: PostIDBySlugPublished :one
SELECT id FROM posts
WHERE slug = $1 AND status = 'published' AND published_at <= now();
