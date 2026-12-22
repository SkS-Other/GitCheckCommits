# Design: GitHub Profiles, Commit Activity & Multi-Profile Comparison

**Date:** 2026-12-23
**Status:** Design draft
**Scope:** Sub-project 3 of 4 (after Repository Groups & DnD and Author Aliases UX; before App Auto-Update via GitHub Releases)

## Goal

Let users track GitHub user profiles alongside repositories inside the sidebar, mark one profile as their own (`My Profile` / `ME`), inspect profile metadata, repositories, and commit activity directly in the main workspace without a separate modal, track any profile repo in one click, and **compare 2+ checked profiles side-by-side**.

## Architecture

- New Go package `internal/github` wrapping GitHub REST API v3 (public access without token; optional PAT stored in `internal/keyring` for private repos and 5,000 req/hr rate limit).
- Three new SQLite tables in `internal/store/migrations.go` caching profiles, their repositories, and aggregated daily activity events so views load instantaneously and work offline.
- Thin Wails bindings in `app.go` and typed wrappers in `frontend/src/api/client.ts`.
- New `PROFILES (N)` section in `Sidebar.tsx` with checkboxes (like `REPOSITORIES`), `ME` badge for self-profile, inline add form, and quick sync/remove.
- Two new main-area views switched via Zustand `viewMode` (`"dashboard" | "profile" | "compare-profiles"`):
  - `ProfileView.tsx` (1 selected profile): metadata, KPIs, commit activity chart, language bar, filterable repo list with one-click `Track` / `Open Dashboard`.
  - `ProfileCompareView.tsx` (2+ checked profiles): side-by-side KPI comparison cards/table + multi-series ECharts commit activity overlay + language comparison.

## Data Model (SQLite)

Added to `schemaSQL` in `internal/store/migrations.go`:

```sql
CREATE TABLE IF NOT EXISTS github_profiles (
    id                INTEGER PRIMARY KEY AUTOINCREMENT,
    login             TEXT NOT NULL UNIQUE COLLATE NOCASE,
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
    created_at        INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS github_profile_repos (
    profile_id   INTEGER NOT NULL REFERENCES github_profiles(id) ON DELETE CASCADE,
    repo_name    TEXT NOT NULL,
    full_name    TEXT NOT NULL,
    description  TEXT NOT NULL DEFAULT '',
    language     TEXT NOT NULL DEFAULT '',
    stars        INTEGER NOT NULL DEFAULT 0,
    forks        INTEGER NOT NULL DEFAULT 0,
    open_issues  INTEGER NOT NULL DEFAULT 0,
    is_private   INTEGER NOT NULL DEFAULT 0,
    is_fork      INTEGER NOT NULL DEFAULT 0,
    clone_url    TEXT NOT NULL DEFAULT '',
    html_url     TEXT NOT NULL DEFAULT '',
    pushed_at    INTEGER,
    PRIMARY KEY (profile_id, full_name)
);

CREATE TABLE IF NOT EXISTS github_profile_activity (
    profile_id  INTEGER NOT NULL REFERENCES github_profiles(id) ON DELETE CASCADE,
    day_bucket  TEXT NOT NULL,
    commits     INTEGER NOT NULL DEFAULT 0,
    prs         INTEGER NOT NULL DEFAULT 0,
    issues      INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (profile_id, day_bucket)
);
```

## GitHub API Client (`internal/github/client.go`)

- `ParseProfileLogin(input string) (string, error)` — accepts `username`, `@username`, or `https://github.com/username[/...]`; validates allowed GitHub login characters.
- `FetchProfile(ctx, login, token string) (ProfilePayload, error)` — fetches:
  1. `GET /users/{login}`
  2. `GET /users/{login}/repos?per_page=100&sort=updated`
  3. `GET /users/{login}/events/public?per_page=100` (aggregates `PushEvent` commit counts, `PullRequestEvent`, `IssuesEvent` into daily `YYYY-MM-DD` buckets)
- Supports custom `BaseURL` for `httptest.NewServer` unit tests.
- Returns clear error messages for HTTP 404 (user not found), 403/429 (rate limit exceeded — suggest adding a PAT), and 401 (invalid token).
- Tokens are stored in OS keyring under key `github-profile:<id>` (never in SQLite).

## Store & Wails API

Store methods in `internal/store/github_profiles.go` (keeps `store.go` focused):
- `ListGitHubProfiles(ctx) ([]GitHubProfile, error)` (`is_self DESC, login COLLATE NOCASE ASC`)
- `UpsertGitHubProfile(ctx, p GitHubProfile) (GitHubProfile, error)`
- `ReplaceGitHubProfileData(ctx, profileID int64, p GitHubProfile, repos []GitHubProfileRepo, activity []GitHubProfileActivity) error` (transactional replace)
- `UpdateGitHubProfileError(ctx, profileID int64, errMsg string) error`
- `GetGitHubProfileDetail(ctx, profileID int64) (GitHubProfileDetail, error)` — joins/matches `github_profile_repos` against local `repositories` to populate `trackedRepoId` and `localCommits` (exact count from `commits` table when tracked!).
- `SetSelfGitHubProfile(ctx, profileID int64) error` (single transaction: sets `is_self = 0` for all, `is_self = 1` for target)
- `DeleteGitHubProfile(ctx, profileID int64) error`

Wails bindings in `app.go`:
- `ListGitHubProfiles() ([]store.GitHubProfile, error)`
- `AddGitHubProfile(loginOrURL string, token string, isSelf bool) (store.GitHubProfile, error)` — parses login, inserts row, stores optional token in keyring, fetches & caches data immediately (if initial fetch fails, records `last_error` so user sees it and can retry).
- `SyncGitHubProfile(profileID int64) (store.GitHubProfileDetail, error)`
- `GetGitHubProfileDetail(profileID int64) (store.GitHubProfileDetail, error)`
- `SetSelfGitHubProfile(profileID int64) error`
- `RemoveGitHubProfile(profileID int64) error`

## Frontend State & UI

### Zustand (`frontend/src/store/useAppStore.ts`)
- `viewMode: "dashboard" | "profile" | "compare-profiles"` (default `"dashboard"`)
- `profiles: GitHubProfile[]`
- `selectedProfileIds: number[]`
- `profileDetails: Record<number, GitHubProfileDetail>`
- Actions:
  - `addGitHubProfile(loginOrUrl, token, isSelf)`
  - `syncGitHubProfile(id)`
  - `removeGitHubProfile(id)`
  - `setSelfGitHubProfile(id)`
  - `selectOnlyProfile(id)` → sets `selectedProfileIds: [id]`, `viewMode: "profile"`, loads detail if missing
  - `toggleProfileSelection(id)` → if 1 checked: `viewMode: "profile"`; if 2+ checked: `viewMode: "compare-profiles"`; if 0 checked: `viewMode: "dashboard"`
- Selecting a repo/group/workspace switches `viewMode` back to `"dashboard"`.

### Sidebar (`Sidebar.tsx`)
- New compact `PROFILES (N)` section below `REPOSITORIES`:
  - Header with `+` button opening inline form: `GitHub username or URL`, optional `PAT (optional)` password input, `My profile` checkbox, `Add` / `Cancel`.
  - Each profile row: checkbox (for multi-profile compare), small circular avatar, login + optional `ME` badge, hover Sync / Set Self / Remove buttons.
  - Clicking the profile body calls `selectOnlyProfile(p.id)`.

### Main Views (`frontend/src/components/profiles/`)
- `ProfileView.tsx`:
  - Header card: avatar, display name, `@login`, `ME` badge (or `Set as my profile` button), bio, company, location, blog link, external GitHub link, `Refresh`, `Remove`.
  - KPI row: `Public Repos`, `Total Stars`, `Followers / Following`, `Recent Commits (GitHub)`, `Local Tracked Commits` (sum across tracked repos).
  - Daily commit activity bar/line chart (`EChartBox`).
  - Language distribution bar & chips (derived from `repos`).
  - Filterable repository list (`All` / `Sources` / `Forks` / `Tracked` + search input): shows language dot, stars, forks, pushed date, and `Track` button (adds remote repo + triggers sync) or `Tracked ✓` button (jumps to repo dashboard).
- `ProfileCompareView.tsx`:
  - Header showing compared profiles (`@a vs @b ...`) with quick `Sync all` button.
  - Side-by-side comparison cards / table: avatar, `@login`, `ME` badge, Repos, Total Stars, Forks, Followers, Recent Commits, Local Commits, Top Language, and `View Profile` button.
  - Multi-series ECharts line/area chart overlaying daily commits across all selected profiles on a unified date axis.

## Error Handling

- Invalid username/URL fails fast before network call with clear error message.
- GitHub API 404 / rate-limit 403 / 401 errors are stored in `last_error` and displayed inline + via toast.
- Deleting a profile deletes its keyring token (best effort) and resets `viewMode` to `"dashboard"` if no profiles remain selected.

## Testing Strategy

- `internal/github/client_test.go`: `ParseProfileLogin` cases, `FetchProfile` against `httptest.NewServer` (profile, repos, `PushEvent` aggregation, 404, 403 rate limit).
- `internal/store/store_test.go`: CRUD, `ReplaceGitHubProfileData`, `SetSelfGitHubProfile` uniqueness, `GetGitHubProfileDetail` matching local `repositories` for `trackedRepoId` and `localCommits`, cascade delete.
- `frontend/src/components/profiles/ProfileView.test.tsx`: renders single profile metadata/repos/KPIs, `Track` button calls `addRemoteRepo`, `Set as my profile` calls `setSelfGitHubProfile`.
- `frontend/src/components/profiles/ProfileCompareView.test.tsx`: renders side-by-side stats for 2+ profiles and clicking `View Profile` switches to single profile.
- `frontend/src/components/sidebar/Sidebar.test.tsx`: adding profile, checking 2 profiles switches to `"compare-profiles"`.
