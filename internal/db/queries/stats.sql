-- name: InsertPageView :exec
INSERT INTO page_views (path, post_id, visitor_hash, source, device)
VALUES ($1, $2, $3, $4, $5);

-- name: StatsSummary :one
SELECT count(*)                     AS views,
       count(DISTINCT visitor_hash) AS visitors
FROM page_views
WHERE created_at >= sqlc.arg(from_time) AND created_at < sqlc.arg(to_time);

-- name: VisitsPerVisitor :many
-- Pages viewed by each visitor in the period; used for bounce rate.
SELECT count(*)::bigint AS pages
FROM page_views
WHERE created_at >= sqlc.arg(from_time) AND created_at < sqlc.arg(to_time)
GROUP BY visitor_hash;

-- name: StatsTimeline :many
SELECT date_trunc(sqlc.arg(bucket)::text, created_at)::timestamptz AS bucket_start,
       count(*)                     AS views,
       count(DISTINCT visitor_hash) AS visitors
FROM page_views
WHERE created_at >= sqlc.arg(from_time)
GROUP BY 1
ORDER BY 1;

-- name: TopPosts :many
SELECT p.title, p.slug, count(*) AS views
FROM page_views v
JOIN posts p ON p.id = v.post_id
WHERE v.created_at >= sqlc.arg(from_time)
GROUP BY p.id, p.title, p.slug
ORDER BY views DESC
LIMIT 5;

-- name: TopSources :many
SELECT source, count(DISTINCT visitor_hash) AS visitors
FROM page_views
WHERE created_at >= sqlc.arg(from_time) AND source <> 'Internal'
GROUP BY source
ORDER BY visitors DESC
LIMIT 8;

-- name: DeviceSplit :many
SELECT device, count(DISTINCT visitor_hash) AS visitors
FROM page_views
WHERE created_at >= sqlc.arg(from_time)
GROUP BY device
ORDER BY visitors DESC;

-- name: LiveVisitors :one
SELECT count(DISTINCT visitor_hash)
FROM page_views
WHERE created_at >= now() - interval '5 minutes';

-- name: SignupsSince :one
SELECT count(*) FROM subscribers
WHERE created_at >= sqlc.arg(from_time) AND created_at < sqlc.arg(to_time);
