CREATE TABLE users (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    email TEXT NOT NULL CHECK(LENGTH(BTRIM(email)) > 0),
    password_hash TEXT NOT NULL CHECK(LENGTH(BTRIM(password_hash)) > 0),
    role TEXT NOT NULL DEFAULT 'agent'
        CHECK(role IN ('agent', 'admin')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX users_email_unique_idx ON users (LOWER(email));