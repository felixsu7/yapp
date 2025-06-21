-- +migrate Up
CREATE TABLE IF NOT EXISTS users (
    id INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
    username TEXT NOT NULL UNIQUE,
    email TEXT NOT NULL DEFAULT '',
    password_hash BLOB NOT NULL,
    current_session TEXT NULL,
    bio TEXT NOT NULL DEFAULT '',
    display_name TEXT NOT NULL DEFAULT '',
    created_at DATETIME NOT NULL,
    -- last_seen DATETIME NOT NULL DEFAULT datetime('now','subsec'),
    signature BLOB NOT NULL DEFAULT ''
);

CREATE UNIQUE INDEX IF NOT EXISTS users_username_index ON users (
    username
);

CREATE TABLE IF NOT EXISTS sessions (
    token TEXT NOT NULL PRIMARY KEY,
    issued_at DATETIME NOT NULL,
    expires_at DATETIME NOT NULL,
    expired BOOLEAN NOT NULL DEFAULT FALSE,
    owner_id INTEGER NOT NULL,
    identifiers BLOB NOT NULL
);

CREATE TABLE IF NOT EXISTS boards (
    id TEXT NOT NULL PRIMARY KEY,
    name TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    category TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS posts (
    id INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
    content BLOB NOT NULL,
    posted_at DATETIME NOT NULL,
    author_id INTEGER NOT NULL,
    board_id TEXT NOT NULL,
    replying_to INTEGER NULL
);

-- +migrate Down
DROP TABLE IF EXISTS users;
DROP TABLE IF EXISTS sessions;

DROP TABLE IF EXISTS boards;
DROP TABLE IF EXISTS posts;
