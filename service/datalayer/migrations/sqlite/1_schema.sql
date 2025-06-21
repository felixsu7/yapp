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
    identifiers BLOB NOT NULL,

    CONSTRAINT owner FOREIGN KEY (
        owner_id
    ) REFERENCES users (id)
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
    replying_to INTEGER NULL,

    CONSTRAINT author FOREIGN KEY (
        author_id
    ) REFERENCES users (id),

    CONSTRAINT board FOREIGN KEY (
        board_id
    ) REFERENCES boards (id),

    CONSTRAINT reply FOREIGN KEY (
        replying_to
    ) REFERENCES posts (id)
);

-- +migrate Down
DROP TABLE IF EXISTS users;
DROP TABLE IF EXISTS sessions;

DROP TABLE IF EXISTS boards;
DROP TABLE IF EXISTS posts;
