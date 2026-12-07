-- +goose Up
CREATE TABLE registrations (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    phone TEXT NOT NULL,
    event_id INTEGER NOT NULL REFERENCES events(id),
    name TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'pending' CHECK (
        status IN ('pending', 'confirmed', 'cancelled')
    ),
    created_at INTEGER NOT NULL DEFAULT (unixepoch()),
    updated_at INTEGER NOT NULL DEFAULT (unixepoch()),

    UNIQUE (phone, event_id)
);

CREATE INDEX idx_registrations_event_id ON registrations(event_id);

-- +goose Down
DROP TABLE registrations;
