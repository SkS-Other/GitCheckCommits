# Design: Repository Groups & Drag-and-Drop in Sidebar

**Date:** 2026-12-23
**Status:** Approved by user (design)
**Scope:** Sub-project 1 of 4 (followed by Author Aliases UX improvements, GitHub Profile stats, and App Auto-Update via GitHub Releases)

## Goal

Allow users to organize repositories into collapsible, reorderable tree groups inside the `REPOSITORIES` sidebar section and reorder both repositories and groups via drag-and-drop, persisted in SQLite.

## Decisions

- **Groups are dedicated tree folders** (1 repository belongs to at most 1 group; ungrouped repositories remain in the "Ungrouped" section).
- **Existing `workspaces` table and UI chips remain intact** for backward compatibility; they are not altered by this feature.
- **Native HTML5 Drag & Drop** is used on the frontend — no new npm dependencies.
- **Colors & Auto-group by owner** are included as lightweight optional conveniences (`color` field on `repo_groups` and `AutoGroupReposByOwner`).

## Data Model (SQLite)

### New table: `repo_groups`

Added to `schemaSQL` in `internal/store/migrations.go`:

```sql
CREATE TABLE IF NOT EXISTS repo_groups (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    name        TEXT NOT NULL UNIQUE,
    color       TEXT NOT NULL DEFAULT '',
    collapsed   INTEGER NOT NULL DEFAULT 0,
    sort_order  INTEGER NOT NULL DEFAULT 0,
    created_at  INTEGER NOT NULL
);
```

### New columns on `repositories`

Added both to `schemaSQL` (for fresh DBs) and via `migrateColumns` in `internal/store/store.go` (for existing DBs):

- `group_id INTEGER REFERENCES repo_groups(id) ON DELETE SET NULL`
- `sort_order INTEGER NOT NULL DEFAULT 0`

Deleting a group sets `group_id = NULL` on its repositories rather than deleting them.

### Ordering

- `ListRepoGroups`: `ORDER BY sort_order ASC, name COLLATE NOCASE ASC`
- `ListRepos`: `ORDER BY sort_order ASC, name COLLATE NOCASE ASC`

## Backend API

### Store (`internal/store/models.go` & `internal/store/store.go`)

```go
type RepoGroup struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Color     string `json:"color"`
	Collapsed bool   `json:"collapsed"`
	SortOrder int    `json:"sortOrder"`
	CreatedAt int64  `json:"createdAt"`
}
```

`Repository` gains:

```go
	GroupID   *int64 `json:"groupId"`
	SortOrder int    `json:"sortOrder"`
```

Methods:
- `ListRepoGroups(ctx) ([]RepoGroup, error)`
- `CreateRepoGroup(ctx, name, color string) (RepoGroup, error)` — trims name, rejects empty names, assigns `sort_order = MAX(sort_order) + 1`.
- `UpdateRepoGroup(ctx, id int64, name, color string, collapsed bool) error` — trims name, rejects empty names.
- `DeleteRepoGroup(ctx, id int64) error` — deletes group; SQLite `ON DELETE SET NULL` ungroups member repos.
- `ReorderRepoGroups(ctx, groupIDs []int64) error` — updates `sort_order` sequentially inside a single transaction.
- `MoveRepos(ctx, groupID *int64, orderedRepoIDs []int64) error` — inside a single transaction, validates target `groupID` (if non-nil) and updates `group_id` and `sort_order` for each repo in `orderedRepoIDs`.
- `AutoGroupReposByOwner(ctx) (int, error)` — creates groups for distinct non-empty `owner_name` values among ungrouped repos (reusing existing groups matching by case-insensitive name), assigns matching ungrouped repos, and returns count of grouped repos.

### Wails Bindings (`app.go`)

Expose thin methods matching the existing `app.go` style:
- `ListRepoGroups() ([]store.RepoGroup, error)`
- `CreateRepoGroup(name string, color string) (store.RepoGroup, error)`
- `UpdateRepoGroup(id int64, name string, color string, collapsed bool) error`
- `DeleteRepoGroup(id int64) error`
- `ReorderRepoGroups(groupIDs []int64) error`
- `MoveRepos(groupID *int64, orderedRepoIDs []int64) error`
- `AutoGroupReposByOwner() (int, error)`

All methods also have corresponding wrappers in `frontend/src/api/client.ts` and types in `frontend/src/api/types.ts`.

## Frontend Architecture

### State (`frontend/src/store/useAppStore.ts`)

- Add `repoGroups: RepoGroup[]` loaded in `loadInitial` and `refreshRepos`.
- Actions with optimistic UI updates and rollback + toast on error:
  - `createRepoGroup(name: string, color?: string)`
  - `updateRepoGroup(id: number, patch: { name?: string; color?: string; collapsed?: boolean })`
  - `deleteRepoGroup(id: number)`
  - `reorderRepoGroups(groupIds: number[])`
  - `moveRepos(groupId: number | null, orderedRepoIds: number[])`
  - `toggleGroupSelection(groupId: number)` — checks all repos in the group if not all are selected; otherwise unchecks them all.
  - `autoGroupReposByOwner()`

### UI (`frontend/src/components/sidebar/Sidebar.tsx`)

- **Section header** `REPOSITORIES (N)` keeps `Sync` (when selected) and adds:
  - `FolderPlus` button to open an inline "New group name" form right below the header (if 2+ repos are currently selected, offers to include selected repos immediately).
  - Compact `Wand2` / auto-group icon button (shown when ungrouped repos with `ownerName` exist) that triggers `autoGroupReposByOwner`.
- **Group header row**:
  - Draggable (for group reordering via `application/x-gcc-group` drag type).
  - Chevron toggle (collapse/expand, persisted via `updateRepoGroup`).
  - Group checkbox with `indeterminate` state when some (but not all) member repos are selected.
  - Optional small colored dot if `color` is set.
  - Group name (truncated) + count badge `(M)`.
  - Hover actions: Sync group, Rename inline, Delete group.
- **Repository row**:
  - Draggable (`application/x-gcc-repo` drag type) with subtle grab cursor and visual drag state.
  - Existing checkbox, `RepoOwnerIcon`, name, subtitle, hover Sync/Cancel/Remove, inline error/token form unchanged.
- **Drop indicators**:
  - Dragging a repo over another repo shows a thin `#58a6ff` insertion line (top or bottom half based on pointer Y).
  - Dragging a repo over a group header or group body highlights the group border with `#58a6ff`.
  - Dragging a repo over the "Ungrouped" section header/area moves it out of its group (`groupId = null`).
  - Dragging a group over another group shows a `#58a6ff` insertion line above/below that group.

## Error Handling

- Empty group names are rejected on both frontend (disabled Save / inline check) and backend (`errors.New`).
- Duplicate group names return SQLite `UNIQUE` error mapped to a readable error string shown via toast.
- Failed `moveRepos` or `reorderRepoGroups` calls revert optimistic state to the snapshot before the action and show a toast.
- Deleting a group while one of its repos is selected keeps the repo in the DB and in `selectedRepoIds` (it moves to Ungrouped).

## Testing Strategy

- **Go (`internal/store/store_test.go`)**:
  - Migration adds `group_id` and `sort_order` to existing `repositories` table without losing rows.
  - Full CRUD for `repo_groups` (create, rename, color, collapse toggle, delete ungroups repos via `ON DELETE SET NULL`).
  - `ReorderRepoGroups` and `MoveRepos` persist exact ordering across `ListRepoGroups` / `ListRepos`.
  - `AutoGroupReposByOwner` groups ungrouped repos and reuses existing matching groups.
  - Duplicate/empty name validation.
- **Frontend (`frontend/src/components/sidebar/Sidebar.test.tsx`, `useAppStore.test.ts`)**:
  - Rendering grouped and ungrouped repos, group count, collapse toggle persistence.
  - Group checkbox selects all / deselects all / shows indeterminate state.
  - Creating, renaming, and deleting a group.
  - HTML5 drag-and-drop: reordering repos within a group, moving a repo into another group, moving a repo to ungrouped, reordering groups.
  - Optimistic rollback + toast when `moveRepos` rejects.
