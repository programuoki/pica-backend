-- +goose Up
CREATE TABLE users (
                       id            INTEGER PRIMARY KEY AUTOINCREMENT,
                       email         TEXT NOT NULL UNIQUE,
                       password_hash TEXT,                        -- nullable: Google users have no password
                       created_at    TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- +goose Down
DROP TABLE users;