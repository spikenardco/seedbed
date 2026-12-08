-- name: CreateTable :one
INSERT INTO schema (id)
VALUES (?)
RETURNING *;

