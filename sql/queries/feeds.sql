-- name: CreateFeed :one
INSERT INTO feeds (id, created_at, updated_at, name, user_id, url)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: GetFeeds :many
SELECT id, created_at, updated_at, name, user_id, url FROM feeds;


-- name: GetFeedsWithUser :many
SELECT
    f.id,
    f.created_at,
    f.updated_at,
    f.name,
    f.user_id,
    f.url,
    u.name AS user_name
FROM feeds f
JOIN users u ON u.id = f.user_id;


-- name: GetFeedWithUrl :one
SELECT id, created_at, updated_at, name, user_id, url FROM feeds WHERE url = $1;

-- name: MarkFeedFetched :exec
UPDATE feeds SET last_fetched_at = NOW(), updated_at = NOW() WHERE id = $1;

-- name: GetNextFeedToFetch :one
SELECT id, created_at, updated_at, name, user_id, url, last_fetched_at
FROM feeds
ORDER BY last_fetched_at ASC NULLS FIRST
LIMIT 1;