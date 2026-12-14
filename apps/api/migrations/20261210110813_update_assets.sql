-- +goose Up
ALTER     TABLE assets
ADD       COLUMN metadata JSONB NOT NULL DEFAULT '{}'::JSONB;

-- +goose Down
ALTER     TABLE assets
DROP      COLUMN IF EXISTS metadata;
