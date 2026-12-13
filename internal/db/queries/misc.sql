-- name: ListCategories :many
SELECT * FROM categories ORDER BY sort_order, name;

-- name: CreateSubscriber :exec
INSERT INTO subscribers (email) VALUES ($1) ON CONFLICT (email) DO NOTHING;

-- name: ListSubscribers :many
SELECT * FROM subscribers ORDER BY created_at DESC LIMIT sqlc.arg(lim);

-- name: CountSubscribers :one
SELECT count(*) FROM subscribers;

-- name: GetAdminByEmail :one
SELECT * FROM admins WHERE email = lower(sqlc.arg(email));

-- name: CountAdmins :one
SELECT count(*) FROM admins;

-- name: CreateAdmin :exec
INSERT INTO admins (email, password_hash) VALUES (lower(sqlc.arg(email)), sqlc.arg(password_hash));
