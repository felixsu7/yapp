-- +migrate Up
CREATE TABLE IF NOT EXISTS `users` (
    `id` integer NOT NULL PRIMARY KEY AUTOINCREMENT,
    `username` text NOT NULL UNIQUE,
    `email` text NULL,
    `password_hash` blob NOT NULL,
    `current_session` text NULL,
    `bio` text NULL,
    `display_name` text NULL,
    `created_at` datetime NOT NULL,
    `last_seen` datetime NOT NULL,
    `signature` blob NOT NULL DEFAULT ''
);

CREATE UNIQUE INDEX IF NOT EXISTS `users_username_index` ON `users` (
    `username`
);

CREATE TABLE IF NOT EXISTS `sessions` (
    `token` text NOT NULL PRIMARY KEY,
    `issued_at` datetime NOT NULL,
    `expires_at` datetime NOT NULL,
    `owner_id` integer NOT NULL,
    `identifiers` blob NOT NULL,

    CONSTRAINT `owner` FOREIGN KEY (
        `owner_id`
    ) REFERENCES `users` (`id`)
);

CREATE TABLE IF NOT EXISTS `boards` (
    `id` integer NOT NULL PRIMARY KEY,
    `name` text NOT NULL,
    `description` text NOT NULL DEFAULT '',
    `category_id` integer NOT NULL,

    CONSTRAINT `category` FOREIGN KEY (
        `category_id`
    ) REFERENCES `board_categories` (`id`)
);

CREATE TABLE IF NOT EXISTS `board_categories` (
    `id` integer NOT NULL PRIMARY KEY,
    `name` text NOT NULL,
    `description` text NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS `posts` (
    `id` integer NOT NULL PRIMARY KEY AUTOINCREMENT,
    `content` blob NOT NULL,
    `posted_at` datetime NOT NULL,
    `author_id` integer NOT NULL,
    `board_id` integer NOT NULL,
    `replying_to` integer NULL,

    CONSTRAINT `author` FOREIGN KEY (
        `author_id`
    ) REFERENCES `users` (`id`),

    CONSTRAINT `board` FOREIGN KEY (
        `board_id`
    ) REFERENCES `boards` (`id`),

    CONSTRAINT `reply` FOREIGN KEY (
        `replying_to`
    ) REFERENCES `posts` (`id`)
);

INSERT INTO board_categories (name, description) VALUES (
    'index_group', ''
);
INSERT INTO boards (name, description, category_id) VALUES (
    'index_board', '', 1
);

-- +migrate Down
DROP TABLE IF EXISTS `users`;
DROP TABLE IF EXISTS `sessions`;

DROP TABLE IF EXISTS `boards`;
DROP TABLE IF EXISTS `board_categories`;
DROP TABLE IF EXISTS `posts`;

DROP INDEX IF EXISTS `users_username_key`;
