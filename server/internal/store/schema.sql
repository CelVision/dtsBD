-- PHPDTS-2D SQLite baseline schema (WAL mode)

CREATE TABLE IF NOT EXISTS users (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    username      TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    display_name  TEXT NOT NULL,
    role          TEXT NOT NULL DEFAULT 'player',
    avatar        TEXT NOT NULL DEFAULT 'f_0.gif',
    created_at    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS matches (
    id             INTEGER PRIMARY KEY AUTOINCREMENT,
    room_id        TEXT NOT NULL,
    mode           TEXT NOT NULL,
    ending_type    TEXT NOT NULL DEFAULT '',
    winner_user_id INTEGER NULL REFERENCES users(id),
    started_at     DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    ended_at       DATETIME NULL,
    summary_json   TEXT NOT NULL DEFAULT '{}'
);

CREATE INDEX IF NOT EXISTS idx_matches_room_id ON matches(room_id);

CREATE TABLE IF NOT EXISTS match_participants (
    match_id      INTEGER NOT NULL REFERENCES matches(id) ON DELETE CASCADE,
    user_id       INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    club_id       INTEGER NOT NULL,
    kills         INTEGER NOT NULL DEFAULT 0,
    damage_dealt  INTEGER NOT NULL DEFAULT 0,
    survival_sec  INTEGER NOT NULL DEFAULT 0,
    placement     INTEGER NOT NULL DEFAULT 0,
    is_winner     INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (match_id, user_id)
);
