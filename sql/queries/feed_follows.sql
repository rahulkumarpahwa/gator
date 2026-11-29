-- name: CreateFeedFollow :one
WITH inserted_feed_follow AS (
    INSERT INTO feed_follows (user_id, feed_id)
    VALUES (sqlc.arg('user_id'), sqlc.arg('feed_id'))
    RETURNING *
)
SELECT
    inserted_feed_follow.*,
    feeds.name AS feed_name,
    users.name AS user_name
FROM inserted_feed_follow
INNER JOIN feeds ON inserted_feed_follow.feed_id = feeds.id
INNER JOIN users ON inserted_feed_follow.user_id = users.id;   

-- name: GetFeedFollowsForUser :many
SELECT 
    feeds.name AS feed_name,
    feeds.id AS feed_id,
    users.name As user_name
FROM feed_follows
INNER JOIN feeds ON feed_follows.feed_id = feeds.id
INNER JOIN users ON feed_follows.user_id = users.id
WHERE users.name = sqlc.arg('user_name');

-- name: DeleteFeedFollowsForUserIDAndFeedID :exec
DELETE FROM feed_follows WHERE user_id = $1 AND feed_id = $2;
