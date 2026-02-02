-- name: CreateWebhook :one
INSERT INTO webhooks (event_type, payload, source, verified)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetWebhookByID :one
SELECT * FROM webhooks WHERE id = $1;

-- name: GetWebhooksBySource :many
SELECT * FROM webhooks 
WHERE source = $1 
ORDER BY received_at DESC
LIMIT $2 OFFSET $3;

-- name: GetUnprocessedWebhooks :many
SELECT * FROM webhooks 
WHERE processed = FALSE 
ORDER BY received_at ASC
LIMIT $1;

-- name: MarkWebhookProcessed :exec
UPDATE webhooks 
SET processed = TRUE 
WHERE id = $1;

-- name: GetRecentWebhooks :many
SELECT * FROM webhooks 
ORDER BY received_at DESC
LIMIT $1;

-- name: DeleteOldWebhooks :exec
DELETE FROM webhooks 
WHERE received_at < $1;
