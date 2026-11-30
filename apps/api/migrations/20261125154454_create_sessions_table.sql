-- +goose Up
CREATE    TABLE sessions (
          token_hash BYTEA PRIMARY KEY CHECK (OCTET_LENGTH(token_hash) = 32),
          user_id UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
          expires_at TIMESTAMPTZ NOT NULL,
          created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
          );

CREATE    INDEX sessions_user_id_idx ON sessions (user_id);

CREATE    INDEX sessions_expires_at_idx ON sessions (expires_at);

-- +goose Down
DROP      TABLE sessions;
