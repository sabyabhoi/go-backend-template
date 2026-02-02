-- name: GetUserByID :one
SELECT * FROM users WHERE id = $1;

-- name: GetUserByEmail :one
SELECT * FROM users WHERE email = $1;

-- name: GetUserByGoogleID :one
SELECT * FROM users WHERE google_id = $1;

-- name: CreateUserWithPassword :one
INSERT INTO users (email, password_hash, name, auth_provider)
VALUES ($1, $2, $3, 'password')
RETURNING *;

-- name: CreateUserWithGoogle :one
INSERT INTO users (email, google_id, name, picture_url, auth_provider)
VALUES ($1, $2, $3, $4, 'google')
RETURNING *;

-- name: LinkGoogleAccount :one
UPDATE users 
SET google_id = $2, 
    picture_url = COALESCE($3, picture_url),
    name = COALESCE($4, name),
    auth_provider = 'both',
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1
RETURNING *;

-- name: UpdateUserProfile :one
UPDATE users 
SET name = COALESCE($2, name),
    email = COALESCE($3, email),
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1
RETURNING *;

-- name: UpdateUserPassword :exec
UPDATE users 
SET password_hash = $2,
    auth_provider = CASE 
        WHEN google_id IS NOT NULL THEN 'both'
        ELSE 'password'
    END,
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1;

-- name: DeleteUser :exec
DELETE FROM users WHERE id = $1;

-- name: UserExists :one
SELECT EXISTS(SELECT 1 FROM users WHERE email = $1) AS exists;
