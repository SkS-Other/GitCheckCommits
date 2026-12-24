-- +goose Up
CREATE TABLE IF NOT EXISTS commit_daily (
    repo_id   INTEGER NOT NULL REFERENCES repositories(id) ON DELETE CASCADE,
    day       INTEGER NOT NULL,
    commits   INTEGER NOT NULL DEFAULT 0,
    additions INTEGER NOT NULL DEFAULT 0,
    deletions INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (repo_id, day)
);
CREATE INDEX IF NOT EXISTS idx_commit_daily_day ON commit_daily(day);
