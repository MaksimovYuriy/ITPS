CREATE TABLE tickets (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    title TEXT NOT NULL CHECK(LENGTH(BTRIM(title)) > 0),
    body TEXT NOT NULL CHECK(LENGTH(BTRIM(body)) > 0),
    status TEXT NOT NULL DEFAULT 'open' 
        CHECK(status IN ('open', 'in_progress', 'closed')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);