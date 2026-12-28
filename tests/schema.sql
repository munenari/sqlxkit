CREATE TABLE users (
	id TEXT PRIMARY KEY,
	email TEXT UNIQUE NOT NULL,
	name TEXT NOT NULL,
	created_at BIGINT NOT NULL,
	ref_id UUID
);

CREATE TABLE auth_codes (
	code TEXT PRIMARY KEY,
	user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	expires_at BIGINT NOT NULL
);

CREATE INDEX idx_auth_codes_expires_at ON auth_codes (expires_at);
