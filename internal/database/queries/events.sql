-- name: CreateEvent :exec
INSERT INTO events (name, starts_at, venue, capacity, price)
VALUES (?, ?, ?, ?, ?);

-- name: ListEvents :many
SELECT id, name, starts_at, venue, capacity, price
FROM events
ORDER BY starts_at, id
LIMIT 10;

-- name: ListOpenEvents :many
SELECT *
FROM events
WHERE status = 'open'
ORDER BY starts_at, id
LIMIT 10;

-- name: GetEvent :one
SELECT id, name, starts_at, venue, capacity, price
FROM events
WHERE id = ?;

-- name: UpdateEvent :one
UPDATE events
SET name = ?,
    description = ?,
    starts_at = ?,
    venue = ?,
    capacity = ?,
    price = ?,
    status = ?,
    updated_at = unixepoch()
WHERE id = ?
RETURNING *;

-- name: CloseEvent :exec
UPDATE events
SET status = 'closed', updated_at = unixepoch()
WHERE id = ?;
