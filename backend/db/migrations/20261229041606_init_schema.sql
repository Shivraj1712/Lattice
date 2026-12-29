-- migrate:up
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL CHECK(length(trim(name)) > 2),
    email TEXT NOT NULL UNIQUE,
    password_hash TEXT DEFAULT NULL CHECK(length(trim(password_hash)) > 8),
    auth_provider TEXT NOT NULL DEFAULT 'local',
    auth_provider_id TEXT DEFAULT NULL,
    avatar_url TEXT DEFAULT '',
    avatar_public_id TEXT DEFAULT NULL,
    role TEXT NOT NULL DEFAULT 'user',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NULL
); 

-- migrate:down

DROP TABLE IF EXISTS users;