-- name: CreateNote :one
INSERT INTO notes (body) VALUES (?)
RETURNING id, body, created_at;

-- name: GetNote :one
SELECT id, body, created_at FROM notes WHERE id = ?;
