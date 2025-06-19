-- name: CreateUser :one
INSERT INTO users (
    username, email, password_hash, display_name, created_at
) VALUES (?, ?, ?, ?, ?) RETURNING *;

-- name: GetUserByID :one
SELECT * FROM users
WHERE id = ? LIMIT 1;

-- name: GetUserByUsername :one
SELECT * FROM users
WHERE username = ? LIMIT 1;

-- name: GetUsersByEmail :many
SELECT * FROM users
WHERE email = ?;

-- name: UpdateUserDisplayName :one
UPDATE users SET display_name = ?
WHERE id = ? RETURNING *;

-- name: UpdateUserSignature :one
UPDATE users SET signature = ?
WHERE id = ? RETURNING *;

-- name: UpdateUserBio :one
UPDATE users SET bio = ?
WHERE id = ? RETURNING *;

-- name: UpdateUserSession :one
UPDATE users SET current_session = ?
WHERE id = ? RETURNING *;

-- name: UpdateUserUsername :one
UPDATE users SET username = ?
WHERE id = ? RETURNING *;

-- name: UpdateUserEmail :one
UPDATE users SET email = ?
WHERE id = ? RETURNING *;

-- name: UpdateUserPasswordHash :one
UPDATE users SET password_hash = ?
WHERE id = ? RETURNING *;

-- name: AuthenticateUser :one
SELECT * FROM users
WHERE username = ? AND password_hash = ? LIMIT 1;


-- name: IssueSession :one 
INSERT INTO sessions (
    token, issued_at, expires_at, owner_id, identifiers
) VALUES (?, ?, ?, ?, ?) RETURNING *;

-- name: GetSessionByToken :one 
SELECT * FROM sessions
WHERE token = ? LIMIT 1;

-- name: GetSessionsByOwner :many
SELECT * FROM sessions
WHERE owner_id = ?;

-- name: ExpireSession :exec
UPDATE sessions SET expired = TRUE
WHERE token = ?;


-- name: CreateBoard :one
INSERT INTO boards (id, name, description, category) VALUES (
    ?, ?, ?, ?
) RETURNING *;

-- name: GetBoards :many
SELECT * FROM boards;


-- name: CreatePost :one
INSERT INTO posts (
    content, posted_at, author_id, board_id, replying_to
) VALUES (?, ?, ?, ?, ?) RETURNING *;

-- name: GetPostById :one
SELECT * FROM posts
WHERE id = ? LIMIT 1;

-- name: GetPostsByAuthor :many
SELECT * FROM posts
WHERE author_id = ? LIMIT ? OFFSET ?;

-- name: PaginateNewestPosts :many
SELECT * FROM posts
WHERE board_id = ?
ORDER BY id DESC LIMIT ? OFFSET ?;

-- name: PostCount :one
SELECT count(board_id) FROM posts WHERE board_id = ?;

-- name: UpdatePost :one
UPDATE posts SET content = ?
WHERE id = ? RETURNING *;
