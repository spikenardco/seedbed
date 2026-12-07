-- name: CreateRegistration :one
INSERT INTO registrations (phone, event_id, name)
VALUES (?, ?, ?)
RETURNING *;

-- name: GetRegistration :one
SELECT registrations.id, registrations.name AS attendee_name,
    events.name AS event_name, events.starts_at, events.venue, events.price
FROM registrations
JOIN events ON events.id = registrations.event_id
WHERE registrations.id = ? AND registrations.phone = ?;

-- name: ConfirmRegistration :one
UPDATE registrations
SET status = 'confirmed', updated_at = unixepoch()
WHERE id = ? AND status = 'pending'
RETURNING *;

-- name: CancelRegistration :one
UPDATE registrations
SET status = 'cancelled', updated_at = unixepoch()
WHERE id = ?
RETURNING *;

-- name: CountEventRegistrations :one
SELECT COUNT(*)
FROM registrations
WHERE event_id = ? AND status = 'confirmed';

-- name: ListEventRegistrations :many
SELECT *
FROM registrations
WHERE event_id = ?
ORDER BY created_at, id;

-- name: ListRegistrations :many
SELECT registrations.id, registrations.name AS attendee_name,
    events.name AS event_name, events.starts_at, events.venue, events.price
FROM registrations
JOIN events ON events.id = registrations.event_id
WHERE registrations.phone = ?
ORDER BY registrations.id DESC
LIMIT 10;
