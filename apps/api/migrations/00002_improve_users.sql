-- +goose Up
-- Let PostgreSQL generate UUIDs automatically.
ALTER     TABLE users
ALTER     COLUMN id
SET       DEFAULT GEN_RANDOM_UUID();

-- Enforce case-insensitive email uniqueness.
ALTER     TABLE users
DROP      CONSTRAINT users_email_key;

CREATE    UNIQUE INDEX users_email_lower_unique_idx ON users (LOWER(email));

-- +goose Down
DROP      INDEX users_email_lower_unique_idx;

ALTER     TABLE users
ADD       CONSTRAINT users_email_key UNIQUE (email);

ALTER     TABLE users
ALTER     COLUMN id
DROP      DEFAULT;
