# Repository Groups & Drag-and-Drop Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add persistent, collapsible, reorderable repository groups and HTML5 drag-and-drop reordering/moving of repositories and groups inside the `REPOSITORIES` sidebar section.

**Architecture:** Extend SQLite schema with a `repo_groups` table and `group_id` / `sort_order` columns on `repositories` (with safe migration in `migrateColumns`), expose thin CRUD/reorder/move/auto-group methods through `internal/store` and `app.go` Wails bindings, and add optimistic Zustand state plus native HTML5 drag-and-drop UI in `Sidebar.tsx`.

**Tech Stack:** Go, SQLite (`modernc.org/sqlite`), Wails v2, React 19, TypeScript, Zustand, Tailwind CSS v4, Vitest + React Testing Library.

**Spec:** [docs/superpowers/specs/2026-12-23-repo-groups-dnd-design.md](../specs/2026-12-23-repo-groups-dnd-design.md)

## Global Constraints

- 1 repository belongs to at most 1 group (`group_id` nullable FK with `ON DELETE SET NULL`).
- Existing `workspaces` table and UI chips must remain intact and unaffected.
- Use native HTML5 Drag & Drop — do not add new npm dependencies.
- Persist `collapsed` and `sort_order` in SQLite.
- Reject empty group names on both frontend and backend; revert optimistic drag-and-drop updates and display toast on backend error.

---

### Task 1: Store Schema, Models, Migration, and Repository Group Methods

**Files:**
- Modify: `internal/store/models.go`
- Modify: `internal/store/migrations.go`
- Modify: `internal/store/store.go`
- Test: `internal/store/store_test.go`

**Interfaces:**
- Produces:
  - `type RepoGroup struct { ID int64; Name string; Color string; Collapsed bool; SortOrder int; CreatedAt int64 }`
  - `Repository.GroupID *int64` (`json:"groupId"`), `Repository.SortOrder int` (`json:"sortOrder"`)
  - `(s *Store) ListRepoGroups(ctx context.Context) ([]RepoGroup, error)`
  - `(s *Store) CreateRepoGroup(ctx context.Context, name, color string) (RepoGroup, error)`
  - `(s *Store) UpdateRepoGroup(ctx context.Context, id int64, name, color string, collapsed bool) error`
  - `(s *Store) DeleteRepoGroup(ctx context.Context, id int64) error`
  - `(s *Store) ReorderRepoGroups(ctx context.Context, groupIDs []int64) error`
  - `(s *Store) MoveRepos(ctx context.Context, groupID *int64, orderedRepoIDs []int64) error`
  - `(s *Store) AutoGroupReposByOwner(ctx context.Context) (int, error)`

- [ ] **Step 1: Write the failing store tests in `internal/store/store_test.go`**

Append to `internal/store/store_test.go`:

```go
func TestRepoGroupsCRUDReorderAndMove(t *testing.T) {
	ctx := context.Background()
	st := openTestStore(t)

	if _, err := st.CreateRepoGroup(ctx, "   ", ""); err == nil {
		t.Fatalf("expected error for empty group name")
	}

	g1, err := st.CreateRepoGroup(ctx, "Alpha", "#58a6ff")
	if err != nil || g1.ID == 0 || g1.SortOrder != 0 {
		t.Fatalf("CreateRepoGroup g1 failed: %+v err=%v", g1, err)
	}
	g2, err := st.CreateRepoGroup(ctx, "Beta", "")
	if err != nil || g2.ID == 0 || g2.SortOrder != 1 {
		t.Fatalf("CreateRepoGroup g2 failed: %+v err=%v", g2, err)
	}
	if _, err := st.CreateRepoGroup(ctx, "Alpha", ""); err == nil {
		t.Fatalf("expected duplicate group name error")
	}

	if err := st.UpdateRepoGroup(ctx, g1.ID, "Alpha Renamed", "#3fb950", true); err != nil {
		t.Fatalf("UpdateRepoGroup failed: %v", err)
	}
	if err := st.ReorderRepoGroups(ctx, []int64{g2.ID, g1.ID}); err != nil {
		t.Fatalf("ReorderRepoGroups failed: %v", err)
	}

	groups, err := st.ListRepoGroups(ctx)
	if err != nil || len(groups) != 2 {
		t.Fatalf("ListRepoGroups failed: %+v err=%v", groups, err)
	}
	if groups[0].ID != g2.ID || groups[1].ID != g1.ID || groups[1].Name != "Alpha Renamed" || !groups[1].Collapsed || groups[1].Color != "#3fb950" {
		t.Fatalf("unexpected groups state: %+v", groups)
	}

	r1, err := st.CreateRepo(ctx, Repository{Name: "r-one", SourceType: "local", SourceLocation: "/tmp/r1", CachePath: "/tmp/r1", OwnerName: "OrgA"})
	if err != nil {
		t.Fatalf("CreateRepo r1 failed: %v", err)
	}
	r2, err := st.CreateRepo(ctx, Repository{Name: "r-two", SourceType: "local", SourceLocation: "/tmp/r2", CachePath: "/tmp/r2", OwnerName: "OrgB"})
	if err != nil {
		t.Fatalf("CreateRepo r2 failed: %v", err)
	}

	if err := st.MoveRepos(ctx, &g1.ID, []int64{r2.ID, r1.ID}); err != nil {
		t.Fatalf("MoveRepos into g1 failed: %v", err)
	}
	repos, err := st.ListRepos(ctx)
	if err != nil || len(repos) != 2 {
		t.Fatalf("ListRepos failed: %+v err=%v", repos, err)
	}
	if repos[0].ID != r2.ID || repos[0].GroupID == nil || *repos[0].GroupID != g1.ID || repos[1].ID != r1.ID {
		t.Fatalf("unexpected repos order/group: %+v", repos)
	}

	// Delete group -> repos stay, groupId becomes nil
	if err := st.DeleteRepoGroup(ctx, g1.ID); err != nil {
		t.Fatalf("DeleteRepoGroup failed: %v", err)
	}
	repos, err = st.ListRepos(ctx)
	if err != nil || len(repos) != 2 {
		t.Fatalf("expected repos preserved after group delete, got %+v err=%v", repos, err)
	}
	if repos[0].GroupID != nil || repos[1].GroupID != nil {
		t.Fatalf("expected nil GroupID after group delete, got %+v", repos)
	}
}

func TestAutoGroupReposByOwner(t *testing.T) {
	ctx := context.Background()
	st := openTestStore(t)

	_, err := st.CreateRepo(ctx, Repository{Name: "a", SourceType: "local", SourceLocation: "/tmp/a", CachePath: "/tmp/a", OwnerName: "TeamX"})
	if err != nil {
		t.Fatalf("CreateRepo a failed: %v", err)
	}
	_, err = st.CreateRepo(ctx, Repository{Name: "b", SourceType: "local", SourceLocation: "/tmp/b", CachePath: "/tmp/b", OwnerName: "teamx"})
	if err != nil {
		t.Fatalf("CreateRepo b failed: %v", err)
	}
	_, err = st.CreateRepo(ctx, Repository{Name: "c", SourceType: "local", SourceLocation: "/tmp/c", CachePath: "/tmp/c", OwnerName: ""})
	if err != nil {
		t.Fatalf("CreateRepo c failed: %v", err)
	}

	moved, err := st.AutoGroupReposByOwner(ctx)
	if err != nil || moved != 2 {
		t.Fatalf("expected 2 repos auto-grouped, got %d err=%v", moved, err)
	}
	groups, err := st.ListRepoGroups(ctx)
	if err != nil || len(groups) != 1 || groups[0].Name != "TeamX" {
		t.Fatalf("expected 1 group TeamX, got %+v err=%v", groups, err)
	}
	repos, err := st.ListRepos(ctx)
	if err != nil {
		t.Fatalf("ListRepos failed: %v", err)
	}
	for _, r := range repos {
		if r.Name == "c" && r.GroupID != nil {
			t.Fatalf("expected repo c to stay ungrouped")
		}
		if (r.Name == "a" || r.Name == "b") && (r.GroupID == nil || *r.GroupID != groups[0].ID) {
			t.Fatalf("expected repo %s in TeamX group, got %+v", r.Name, r)
		}
	}
}
```

- [ ] **Step 2: Run store tests to verify they fail**

Run: `go test ./internal/store -run "TestRepoGroups|TestAutoGroupReposByOwner" -v`
Expected: FAIL (undefined types/methods).

- [ ] **Step 3: Update `internal/store/models.go`, `internal/store/migrations.go`, and `internal/store/store.go`**

In `internal/store/models.go`, add `GroupID *int64` and `SortOrder int` to `Repository` and add `RepoGroup`:

```go
type Repository struct {
	ID             int64  `json:"id"`
	Name           string `json:"name"`
	SourceType     string `json:"sourceType"` // "local" | "remote"
	SourceLocation string `json:"sourceLocation"`
	CachePath      string `json:"cachePath"`
	DefaultBranch  string `json:"defaultBranch"`
	OwnerName      string `json:"ownerName"`
	OwnerAvatarURL string `json:"ownerAvatarUrl"`
	HasToken       bool   `json:"hasToken"`
	LastSyncedAt   *int64 `json:"lastSyncedAt"`
	LastError      string `json:"lastError"`
	CreatedAt      int64  `json:"createdAt"`
	GroupID        *int64 `json:"groupId"`
	SortOrder      int    `json:"sortOrder"`
}

type RepoGroup struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Color     string `json:"color"`
	Collapsed bool   `json:"collapsed"`
	SortOrder int    `json:"sortOrder"`
	CreatedAt int64  `json:"createdAt"`
}
```

In `internal/store/migrations.go`, add `repo_groups` table before `repositories` (or with FK safe creation — SQLite allows forward FK references) and add `group_id` and `sort_order` to `repositories`:

```sql
CREATE TABLE IF NOT EXISTS repo_groups (
    id               INTEGER PRIMARY KEY AUTOINCREMENT,
    name             TEXT NOT NULL UNIQUE,
    color            TEXT NOT NULL DEFAULT '',
    collapsed        INTEGER NOT NULL DEFAULT 0,
    sort_order       INTEGER NOT NULL DEFAULT 0,
    created_at       INTEGER NOT NULL
);
```

and inside `repositories`:

```sql
    group_id         INTEGER REFERENCES repo_groups(id) ON DELETE SET NULL,
    sort_order       INTEGER NOT NULL DEFAULT 0
```

In `internal/store/store.go`:
1. In `migrateColumns`, add:
```go
	if !existing["group_id"] {
		if _, err := s.db.ExecContext(ctx, `ALTER TABLE repositories ADD COLUMN group_id INTEGER REFERENCES repo_groups(id) ON DELETE SET NULL`); err != nil {
			return err
		}
	}
	if !existing["sort_order"] {
		if _, err := s.db.ExecContext(ctx, `ALTER TABLE repositories ADD COLUMN sort_order INTEGER NOT NULL DEFAULT 0`); err != nil {
			return err
		}
	}
```
2. Update `CreateRepo` to insert `group_id, sort_order`, update `GetRepo` and `ListRepos` to select `group_id, sort_order`, update `ListRepos` ordering to `ORDER BY sort_order ASC, name COLLATE NOCASE ASC`, and update `scanRepo` to scan `sql.NullInt64` for `group_id` and `int` for `sort_order`.
3. Add `ListRepoGroups`, `CreateRepoGroup`, `UpdateRepoGroup`, `DeleteRepoGroup`, `ReorderRepoGroups`, `MoveRepos`, and `AutoGroupReposByOwner`.

- [ ] **Step 4: Run store tests to verify they pass**

Run: `go test ./internal/store -v`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/store/models.go internal/store/migrations.go internal/store/store.go internal/store/store_test.go
git commit -m "feat(store): add repo_groups table, sort_order, and group management methods"
```

---

### Task 2: Expose Wails Bindings in `app.go` and Frontend API Client

**Files:**
- Modify: `app.go`
- Modify: `frontend/src/api/types.ts`
- Modify: `frontend/src/api/client.ts`

**Interfaces:**
- Consumes: `store.RepoGroup` and the 7 store methods from Task 1.
- Produces:
  - Go methods on `*App`: `ListRepoGroups`, `CreateRepoGroup`, `UpdateRepoGroup`, `DeleteRepoGroup`, `ReorderRepoGroups`, `MoveRepos`, `AutoGroupReposByOwner`.
  - TS types: `RepoGroup`, `Repository.groupId: number | null`, `Repository.sortOrder: number`.
  - TS `api` methods: `listRepoGroups`, `createRepoGroup`, `updateRepoGroup`, `deleteRepoGroup`, `reorderRepoGroups`, `moveRepos`, `autoGroupReposByOwner`.

- [ ] **Step 1: Add methods to `app.go`**

Add right after `DeleteWorkspace`:

```go
func (a *App) ListRepoGroups() ([]store.RepoGroup, error) {
	return a.store.ListRepoGroups(a.ctx)
}

func (a *App) CreateRepoGroup(name string, color string) (store.RepoGroup, error) {
	return a.store.CreateRepoGroup(a.ctx, name, color)
}

func (a *App) UpdateRepoGroup(id int64, name string, color string, collapsed bool) error {
	return a.store.UpdateRepoGroup(a.ctx, id, name, color, collapsed)
}

func (a *App) DeleteRepoGroup(id int64) error {
	return a.store.DeleteRepoGroup(a.ctx, id)
}

func (a *App) ReorderRepoGroups(groupIDs []int64) error {
	return a.store.ReorderRepoGroups(a.ctx, groupIDs)
}

func (a *App) MoveRepos(groupID *int64, orderedRepoIDs []int64) error {
	return a.store.MoveRepos(a.ctx, groupID, orderedRepoIDs)
}

func (a *App) AutoGroupReposByOwner() (int, error) {
	return a.store.AutoGroupReposByOwner(a.ctx)
}
```

- [ ] **Step 2: Update `frontend/src/api/types.ts` and `frontend/src/api/client.ts`**

Add `groupId?: number | null;` and `sortOrder?: number;` on `Repository` (optional so existing test fixtures don't break) and add:

```ts
export interface RepoGroup {
  id: number;
  name: string;
  color: string;
  collapsed: boolean;
  sortOrder: number;
  createdAt: number;
}
```

Add to `api` in `frontend/src/api/client.ts`:

```ts
  listRepoGroups: () => b.ListRepoGroups() as Promise<RepoGroup[]>,
  createRepoGroup: (name: string, color: string) => b.CreateRepoGroup(name, color) as Promise<RepoGroup>,
  updateRepoGroup: (id: number, name: string, color: string, collapsed: boolean) =>
    b.UpdateRepoGroup(id, name, color, collapsed) as Promise<void>,
  deleteRepoGroup: (id: number) => b.DeleteRepoGroup(id) as Promise<void>,
  reorderRepoGroups: (groupIds: number[]) => b.ReorderRepoGroups(groupIds) as Promise<void>,
  moveRepos: (groupId: number | null, orderedRepoIds: number[]) =>
    b.MoveRepos(groupId, orderedRepoIds) as Promise<void>,
  autoGroupReposByOwner: () => b.AutoGroupReposByOwner() as Promise<number>,
```

- [ ] **Step 3: Verify Go compilation and TypeScript typecheck**

Run: `go test ./... ; cd frontend ; npx tsc --noEmit`
Expected: PASS.

- [ ] **Step 4: Commit**

```bash
git add app.go frontend/src/api/types.ts frontend/src/api/client.ts
git commit -m "feat: expose repository group API bindings to frontend"
```

---

### Task 3: Zustand Store Actions with Optimistic Updates & Rollback

**Files:**
- Modify: `frontend/src/store/useAppStore.ts`
- Test: `frontend/src/store/useAppStore.test.ts`

**Interfaces:**
- Consumes: `api.listRepoGroups`, `createRepoGroup`, `updateRepoGroup`, `deleteRepoGroup`, `reorderRepoGroups`, `moveRepos`, `autoGroupReposByOwner`.
- Produces on `useAppStore`:
  - `repoGroups: RepoGroup[]`
  - `createRepoGroup(name: string, color?: string, memberRepoIds?: number[]): Promise<RepoGroup | null>`
  - `updateRepoGroup(id: number, patch: { name?: string; color?: string; collapsed?: boolean }): Promise<void>`
  - `deleteRepoGroup(id: number): Promise<void>`
  - `reorderRepoGroups(groupIds: number[]): Promise<void>`
  - `moveRepos(groupId: number | null, orderedRepoIds: number[]): Promise<void>`
  - `toggleGroupSelection(groupId: number): void`
  - `autoGroupReposByOwner(): Promise<void>`

- [ ] **Step 1: Write failing tests in `frontend/src/store/useAppStore.test.ts`**

Add tests covering:
- `toggleGroupSelection` selects all repos in a group when partial/none selected, and deselects them all when all are selected.
- `moveRepos` optimistically updates `repos` (`groupId` and `sortOrder`) and rolls back + sets `toast` when `api.moveRepos` rejects.
- `reorderRepoGroups` optimistically reorders `repoGroups` and rolls back + sets `toast` when `api.reorderRepoGroups` rejects.

- [ ] **Step 2: Run Vitest to verify tests fail**

Run: `cd frontend ; npx vitest run src/store/useAppStore.test.ts`
Expected: FAIL.

- [ ] **Step 3: Implement `repoGroups` and actions in `frontend/src/store/useAppStore.ts`**

- Load `repoGroups` in `loadInitial()` and `refreshRepos()` via `api.listRepoGroups()`.
- Implement optimistic updates with snapshot rollback + `set({ toast: String(err) })` on failure for `updateRepoGroup`, `reorderRepoGroups`, and `moveRepos`.
- Implement `createRepoGroup(name, color = "", memberRepoIds = [])`: calls `api.createRepoGroup`, if `memberRepoIds.length > 0` calls `api.moveRepos(created.id, memberRepoIds)`, then refreshes repos.
- Implement `deleteRepoGroup(id)`: calls `api.deleteRepoGroup(id)`, clears `groupId` on affected repos in state, keeps `selectedRepoIds` intact, refreshes repos.
- Implement `toggleGroupSelection(groupId)`: checks whether every repo with `groupId === groupId` is in `selectedRepoIds`; toggles accordingly, updates branches and dashboard.
- Implement `autoGroupReposByOwner()`: calls `api.autoGroupReposByOwner()`, refreshes repos, shows toast with count if `> 0`.

- [ ] **Step 4: Run Vitest to verify tests pass**

Run: `cd frontend ; npx vitest run src/store/useAppStore.test.ts`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add frontend/src/store/useAppStore.ts frontend/src/store/useAppStore.test.ts
git commit -m "feat(store): add repoGroups state and optimistic DnD actions"
```

---

### Task 4: Sidebar Tree Groups UI & HTML5 Drag-and-Drop

**Files:**
- Modify: `frontend/src/components/sidebar/Sidebar.tsx`
- Test: `frontend/src/components/sidebar/Sidebar.test.tsx`

**Interfaces:**
- Consumes: `repoGroups`, `createRepoGroup`, `updateRepoGroup`, `deleteRepoGroup`, `reorderRepoGroups`, `moveRepos`, `toggleGroupSelection`, `autoGroupReposByOwner` from `useAppStore`.
- Produces: Complete collapsible tree-grouped `REPOSITORIES` list with HTML5 drag-and-drop for both repos and groups.

- [ ] **Step 1: Add Sidebar tests in `frontend/src/components/sidebar/Sidebar.test.tsx`**

Update the `api` mock to include the new group methods and add tests for:
- Renders groups and ungrouped repos, displays group repo counts, toggles collapse via `updateRepoGroup`.
- Group checkbox shows `indeterminate = true` when partially selected and toggles all members on click.
- Creating a new group from the inline form in the `REPOSITORIES` header calls `createRepoGroup`.
- Renaming and deleting a group call `updateRepoGroup` and `deleteRepoGroup`.
- Dragging a repo onto a group header calls `moveRepos` with the target `groupId`.
- Dragging a repo onto the `Ungrouped` section calls `moveRepos` with `null`.
- Dragging a group header onto another group header calls `reorderRepoGroups`.

- [ ] **Step 2: Run Vitest to verify tests fail**

Run: `cd frontend ; npx vitest run src/components/sidebar/Sidebar.test.tsx`
Expected: FAIL.

- [ ] **Step 3: Implement grouped tree & drag-and-drop in `frontend/src/components/sidebar/Sidebar.tsx`**

- Add inline "New group" button (`FolderPlus`) and optional `Auto-group by owner` button (`Wand2`) in the `REPOSITORIES` header.
- Render each `RepoGroup` as a collapsible section with:
  - draggable group header (`data-testid="group-header-${g.id}"`, MIME `application/x-gcc-group`),
  - chevron toggle calling `updateRepoGroup(g.id, { collapsed: !g.collapsed })`,
  - group checkbox with `indeterminate` ref sync calling `toggleGroupSelection(g.id)`,
  - optional color dot if `g.color`,
  - inline rename mode (`Pencil`), Sync group (`RefreshCw`), Delete group (`Trash2`),
  - visual `#58a6ff` border highlight when dragging a repo over the group, and top/bottom `#58a6ff` insertion line when dragging a group over it.
- Render each repository row (`data-testid="repo-row-${r.id}"`, draggable, MIME `application/x-gcc-repo`) with subtle drag opacity and top/bottom `#58a6ff` insertion line when dragging another repo over it.
- Render `Ungrouped` section below groups (also acts as a drop target calling `moveRepos(null, ...)`).
- Keep all existing repo row features intact: checkbox, `RepoOwnerIcon`, name, subtitle, Sync/Cancel/Remove buttons, and inline PAT recovery form.
- Note: also keep `workspaces` chips untouched.

- [ ] **Step 4: Run full verification (Go tests, frontend tests, TypeScript check, Vite build)**

Run: `go test ./... ; cd frontend ; npx tsc --noEmit ; npx vitest run ; npm run build`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add frontend/src/components/sidebar/Sidebar.tsx frontend/src/components/sidebar/Sidebar.test.tsx
git commit -m "feat(sidebar): add collapsible repository groups and drag-and-drop reordering"
```

---

## Self-Review Check

- **Spec coverage:** Schema/migration (Task 1), Go store methods & validation (Task 1), Wails bindings & TS client (Task 2), Zustand optimistic state & rollback (Task 3), Sidebar UI, checkboxes, inline create/rename/delete, auto-group, HTML5 DnD (Task 4).
- **No placeholders:** All signatures, table columns, and test cases are specified.
- **Type consistency:** `RepoGroup` fields (`id`, `name`, `color`, `collapsed`, `sortOrder`, `createdAt`) and method names match across Go, TS API, Zustand store, and Sidebar UI.
