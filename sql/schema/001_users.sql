-- +goose Up
-- Make sure the UUID generation function is available
-- (use the one you prefer: uuid-ossp or pgcrypto)
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE users (
    id          UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    created_at  TIMESTAMP    NOT NULL DEFAULT now(),
    updated_at  TIMESTAMP    NOT NULL DEFAULT now(),
    name        TEXT        NOT NULL UNIQUE
);

-- +goose Down
DROP TABLE users;