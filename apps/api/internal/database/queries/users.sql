-- name: CreateUser :one
INSERT    INTO users (email, password_hash)
VALUES    ($1, $2)
RETURNING id,
          email,
          password_hash,
          created_at,
          updated_at;

-- name: GetUserByEmail :one
SELECT    id,
          email,
          password_hash,
          created_at,
          updated_at
FROM      users
WHERE     LOWER(email) = LOWER($1)
LIMIT     1;

-- name: GetUserByID :one
SELECT    id,
          email,
          password_hash,
          created_at,
          updated_at
FROM      users
WHERE     id = $1
LIMIT     1;

-- name: ChangeUserPassword :one
WITH      updated_user AS (
          UPDATE    users
          SET       password_hash = sqlc.arg (new_password_hash),
                    updated_at = NOW()
          WHERE     id = sqlc.arg (user_id)
          AND       password_hash = sqlc.arg (current_password_hash)
          RETURNING id
          ),
          deleted_sessions AS (
          DELETE    FROM sessions
          WHERE     user_id IN (
                    SELECT    id
                    FROM      updated_user
                    )
          )
SELECT    COUNT(*)::BIGINT
FROM      updated_user;
