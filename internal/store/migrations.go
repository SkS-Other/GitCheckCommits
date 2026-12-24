package store

const schemaSQL = `
CREATE TABLE IF NOT EXISTS repo_groups (
    id               INTEGER PRIMARY KEY AUTOINCREMENT,
    name             TEXT NOT NULL UNIQUE COLLATE NOCASE,
    color            TEXT NOT NULL DEFAULT '',
    collapsed        INTEGER NOT NULL DEFAULT 0,
    sort_order       INTEGER NOT NULL DEFAULT 0,
    created_at       INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS repositories (
    id               INTEGER PRIMARY KEY AUTOINCREMENT,
    name             TEXT NOT NULL,
    source_type      TEXT NOT NULL CHECK (source_type IN ('local', 'remote')),
    source_location  TEXT NOT NULL UNIQUE,
    cache_path       TEXT NOT NULL,
    clone_mode       TEXT NOT NULL DEFAULT 'full',
    default_branch   TEXT NOT NULL DEFAULT '',
    owner_name       TEXT NOT NULL DEFAULT '',
    owner_avatar_url TEXT NOT NULL DEFAULT '',
    has_token        INTEGER NOT NULL DEFAULT 0,
    last_synced_at   INTEGER,
    last_error       TEXT NOT NULL DEFAULT '',
    group_id         INTEGER REFERENCES repo_groups(id) ON DELETE SET NULL,
    sort_order       INTEGER NOT NULL DEFAULT 0,
    created_at       INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS branch_tips (
    repo_id          INTEGER NOT NULL REFERENCES repositories(id) ON DELETE CASCADE,
    branch_name      TEXT NOT NULL,
    head_sha         TEXT NOT NULL,
    PRIMARY KEY (repo_id, branch_name)
);

CREATE TABLE IF NOT EXISTS commits (
    repo_id           INTEGER NOT NULL REFERENCES repositories(id) ON DELETE CASCADE,
    sha               TEXT NOT NULL,
    author_name       TEXT NOT NULL,
    author_email      TEXT NOT NULL,
    author_email_norm TEXT NOT NULL,
    authored_at       INTEGER NOT NULL,
    author_offset_min INTEGER NOT NULL DEFAULT 0,
    first_parent_sha  TEXT NOT NULL DEFAULT '',
    subject           TEXT NOT NULL,
    parent_count      INTEGER NOT NULL,
    is_merge          INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (repo_id, sha)
);
CREATE INDEX IF NOT EXISTS idx_commits_repo_date ON commits(repo_id, authored_at);
CREATE INDEX IF NOT EXISTS idx_commits_email_norm ON commits(author_email_norm);

CREATE TABLE IF NOT EXISTS commit_files (
    id               INTEGER PRIMARY KEY AUTOINCREMENT,
    repo_id          INTEGER NOT NULL,
    commit_sha       TEXT NOT NULL,
    file_path        TEXT NOT NULL,
    extension        TEXT NOT NULL,
    additions        INTEGER NOT NULL DEFAULT 0,
    deletions        INTEGER NOT NULL DEFAULT 0,
    is_binary        INTEGER NOT NULL DEFAULT 0,
    FOREIGN KEY (repo_id, commit_sha) REFERENCES commits(repo_id, sha) ON DELETE CASCADE
);
CREATE INDEX IF NOT EXISTS idx_commit_files_lookup ON commit_files(repo_id, commit_sha);

CREATE TABLE IF NOT EXISTS branch_commits (
    repo_id          INTEGER NOT NULL REFERENCES repositories(id) ON DELETE CASCADE,
    branch_name      TEXT NOT NULL,
    commit_sha       TEXT NOT NULL,
    PRIMARY KEY (repo_id, branch_name, commit_sha)
);
CREATE INDEX IF NOT EXISTS idx_branch_commits_sha ON branch_commits(repo_id, commit_sha);

CREATE TABLE IF NOT EXISTS alias_groups (
    id               INTEGER PRIMARY KEY AUTOINCREMENT,
    canonical_name   TEXT NOT NULL,
    canonical_email  TEXT NOT NULL,
    avatar_color     TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS alias_members (
    id               INTEGER PRIMARY KEY AUTOINCREMENT,
    group_id         INTEGER NOT NULL REFERENCES alias_groups(id) ON DELETE CASCADE,
    match_email_norm TEXT NOT NULL UNIQUE,
    source           TEXT NOT NULL DEFAULT 'manual'
);

CREATE TABLE IF NOT EXISTS noise_rules (
    id               INTEGER PRIMARY KEY AUTOINCREMENT,
    pattern          TEXT NOT NULL UNIQUE,
    category         TEXT NOT NULL,
    enabled          INTEGER NOT NULL DEFAULT 1,
    is_preset        INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS workspaces (
    id               INTEGER PRIMARY KEY AUTOINCREMENT,
    name             TEXT NOT NULL UNIQUE,
    created_at       INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS workspace_repos (
    workspace_id     INTEGER NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    repo_id          INTEGER NOT NULL REFERENCES repositories(id) ON DELETE CASCADE,
    PRIMARY KEY (workspace_id, repo_id)
);

CREATE TABLE IF NOT EXISTS settings (
    key              TEXT PRIMARY KEY,
    value            TEXT NOT NULL
);

` + githubProfilesTableSQL + `

CREATE TABLE IF NOT EXISTS github_profile_repos (
    profile_id        INTEGER NOT NULL REFERENCES github_profiles(id) ON DELETE CASCADE,
    repo_name         TEXT NOT NULL,
    full_name         TEXT NOT NULL,
    description       TEXT NOT NULL DEFAULT '',
    language          TEXT NOT NULL DEFAULT '',
    stars             INTEGER NOT NULL DEFAULT 0,
    forks             INTEGER NOT NULL DEFAULT 0,
    open_issues       INTEGER NOT NULL DEFAULT 0,
    is_private        INTEGER NOT NULL DEFAULT 0,
    is_fork           INTEGER NOT NULL DEFAULT 0,
    clone_url         TEXT NOT NULL DEFAULT '',
    html_url          TEXT NOT NULL DEFAULT '',
    pushed_at         INTEGER,
    PRIMARY KEY (profile_id, full_name)
);

CREATE TABLE IF NOT EXISTS github_profile_activity (
    profile_id        INTEGER NOT NULL REFERENCES github_profiles(id) ON DELETE CASCADE,
    day_bucket        TEXT NOT NULL,
    commits           INTEGER NOT NULL DEFAULT 0,
    prs               INTEGER NOT NULL DEFAULT 0,
    issues            INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (profile_id, day_bucket)
);

CREATE TABLE IF NOT EXISTS unified_profiles (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    display_name TEXT NOT NULL,
    avatar_url   TEXT NOT NULL DEFAULT '',
    created_at   INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS unified_profile_members (
    unified_id INTEGER NOT NULL REFERENCES unified_profiles(id) ON DELETE CASCADE,
    profile_id INTEGER NOT NULL REFERENCES github_profiles(id) ON DELETE CASCADE,
    PRIMARY KEY (unified_id, profile_id)
);
`

const githubProfilesTableSQL = `CREATE TABLE IF NOT EXISTS github_profiles (
    id                INTEGER PRIMARY KEY AUTOINCREMENT,
    provider          TEXT NOT NULL DEFAULT 'github',
    base_url          TEXT NOT NULL DEFAULT '' COLLATE NOCASE,
    login             TEXT NOT NULL COLLATE NOCASE,
    display_name      TEXT NOT NULL DEFAULT '',
    avatar_url        TEXT NOT NULL DEFAULT '',
    bio               TEXT NOT NULL DEFAULT '',
    company           TEXT NOT NULL DEFAULT '',
    location          TEXT NOT NULL DEFAULT '',
    blog              TEXT NOT NULL DEFAULT '',
    html_url          TEXT NOT NULL DEFAULT '',
    public_repos      INTEGER NOT NULL DEFAULT 0,
    followers         INTEGER NOT NULL DEFAULT 0,
    following         INTEGER NOT NULL DEFAULT 0,
    github_created_at INTEGER,
    is_self           INTEGER NOT NULL DEFAULT 0,
    has_token         INTEGER NOT NULL DEFAULT 0,
    last_synced_at    INTEGER,
    last_error        TEXT NOT NULL DEFAULT '',
    created_at        INTEGER NOT NULL,
    UNIQUE(provider, base_url, login)
);`

var DefaultNoisePresets = []NoiseRule{
	{Pattern: "**/package-lock.json", Category: "lockfile", Enabled: true, IsPreset: true},
	{Pattern: "**/yarn.lock", Category: "lockfile", Enabled: true, IsPreset: true},
	{Pattern: "**/pnpm-lock.yaml", Category: "lockfile", Enabled: true, IsPreset: true},
	{Pattern: "**/go.sum", Category: "lockfile", Enabled: true, IsPreset: true},
	{Pattern: "**/Cargo.lock", Category: "lockfile", Enabled: true, IsPreset: true},
	{Pattern: "**/poetry.lock", Category: "lockfile", Enabled: true, IsPreset: true},
	{Pattern: "**/composer.lock", Category: "lockfile", Enabled: true, IsPreset: true},
	{Pattern: "**/Gemfile.lock", Category: "lockfile", Enabled: true, IsPreset: true},
	{Pattern: "vendor/**", Category: "build", Enabled: true, IsPreset: true},
	{Pattern: "**/node_modules/**", Category: "build", Enabled: true, IsPreset: true},
	{Pattern: "dist/**", Category: "build", Enabled: true, IsPreset: true},
	{Pattern: "build/**", Category: "build", Enabled: true, IsPreset: true},
	{Pattern: ".next/**", Category: "build", Enabled: true, IsPreset: true},
	{Pattern: "out/**", Category: "build", Enabled: true, IsPreset: true},
	{Pattern: "**/*.min.js", Category: "generated", Enabled: true, IsPreset: true},
	{Pattern: "**/*.min.css", Category: "generated", Enabled: true, IsPreset: true},
	{Pattern: "**/*.map", Category: "generated", Enabled: true, IsPreset: true},
	{Pattern: "**/*.pb.go", Category: "generated", Enabled: true, IsPreset: true},
	{Pattern: "**/*.generated.*", Category: "generated", Enabled: true, IsPreset: true},
}
