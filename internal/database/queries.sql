-- SQL queries for sqlc code generation
-- Each query is annotated with its name and return type

-- =============================================================================
-- User Queries
-- =============================================================================

-- name: GetUserByID :one
-- Retrieve a single user by their database ID
SELECT * FROM users WHERE id = ? LIMIT 1;

-- name: GetUserByGitHubID :one
-- Retrieve a user by their GitHub ID (used during OAuth)
SELECT * FROM users WHERE github_id = ? LIMIT 1;

-- name: CreateUser :one
-- Create a new user from GitHub OAuth data
INSERT INTO users (github_id, username, email, avatar_url, name)
VALUES (?, ?, ?, ?, ?)
RETURNING *;

-- name: UpdateUser :one
-- Update user profile from GitHub OAuth refresh
UPDATE users
SET username = ?, email = ?, avatar_url = ?, name = ?, updated_at = CURRENT_TIMESTAMP
WHERE id = ?
RETURNING *;

-- name: DeleteUser :exec
-- Delete a user and cascade to their posts
DELETE FROM users WHERE id = ?;

-- =============================================================================
-- Post Queries
-- =============================================================================

-- name: GetPostByID :one
-- Retrieve a single post with author information
SELECT
    p.*,
    u.username as author_username,
    u.avatar_url as author_avatar_url
FROM posts p
JOIN users u ON p.user_id = u.id
WHERE p.id = ? LIMIT 1;

-- name: ListPosts :many
-- List posts with pagination, ordered by most recent first
-- Uses LIMIT/OFFSET pagination for simplicity
SELECT
    p.*,
    u.username as author_username,
    u.avatar_url as author_avatar_url
FROM posts p
JOIN users u ON p.user_id = u.id
ORDER BY p.created_at DESC
LIMIT ? OFFSET ?;

-- name: CountPosts :one
-- Count total posts for pagination calculations
SELECT COUNT(*) as count FROM posts;

-- name: ListPostsByUser :many
-- List posts by a specific user with pagination
SELECT
    p.*,
    u.username as author_username,
    u.avatar_url as author_avatar_url
FROM posts p
JOIN users u ON p.user_id = u.id
WHERE p.user_id = ?
ORDER BY p.created_at DESC
LIMIT ? OFFSET ?;

-- name: CountPostsByUser :one
-- Count posts by a specific user
SELECT COUNT(*) as count FROM posts WHERE user_id = ?;

-- name: CreatePost :one
-- Create a new post
INSERT INTO posts (user_id, title, content)
VALUES (?, ?, ?)
RETURNING *;

-- name: UpdatePost :one
-- Update an existing post (only by owner)
UPDATE posts
SET title = ?, content = ?, updated_at = CURRENT_TIMESTAMP
WHERE id = ? AND user_id = ?
RETURNING *;

-- name: DeletePost :exec
-- Delete a post (only by owner)
DELETE FROM posts WHERE id = ? AND user_id = ?;

-- name: GetPostOwner :one
-- Get the owner ID of a post (for authorization checks)
SELECT user_id FROM posts WHERE id = ? LIMIT 1;

-- =============================================================================
-- Session Queries (for database-backed sessions)
-- =============================================================================

-- name: GetSession :one
-- Retrieve a session by ID
SELECT * FROM sessions WHERE id = ? AND expires_at > CURRENT_TIMESTAMP LIMIT 1;

-- name: CreateSession :exec
-- Create a new session
INSERT INTO sessions (id, user_id, data, expires_at)
VALUES (?, ?, ?, ?);

-- name: UpdateSession :exec
-- Update session data
UPDATE sessions SET data = ?, expires_at = ? WHERE id = ?;

-- name: DeleteSession :exec
-- Delete a session (logout)
DELETE FROM sessions WHERE id = ?;

-- name: DeleteExpiredSessions :exec
-- Clean up expired sessions (run periodically)
DELETE FROM sessions WHERE expires_at < CURRENT_TIMESTAMP;

-- name: DeleteUserSessions :exec
-- Delete all sessions for a user (logout everywhere)
DELETE FROM sessions WHERE user_id = ?;
