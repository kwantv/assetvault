-- +goose Up
CREATE    TABLE assets (
          id UUID PRIMARY KEY DEFAULT GEN_RANDOM_UUID(),
          user_id UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
          name TEXT NOT NULL,
          description TEXT,
          file_name TEXT NOT NULL,
          content_type TEXT NOT NULL,
          size_bytes BIGINT NOT NULL,
          storage_key TEXT NOT NULL UNIQUE,
          created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
          updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
          CONSTRAINT assets_name_not_empty CHECK (LENGTH(TRIM(name)) > 0),
          CONSTRAINT assets_size_positive CHECK (size_bytes > 0)
          );

CREATE    INDEX assets_user_id_created_at_idx ON assets (user_id, created_at DESC);

-- +goose Down
DROP      TABLE assets;
