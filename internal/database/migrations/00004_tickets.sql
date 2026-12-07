-- +goose Up
CREATE TABLE tickets (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    registration_id INTEGER NOT NULL REFERENCES registrations(id),
    reference TEXT NOT NULL UNIQUE,
    token TEXT NOT NULL UNIQUE,
    status TEXT NOT NULL DEFAULT 'issued' CHECK (
        status IN ('issued', 'used', 'revoked')
    ),
    issued_at INTEGER NOT NULL DEFAULT (unixepoch()),
    checked_in_at INTEGER
);

CREATE INDEX idx_tickets_registration_id ON tickets(registration_id);

-- +goose Down
DROP TABLE tickets;
