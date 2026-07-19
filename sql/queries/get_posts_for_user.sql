-- name: GetPostsForUser :many
WITH target_user AS (
    SELECT *
    FROM users
    WHERE users.name = $1
)

SELECT posts.*
FROM feed_follows
INNER JOIN posts
    ON posts.feed_id = feed_follows.feed_id
INNER JOIN target_user
    ON target_user.id = feed_follows.user_id
ORDER BY published_at DESC
LIMIT $2;