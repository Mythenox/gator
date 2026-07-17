-- name: GetOneFeed :one
SELECT * 
FROM feeds
WHERE url = $1;