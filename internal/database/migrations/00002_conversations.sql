-- +goose Up
CREATE TABLE conversations (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    event_id INTEGER NOT NULL REFERENCES events(id),
    phone TEXT NOT NULL UNIQUE,
    state TEXT NOT NULL CHECK (
        state IN ('awaiting_name', 'awaiting_confirmation')
    ),
    name TEXT,
    created_at INTEGER NOT NULL DEFAULT (unixepoch()),
    updated_at INTEGER NOT NULL DEFAULT (unixepoch())
);

CREATE INDEX idx_conversations_updated_at ON conversations(updated_at);

-- +goose Down
DROP TABLE conversations;
