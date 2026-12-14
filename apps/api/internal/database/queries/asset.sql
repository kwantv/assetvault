-- name: CreateAsset :one
INSERT    INTO assets (
          user_id,
          name,
          description,
          file_name,
          content_type,
          size_bytes,
          storage_key,
          metadata
          )
VALUES    ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING *;

-- name: ListAssetByUser :many
SELECT    *
FROM      assets
WHERE     user_id = sqlc.arg (user_id)::UUID
AND       (
          sqlc.arg (search)::TEXT = ''
OR        name ILIKE '%' || sqlc.arg (search)::TEXT || '%'
OR        file_name ILIKE '%' || sqlc.arg (search)::TEXT || '%'
OR        COALESCE(description, '') ILIKE '%' || sqlc.arg (search)::TEXT || '%'
          )
ORDER BY  CASE
                    WHEN sqlc.arg (sort)::TEXT = 'oldest' THEN created_at
          END ASC,
          CASE
                    WHEN sqlc.arg (sort)::TEXT = 'name' THEN LOWER(name)
          END ASC,
          CASE
                    WHEN sqlc.arg (sort)::TEXT = 'largest' THEN size_bytes
          END DESC,
          CASE
                    WHEN sqlc.arg (sort)::TEXT = 'smallest' THEN size_bytes
          END ASC,
          created_at DESC,
          id DESC
LIMIT     sqlc.arg (page_limit)::INT
OFFSET    sqlc.arg (page_offset)::INT;

-- name: CountAssetByUser :one
SELECT    COUNT(*)
FROM      assets
WHERE     user_id = $1
AND       (
          sqlc.arg (search)::TEXT = ''
OR        name ILIKE '%' || sqlc.arg (search)::TEXT || '%'
OR        file_name ILIKE '%' || sqlc.arg (search)::TEXT || '%'
OR        COALESCE(description, '') ILIKE '%' || sqlc.arg (search)::TEXT || '%'
          );

-- name: GetAssetByID :one
SELECT    *
FROM      assets
WHERE     id = $1
AND       user_id = $2
LIMIT     1;

-- name: UpdateAsset :one
UPDATE    assets
SET       name = $3,
          description = $4,
          updated_at = NOW()
WHERE     id = $1
AND       user_id = $2
RETURNING *;

-- name: DeleteAsset :execrows
DELETE    FROM assets
WHERE     id = $1
AND       user_id = $2;
