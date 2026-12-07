-- name: StartConversation :one
INSERT OR REPLACE INTO conversations (phone, event_id, state)
SELECT CAST(sqlc.arg(phone) AS TEXT), events.id, 'awaiting_name'
FROM events WHERE events.id = sqlc.arg(event_id)
RETURNING *;

-- name: GetConversation :one
SELECT * FROM conversations WHERE phone = ?;

-- name: SetConversationName :one
UPDATE conversations
SET name = sqlc.arg(name), state = 'awaiting_confirmation', updated_at = unixepoch()
WHERE id = sqlc.arg(id) AND phone = sqlc.arg(phone) AND state = 'awaiting_name'
RETURNING *;

-- name: ClearConversation :exec
DELETE FROM conversations WHERE phone = ?;

-- name: CreateConversation :one
INSERT INTO conversations (phone, event_id, state)
VALUES (?, ?, 'awaiting_name')
RETURNING *;

-- name: GetConversationByPhone :one
SELECT * FROM conversations WHERE phone = ?;

-- name: UpdateConversation :one
UPDATE conversations
SET event_id = ?,
    state = ?,
    name = ?,
    updated_at = unixepoch()
WHERE id = ?
RETURNING *;

-- name: DeleteConversation :exec
DELETE FROM conversations WHERE phone = ?;

-- name: DeleteExpiredConversations :execrows
DELETE FROM conversations WHERE updated_at < ?;
