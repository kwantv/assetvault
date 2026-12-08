-- name: CreateAsset :one
INSERT    INTO assets (
          user_id,
          name,
          description,
          file_name,
          content_type,
          size_bytes,
          storage_key
          )
VALUES    ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: ListAssetByUser :many
SELECT    *
FROM      assets
WHERE     user_id = $1
ORDER BY  created_at DESC;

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
