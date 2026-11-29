-- name: CreatePost :one
INSERT INTO posts (id, name, created_at, updated_at, title, url, description, published_at, feed_id)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING *;

-- name: GetPostsForUsers :many
SELECT id, created_at, updated_at, title, url, description, published_at, feed_id FROM posts ORDER BY created_at DESC LIMIT $1;