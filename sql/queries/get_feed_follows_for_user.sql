-- name: GetFeedFollowsForUser :many
WITH target_user AS (
    SELECT * FROM users
    WHERE users.name = $1
)

SELECT
    feeds.name AS feed_name,
    feeds.url AS url
FROM feed_follows
INNER JOIN target_user
    ON feed_follows.user_id = target_user.id
INNER JOIN feeds
    ON feed_follows.feed_id = feeds.id;