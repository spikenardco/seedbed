-- name: CreateTicket :one
INSERT INTO tickets (registration_id, reference, token)
VALUES (?, ?, ?)
RETURNING *;

-- name: GetTicketByToken :one
SELECT * FROM tickets WHERE token = ?;

-- name: GetTicketByReference :one
SELECT * FROM tickets WHERE reference = ?;

-- name: ListTicketsByPhone :many
SELECT tickets.id,
    tickets.registration_id,
    tickets.reference,
    tickets.token,
    tickets.status,
    tickets.issued_at,
    tickets.checked_in_at
FROM tickets
JOIN registrations ON registrations.id = tickets.registration_id
WHERE registrations.phone = ?
ORDER BY tickets.id DESC;

-- name: ListTicketsByRegistration :many
SELECT *
FROM tickets
WHERE registration_id = ?
ORDER BY id DESC;

-- name: CheckInTicket :one
UPDATE tickets
SET status = 'used', checked_in_at = unixepoch()
WHERE token = ? AND status = 'issued'
RETURNING *;

-- name: RevokeTicket :one
UPDATE tickets
SET status = 'revoked'
WHERE token = ? AND status = 'issued'
RETURNING *;
