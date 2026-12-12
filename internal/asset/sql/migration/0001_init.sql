CREATE TABLE IF NOT EXISTS migration (
    name TEXT PRIMARY KEY,
    applied_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS user (
    id INTEGER PRIMARY KEY,
    username TEXT NOT NULL UNIQUE,
    password TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS rating (
    name TEXT PRIMARY KEY
);

CREATE TABLE IF NOT EXISTS survey (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    rating TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (rating) REFERENCES rating (name)
);

-- Seed ratings.
INSERT
    OR IGNORE INTO rating (name)
    VALUES
        ('Good'),
        ('OK'),
        ('Poor');
