-- name: FollowFeed :one
WITH new_follow AS (
    INSERT INTO feed_follows (id, created_at, updated_at, user_id, feed_id)
    VALUES ($1, now(), now(), $2, $3)
    RETURNING id, created_at, updated_at, user_id, feed_id
)
SELECT
    nf.id,
    nf.created_at,
    nf.updated_at,
    nf.user_id,
    nf.feed_id,
    u.name     AS user_name,
    f.name     AS feed_name
FROM new_follow nf
JOIN users u ON nf.user_id = u.id
JOIN feeds f ON nf.feed_id = f.id;

-- name: UnfollowFeed :one
DELETE FROM feed_follows
WHERE user_id = $1 AND feed_id = $2
RETURNING id;