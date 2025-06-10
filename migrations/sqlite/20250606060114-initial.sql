-- +migrate Up
CREATE TABLE IF NOT EXISTS `users` (
    `id` integer NOT NULL PRIMARY KEY AUTOINCREMENT,
    `username` text NOT NULL UNIQUE,
    `email` text NOT NULL,
    `password_hash` blob NOT NULL,
    `permissions` integer NOT NULL DEFAULT (0),
    `bio` text NULL,
    `display_name` text NULL,
    `created_at` datetime NOT NULL,
    `last_seen` datetime NOT NULL,
    `current_session` text NULL UNIQUE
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

CREATE TABLE IF NOT EXISTS `posts` (
    `id` integer NOT NULL PRIMARY KEY AUTOINCREMENT,
    `content` blob NOT NULL,
    `creation` datetime NOT NULL,
    `author` integer NOT NULL,
    `visibility` integer NOT NULL DEFAULT (0),

    CONSTRAINT `post_author` FOREIGN KEY (
        `author`
    ) REFERENCES `users` (`id`)
);


-- +migrate Down
DROP TABLE IF EXISTS `users`;
DROP TABLE IF EXISTS `sessions`;
DROP TABLE IF EXISTS `posts`;

DROP INDEX IF EXISTS `users_username_key`;
