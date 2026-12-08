-- +goose Up
CREATE TABLE schema (
    id INTEGER PRIMARY KEY AUTOINCREMENT
);


-- +goose Down
DROP TABLE schema;
