CREATE TABLE users (
                       id TEXT PRIMARY KEY,
                       username TEXT NOT NULL UNIQUE,
                       email TEXT,
                       balance INTEGER NOT NULL DEFAULT 0,
                       level INTEGER NOT NULL DEFAULT 1,
                       experience INTEGER NOT NULL DEFAULT 0,
                       referrer_id TEXT,
                       tasks_completed INTEGER NOT NULL DEFAULT 0,
                       last_active TIMESTAMPTZ DEFAULT NOW(),
                       created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
                       updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_users_balance ON users(balance DESC);
CREATE INDEX idx_users_referrer ON users(referrer_id);
CREATE INDEX idx_users_username ON users(username);
