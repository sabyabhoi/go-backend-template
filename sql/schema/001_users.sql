-- Users table with hybrid authentication support
CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255),  -- Nullable for OAuth-only users
    google_id VARCHAR(255) UNIQUE,  -- Google OAuth user ID
    name VARCHAR(255),
    picture_url TEXT,
    auth_provider VARCHAR(50) NOT NULL DEFAULT 'password',  -- 'password', 'google', 'both'
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Create index on email for fast lookups
CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);

-- Create partial unique index on google_id (only for non-null values)
CREATE UNIQUE INDEX IF NOT EXISTS idx_users_google_id ON users(google_id) WHERE google_id IS NOT NULL;

-- Add constraint to ensure at least one auth method is present
ALTER TABLE users ADD CONSTRAINT chk_auth_method 
    CHECK (password_hash IS NOT NULL OR google_id IS NOT NULL);
