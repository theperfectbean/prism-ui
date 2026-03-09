CREATE TABLE IF NOT EXISTS active_models (
    id TEXT PRIMARY KEY,
    display_name TEXT NOT NULL,
    provider TEXT NOT NULL,
    tier TEXT NOT NULL
);
