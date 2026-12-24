package store

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/krl76/GitCheckCommits/internal/gitlog"
)

func openTestStore(t *testing.T) *Store {
	t.Helper()
	st, err := Open("file:" + t.Name() + "?mode=memory&cache=shared")
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return st
}

func TestStoreReposCommitsBranchesAndPrune(t *testing.T) {
	ctx := context.Background()
	st := openTestStore(t)

	// Default noise rules must be seeded automatically
	rules, err := st.ListNoiseRules(ctx)
	if err != nil || len(rules) < 10 {
		t.Fatalf("expected default noise presets seeded, got len=%d err=%v", len(rules), err)
	}

	repo, err := st.CreateRepo(ctx, Repository{
		Name:           "demo",
		SourceType:     "local",
		SourceLocation: "/tmp/demo",
		CachePath:      "/tmp/demo",
		DefaultBranch:  "main",
	})
	if err != nil || repo.ID == 0 {
		t.Fatalf("CreateRepo failed: %v", err)
	}

	commits := []gitlog.ParsedCommit{
		{
			SHA: "aaa111", AuthorName: "Alice", AuthorEmail: "Alice@Example.com",
			AuthoredAt: 1700000000, Subject: "init", ParentCount: 0, IsMerge: false,
			Files: []gitlog.ParsedFile{{Path: "main.go", Extension: ".go", Additions: 10, Deletions: 0}},
		},
		{
			SHA: "bbb222", AuthorName: "Bob", AuthorEmail: "bob@example.com",
			AuthoredAt: 1700086400, Subject: "merge", ParentCount: 2, IsMerge: true,
			Files: []gitlog.ParsedFile{{Path: "package-lock.json", Extension: ".json", Additions: 500, Deletions: 0}},
		},
	}
	if err := st.UpsertCommitsBatch(ctx, repo.ID, commits); err != nil {
		t.Fatalf("UpsertCommitsBatch failed: %v", err)
	}
	if err := st.ReplaceBranchCommits(ctx, repo.ID, "main", "bbb222", []string{"aaa111", "bbb222"}); err != nil {
		t.Fatalf("ReplaceBranchCommits failed: %v", err)
	}

	// Exclude merges => only aaa111
	rows, err := st.QueryCommitsWithFiles(ctx, []int64{repo.ID}, "default", "", true, nil, nil)
	if err != nil || len(rows) != 1 || rows[0].SHA != "aaa111" {
		t.Fatalf("expected 1 non-merge commit, got %+v err=%v", rows, err)
	}
	if len(rows[0].Files) != 1 || rows[0].Files[0].Additions != 10 {
		t.Fatalf("expected commit files attached, got %+v", rows[0].Files)
	}

	// Prune orphan after branch rewrite dropping bbb222
	if err := st.ReplaceBranchCommits(ctx, repo.ID, "main", "aaa111", []string{"aaa111"}); err != nil {
		t.Fatalf("ReplaceBranchCommits rewrite failed: %v", err)
	}
	if err := st.PruneOrphanCommits(ctx, repo.ID); err != nil {
		t.Fatalf("PruneOrphanCommits failed: %v", err)
	}
	allRows, err := st.QueryCommitsWithFiles(ctx, []int64{repo.ID}, "all", "", false, nil, nil)
	if err != nil || len(allRows) != 1 {
		t.Fatalf("expected orphan bbb222 pruned, got %d commits", len(allRows))
	}
}

func TestStoreWorkspacesAndAliases(t *testing.T) {
	ctx := context.Background()
	st := openTestStore(t)

	r1, _ := st.CreateRepo(ctx, Repository{Name: "r1", SourceType: "local", SourceLocation: "/r1", CachePath: "/r1", DefaultBranch: "main"})
	r2, _ := st.CreateRepo(ctx, Repository{Name: "r2", SourceType: "local", SourceLocation: "/r2", CachePath: "/r2", DefaultBranch: "main"})

	ws, err := st.SaveWorkspace(ctx, Workspace{Name: "Backend", RepoIDs: []int64{r1.ID, r2.ID}})
	if err != nil || len(ws.RepoIDs) != 2 {
		t.Fatalf("SaveWorkspace failed: %+v err=%v", ws, err)
	}
	list, err := st.ListWorkspaces(ctx)
	if err != nil || len(list) != 1 || list[0].Name != "Backend" {
		t.Fatalf("ListWorkspaces failed: %+v err=%v", list, err)
	}

	grp, err := st.SaveAliasGroup(ctx, AliasGroup{
		CanonicalName:  "Alice Dev",
		CanonicalEmail: "alice@company.com",
		MemberEmails:   []string{"alice@company.com", "alice@gmail.com"},
	}, "manual")
	if err != nil || grp.ID == 0 {
		t.Fatalf("SaveAliasGroup failed: %v", err)
	}
	groups, err := st.ListAliasGroups(ctx)
	if err != nil || len(groups) != 1 || len(groups[0].MemberEmails) != 2 {
		t.Fatalf("ListAliasGroups mismatch: %+v err=%v", groups, err)
	}
}

func TestStoreSpecificBranchQueryAppendDeleteAndSettings(t *testing.T) {
	ctx := context.Background()
	st := openTestStore(t)

	r1, err := st.CreateRepo(ctx, Repository{
		Name:           "r1",
		SourceType:     "local",
		SourceLocation: "/tmp/r1",
		CachePath:      "/tmp/r1",
		DefaultBranch:  "main",
	})
	if err != nil {
		t.Fatalf("CreateRepo r1 failed: %v", err)
	}
	r2, err := st.CreateRepo(ctx, Repository{
		Name:           "r2",
		SourceType:     "local",
		SourceLocation: "/tmp/r2",
		CachePath:      "/tmp/r2",
		DefaultBranch:  "main",
	})
	if err != nil {
		t.Fatalf("CreateRepo r2 failed: %v", err)
	}

	err = st.UpsertCommitsBatch(ctx, r1.ID, []gitlog.ParsedCommit{
		{SHA: "c1", AuthorName: "Alice", AuthorEmail: "alice@example.com", AuthoredAt: 1000, Subject: "main commit"},
		{SHA: "c2", AuthorName: "Alice", AuthorEmail: "alice@example.com", AuthoredAt: 2000, Subject: "feat early"},
		{SHA: "c3", AuthorName: "Alice", AuthorEmail: "alice@example.com", AuthoredAt: 3000, Subject: "feat mid"},
		{SHA: "c4", AuthorName: "Alice", AuthorEmail: "alice@example.com", AuthoredAt: 4000, Subject: "feat late"},
	})
	if err != nil {
		t.Fatalf("UpsertCommitsBatch r1 failed: %v", err)
	}
	err = st.UpsertCommitsBatch(ctx, r2.ID, []gitlog.ParsedCommit{
		{SHA: "d1", AuthorName: "Bob", AuthorEmail: "bob@example.com", AuthoredAt: 2500, Subject: "r2 feat"},
	})
	if err != nil {
		t.Fatalf("UpsertCommitsBatch r2 failed: %v", err)
	}

	if err := st.ReplaceBranchCommits(ctx, r1.ID, "main", "c1", []string{"c1"}); err != nil {
		t.Fatalf("ReplaceBranchCommits main failed: %v", err)
	}
	if err := st.ReplaceBranchCommits(ctx, r1.ID, "feature/x", "c2", []string{"c2"}); err != nil {
		t.Fatalf("ReplaceBranchCommits feature/x failed: %v", err)
	}
	if err := st.AppendBranchCommits(ctx, r1.ID, "feature/x", "c4", []string{"c3", "c4"}); err != nil {
		t.Fatalf("AppendBranchCommits feature/x failed: %v", err)
	}
	if err := st.ReplaceBranchCommits(ctx, r2.ID, "feature/x", "d1", []string{"d1"}); err != nil {
		t.Fatalf("ReplaceBranchCommits r2 feature/x failed: %v", err)
	}

	tips, err := st.GetBranchTips(ctx, r1.ID)
	if err != nil {
		t.Fatalf("GetBranchTips failed: %v", err)
	}
	if tips["feature/x"] != "c4" || tips["main"] != "c1" {
		t.Fatalf("unexpected branch tips: %+v", tips)
	}

	// Query specific branch across multiple repos with fromUnix/toUnix bounds to verify SQL parameter order:
	// ? (branchName) comes before IN (?, ?) (repoIDs) and >= ? / <= ? (fromUnix/toUnix).
	from := int64(2000)
	to := int64(3000)
	rows, err := st.QueryCommitsWithFiles(ctx, []int64{r1.ID, r2.ID}, "specific", "feature/x", false, &from, &to)
	if err != nil {
		t.Fatalf("QueryCommitsWithFiles specific failed: %v", err)
	}
	if len(rows) != 3 {
		t.Fatalf("expected 3 commits (c2, d1, c3), got %d: %+v", len(rows), rows)
	}
	if rows[0].SHA != "c2" || rows[1].SHA != "d1" || rows[2].SHA != "c3" {
		t.Fatalf("unexpected commit order or selection: %+v", rows)
	}

	// DeleteMissingBranches removes branches not in active map
	if err := st.DeleteMissingBranches(ctx, r1.ID, map[string]bool{"main": true}); err != nil {
		t.Fatalf("DeleteMissingBranches failed: %v", err)
	}
	tipsAfterDelete, err := st.GetBranchTips(ctx, r1.ID)
	if err != nil {
		t.Fatalf("GetBranchTips after delete failed: %v", err)
	}
	if len(tipsAfterDelete) != 1 || tipsAfterDelete["main"] != "c1" {
		t.Fatalf("expected only main branch remaining, got %+v", tipsAfterDelete)
	}
	rowsAfterDelete, err := st.QueryCommitsWithFiles(ctx, []int64{r1.ID}, "specific", "feature/x", false, nil, nil)
	if err != nil {
		t.Fatalf("QueryCommitsWithFiles after DeleteMissingBranches failed: %v", err)
	}
	if len(rowsAfterDelete) != 0 {
		t.Fatalf("expected feature/x branch commits deleted, got %+v", rowsAfterDelete)
	}

	// GetSetting / SetSetting (seeded defaults, missing key, and update)
	theme, err := st.GetSetting(ctx, "theme")
	if err != nil || theme != "dark" {
		t.Fatalf("expected seeded theme=dark, got %q err=%v", theme, err)
	}
	missing, err := st.GetSetting(ctx, "nonexistent_key")
	if err != nil || missing != "" {
		t.Fatalf("expected empty string and nil err for missing setting, got %q err=%v", missing, err)
	}
	if err := st.SetSetting(ctx, "theme", "light"); err != nil {
		t.Fatalf("SetSetting failed: %v", err)
	}
	updated, err := st.GetSetting(ctx, "theme")
	if err != nil || updated != "light" {
		t.Fatalf("expected updated theme=light, got %q err=%v", updated, err)
	}
}

func TestStoreSaveAliasGroupRejectsEmptyAndPrunesOrphans(t *testing.T) {
	ctx := context.Background()
	st := openTestStore(t)

	if _, err := st.SaveAliasGroup(ctx, AliasGroup{
		CanonicalName:  "Empty",
		CanonicalEmail: "empty@example.com",
		MemberEmails:   []string{"", "  "},
	}, "manual"); err == nil {
		t.Fatal("expected error when creating alias group with no valid member emails")
	}

	g1, err := st.SaveAliasGroup(ctx, AliasGroup{
		CanonicalName:  "First",
		CanonicalEmail: "a@example.com",
		MemberEmails:   []string{"a@example.com", "b@example.com"},
	}, "manual")
	if err != nil || g1.ID == 0 {
		t.Fatalf("SaveAliasGroup g1 failed: %v", err)
	}

	// Overlapping save steals all members of g1; g1 must be pruned instead of left as an empty group.
	g2, err := st.SaveAliasGroup(ctx, AliasGroup{
		CanonicalName:  "Second",
		CanonicalEmail: "a@example.com",
		MemberEmails:   []string{"a@example.com", "b@example.com"},
	}, "mailmap")
	if err != nil || g2.ID == 0 {
		t.Fatalf("SaveAliasGroup g2 failed: %v", err)
	}

	groups, err := st.ListAliasGroups(ctx)
	if err != nil {
		t.Fatalf("ListAliasGroups failed: %v", err)
	}
	if len(groups) != 1 || groups[0].ID != g2.ID || len(groups[0].MemberEmails) != 2 {
		t.Fatalf("expected only g2 with 2 members, got %+v", groups)
	}
}

func TestStoreResolvesAndRepairsEmailCanonicalNames(t *testing.T) {
	ctx := context.Background()
	st := openTestStore(t)

	r, err := st.CreateRepo(ctx, Repository{
		Name: "demo", SourceType: "local", SourceLocation: "/demo", CachePath: "/demo", DefaultBranch: "main",
	})
	if err != nil {
		t.Fatalf("CreateRepo: %v", err)
	}
	err = st.UpsertCommitsBatch(ctx, r.ID, []gitlog.ParsedCommit{
		{SHA: "c1", AuthorName: "krl76", AuthorEmail: "99721154+krl76@users.noreply.github.com", AuthoredAt: 1700000100, Subject: "a"},
		{SHA: "c2", AuthorName: "seaG7", AuthorEmail: "neyro.yt@gmail.com", AuthoredAt: 1700000200, Subject: "b"},
	})
	if err != nil {
		t.Fatalf("UpsertCommitsBatch: %v", err)
	}

	// Saving a group with an email as CanonicalName should automatically pick the real nickname from commits.
	saved, err := st.SaveAliasGroup(ctx, AliasGroup{
		CanonicalName:  "neyro.yt@gmail.com",
		CanonicalEmail: "neyro.yt@gmail.com",
		MemberEmails:   []string{"neyro.yt@gmail.com", "141856380+seag7@users.noreply.github.com"},
	}, "manual")
	if err != nil {
		t.Fatalf("SaveAliasGroup: %v", err)
	}
	if saved.CanonicalName != "seaG7" {
		t.Fatalf("expected CanonicalName resolved to seaG7, got %q", saved.CanonicalName)
	}

	// Simulate legacy DB row where canonical_name was stored as an email, then run repairEmailCanonicalNames.
	res, err := st.db.ExecContext(ctx, `INSERT INTO alias_groups(canonical_name, canonical_email, avatar_color) VALUES (?, ?, '')`,
		"99721154+krl76@users.noreply.github.com", "99721154+krl76@users.noreply.github.com")
	if err != nil {
		t.Fatalf("insert legacy group: %v", err)
	}
	gid, _ := res.LastInsertId()
	_, _ = st.db.ExecContext(ctx, `INSERT INTO alias_members(group_id, match_email_norm, source) VALUES (?, ?, 'manual')`,
		gid, "99721154+krl76@users.noreply.github.com")

	if err := st.repairEmailCanonicalNames(ctx); err != nil {
		t.Fatalf("repairEmailCanonicalNames: %v", err)
	}

	groups, err := st.ListAliasGroups(ctx)
	if err != nil {
		t.Fatalf("ListAliasGroups: %v", err)
	}
	found := false
	for _, g := range groups {
		if g.ID == gid {
			found = true
			if g.CanonicalName != "krl76" {
				t.Fatalf("expected legacy group repaired to krl76, got %q", g.CanonicalName)
			}
		}
	}
	if !found {
		t.Fatalf("legacy group %d not found", gid)
	}
}

func TestRepoGroupsCRUDReorderAndMove(t *testing.T) {
	ctx := context.Background()
	st := openTestStore(t)

	// Empty / whitespace name must be rejected
	if _, err := st.CreateRepoGroup(ctx, "   ", "#58a6ff"); err == nil {
		t.Fatal("expected error when creating repo group with empty name")
	}

	g1, err := st.CreateRepoGroup(ctx, "Alpha", "#58a6ff")
	if err != nil {
		t.Fatalf("CreateRepoGroup g1 failed: %v", err)
	}
	if g1.SortOrder != 0 || g1.Name != "Alpha" || g1.Color != "#58a6ff" || g1.Collapsed {
		t.Fatalf("unexpected g1: %+v", g1)
	}

	g2, err := st.CreateRepoGroup(ctx, "Beta", "")
	if err != nil {
		t.Fatalf("CreateRepoGroup g2 failed: %v", err)
	}
	if g2.SortOrder != 1 || g2.Name != "Beta" {
		t.Fatalf("unexpected g2: %+v", g2)
	}

	// Duplicate name (case-insensitive) must be rejected
	if _, err := st.CreateRepoGroup(ctx, "Alpha", "#ff0000"); err == nil {
		t.Fatal("expected error when creating duplicate repo group name")
	}

	// Empty name rejected on update
	if err := st.UpdateRepoGroup(ctx, g1.ID, "  ", "#3fb950", true); err == nil {
		t.Fatal("expected error when updating repo group with empty name")
	}

	if err := st.UpdateRepoGroup(ctx, g1.ID, "Alpha Renamed", "#3fb950", true); err != nil {
		t.Fatalf("UpdateRepoGroup failed: %v", err)
	}

	if err := st.ReorderRepoGroups(ctx, []int64{g2.ID, g1.ID}); err != nil {
		t.Fatalf("ReorderRepoGroups failed: %v", err)
	}

	groups, err := st.ListRepoGroups(ctx)
	if err != nil {
		t.Fatalf("ListRepoGroups failed: %v", err)
	}
	if len(groups) != 2 {
		t.Fatalf("expected 2 groups, got %d", len(groups))
	}
	if groups[0].ID != g2.ID || groups[0].SortOrder != 0 {
		t.Fatalf("expected g2 first with sortOrder 0, got %+v", groups[0])
	}
	if groups[1].ID != g1.ID || groups[1].SortOrder != 1 || groups[1].Name != "Alpha Renamed" || groups[1].Color != "#3fb950" || !groups[1].Collapsed {
		t.Fatalf("expected g1 second with updated fields, got %+v", groups[1])
	}

	r1, err := st.CreateRepo(ctx, Repository{
		Name: "r1", SourceType: "local", SourceLocation: "/tmp/rg1", CachePath: "/tmp/rg1", DefaultBranch: "main", OwnerName: "OrgA",
	})
	if err != nil {
		t.Fatalf("CreateRepo r1 failed: %v", err)
	}
	r2, err := st.CreateRepo(ctx, Repository{
		Name: "r2", SourceType: "local", SourceLocation: "/tmp/rg2", CachePath: "/tmp/rg2", DefaultBranch: "main", OwnerName: "OrgB",
	})
	if err != nil {
		t.Fatalf("CreateRepo r2 failed: %v", err)
	}

	// MoveRepos with non-existent groupID should fail
	missingID := int64(999999)
	if err := st.MoveRepos(ctx, &missingID, []int64{r1.ID}); err == nil {
		t.Fatal("expected error when moving repos to non-existent group")
	}

	if err := st.MoveRepos(ctx, &g1.ID, []int64{r2.ID, r1.ID}); err != nil {
		t.Fatalf("MoveRepos failed: %v", err)
	}

	repos, err := st.ListRepos(ctx)
	if err != nil {
		t.Fatalf("ListRepos failed: %v", err)
	}
	if len(repos) != 2 {
		t.Fatalf("expected 2 repos, got %d", len(repos))
	}
	if repos[0].ID != r2.ID || repos[0].SortOrder != 0 || repos[0].GroupID == nil || *repos[0].GroupID != g1.ID {
		t.Fatalf("expected r2 first in g1 with sortOrder 0, got %+v", repos[0])
	}
	if repos[1].ID != r1.ID || repos[1].SortOrder != 1 || repos[1].GroupID == nil || *repos[1].GroupID != g1.ID {
		t.Fatalf("expected r1 second in g1 with sortOrder 1, got %+v", repos[1])
	}

	// Delete group -> repos remain with nil GroupID
	if err := st.DeleteRepoGroup(ctx, g1.ID); err != nil {
		t.Fatalf("DeleteRepoGroup failed: %v", err)
	}
	reposAfter, err := st.ListRepos(ctx)
	if err != nil {
		t.Fatalf("ListRepos after delete failed: %v", err)
	}
	if len(reposAfter) != 2 {
		t.Fatalf("expected 2 repos remaining after group delete, got %d", len(reposAfter))
	}
	for _, r := range reposAfter {
		if r.GroupID != nil {
			t.Fatalf("expected nil GroupID after group delete for repo %d, got %d", r.ID, *r.GroupID)
		}
	}
}

func TestAutoGroupReposByOwner(t *testing.T) {
	ctx := context.Background()
	st := openTestStore(t)

	a, err := st.CreateRepo(ctx, Repository{
		Name: "a", SourceType: "local", SourceLocation: "/tmp/ag1", CachePath: "/tmp/ag1", DefaultBranch: "main", OwnerName: "TeamX",
	})
	if err != nil {
		t.Fatalf("CreateRepo a failed: %v", err)
	}
	b, err := st.CreateRepo(ctx, Repository{
		Name: "b", SourceType: "local", SourceLocation: "/tmp/ag2", CachePath: "/tmp/ag2", DefaultBranch: "main", OwnerName: "teamx",
	})
	if err != nil {
		t.Fatalf("CreateRepo b failed: %v", err)
	}
	c, err := st.CreateRepo(ctx, Repository{
		Name: "c", SourceType: "local", SourceLocation: "/tmp/ag3", CachePath: "/tmp/ag3", DefaultBranch: "main", OwnerName: "",
	})
	if err != nil {
		t.Fatalf("CreateRepo c failed: %v", err)
	}

	moved, err := st.AutoGroupReposByOwner(ctx)
	if err != nil {
		t.Fatalf("AutoGroupReposByOwner failed: %v", err)
	}
	if moved != 2 {
		t.Fatalf("expected moved=2, got %d", moved)
	}

	groups, err := st.ListRepoGroups(ctx)
	if err != nil {
		t.Fatalf("ListRepoGroups failed: %v", err)
	}
	if len(groups) != 1 || groups[0].Name != "TeamX" {
		t.Fatalf("expected 1 group named TeamX, got %+v", groups)
	}

	gotA, err := st.GetRepo(ctx, a.ID)
	if err != nil || gotA.GroupID == nil || *gotA.GroupID != groups[0].ID {
		t.Fatalf("expected repo a in TeamX, got %+v err=%v", gotA, err)
	}
	gotB, err := st.GetRepo(ctx, b.ID)
	if err != nil || gotB.GroupID == nil || *gotB.GroupID != groups[0].ID {
		t.Fatalf("expected repo b in TeamX, got %+v err=%v", gotB, err)
	}
	gotC, err := st.GetRepo(ctx, c.ID)
	if err != nil || gotC.GroupID != nil {
		t.Fatalf("expected repo c ungrouped, got %+v err=%v", gotC, err)
	}
}

func TestMigrateLegacyRepositoriesAddsGroupColumns(t *testing.T) {
	ctx := context.Background()
	dbPath := t.TempDir() + "/legacy.db"

	// Create a legacy DB with repositories missing group_id and sort_order.
	st1, err := Open(dbPath)
	if err != nil {
		t.Fatalf("initial Open failed: %v", err)
	}
	if _, err := st1.db.ExecContext(ctx, `
		DROP TABLE IF EXISTS repositories;
		CREATE TABLE repositories (
			id               INTEGER PRIMARY KEY AUTOINCREMENT,
			name             TEXT NOT NULL,
			source_type      TEXT NOT NULL CHECK (source_type IN ('local', 'remote')),
			source_location  TEXT NOT NULL UNIQUE,
			cache_path       TEXT NOT NULL,
			default_branch   TEXT NOT NULL DEFAULT '',
			owner_name       TEXT NOT NULL DEFAULT '',
			owner_avatar_url TEXT NOT NULL DEFAULT '',
			has_token        INTEGER NOT NULL DEFAULT 0,
			last_synced_at   INTEGER,
			last_error       TEXT NOT NULL DEFAULT '',
			created_at       INTEGER NOT NULL
		);
		INSERT INTO repositories(name, source_type, source_location, cache_path, created_at)
		VALUES ('legacy-repo', 'local', '/tmp/legacy', '/tmp/legacy', 1700000000);
	`); err != nil {
		_ = st1.Close()
		t.Fatalf("seed legacy table failed: %v", err)
	}
	if err := st1.Close(); err != nil {
		t.Fatalf("close legacy db failed: %v", err)
	}

	// Re-open should migrate and add group_id + sort_order seamlessly.
	st2, err := Open(dbPath)
	if err != nil {
		t.Fatalf("re-Open after legacy schema failed: %v", err)
	}
	defer st2.Close()

	repos, err := st2.ListRepos(ctx)
	if err != nil || len(repos) != 1 {
		t.Fatalf("expected 1 migrated repo, got %+v err=%v", repos, err)
	}
	if repos[0].GroupID != nil || repos[0].SortOrder != 0 {
		t.Fatalf("expected nil GroupID and SortOrder 0 on migrated repo, got %+v", repos[0])
	}
}

func TestOptimizeRunsAfterBulkWrites(t *testing.T) {
	st, err := Open("file:" + t.Name() + "?mode=memory&cache=shared")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer st.Close()
	if err := st.Optimize(context.Background()); err != nil {
		t.Fatalf("Optimize: %v", err)
	}
}

func TestReaderPoolAppliesPragmasPerConnection(t *testing.T) {
	st := openTestStore(t)
	if got := st.db.Stats().MaxOpenConnections; got != 4 {
		t.Fatalf("MaxOpenConnections = %d, want 4", got)
	}
	ctx := context.Background()
	c1, err := st.db.Conn(ctx)
	if err != nil {
		t.Fatalf("conn1: %v", err)
	}
	defer c1.Close()
	c2, err := st.db.Conn(ctx)
	if err != nil {
		t.Fatalf("conn2: %v", err)
	}
	defer c2.Close()
	for i, c := range []*sql.Conn{c1, c2} {
		var fk, timeout int
		if err := c.QueryRowContext(ctx, `PRAGMA foreign_keys`).Scan(&fk); err != nil {
			t.Fatalf("conn %d foreign_keys: %v", i, err)
		}
		if err := c.QueryRowContext(ctx, `PRAGMA busy_timeout`).Scan(&timeout); err != nil {
			t.Fatalf("conn %d busy_timeout: %v", i, err)
		}
		if fk != 1 || timeout != 5000 {
			t.Fatalf("conn %d pragmas: foreign_keys=%d busy_timeout=%d", i, fk, timeout)
		}
	}
}

func TestFirstParentQueryWalksFirstParentChain(t *testing.T) {
	ctx := context.Background()
	st := openTestStore(t)
	repo, err := st.CreateRepo(ctx, Repository{Name: "fp", SourceType: "local", SourceLocation: "/tmp/fp", CachePath: "/tmp/fp", DefaultBranch: "main"})
	if err != nil {
		t.Fatalf("CreateRepo: %v", err)
	}
	commits := []gitlog.ParsedCommit{
		{SHA: "root", AuthoredAt: 1, Subject: "root", FirstParentSHA: ""},
		{SHA: "m1", AuthoredAt: 2, Subject: "m1", FirstParentSHA: "root"},
		{SHA: "side", AuthoredAt: 3, Subject: "side", FirstParentSHA: "root"},
		{SHA: "tip", AuthoredAt: 4, Subject: "tip", FirstParentSHA: "m1"},
	}
	if err := st.UpsertCommitsBatch(ctx, repo.ID, commits); err != nil {
		t.Fatalf("Upsert: %v", err)
	}
	if err := st.ReplaceBranchCommits(ctx, repo.ID, "main", "tip", []string{"root", "m1", "side", "tip"}); err != nil {
		t.Fatalf("Replace: %v", err)
	}
	all, err := st.QueryCommitsWithFiles(ctx, []int64{repo.ID}, "default", "", false, nil, nil, false)
	if err != nil || len(all) != 4 {
		t.Fatalf("all commits = %d err=%v, want 4", len(all), err)
	}
	fp, err := st.QueryCommitsWithFiles(ctx, []int64{repo.ID}, "default", "", false, nil, nil, true)
	if err != nil {
		t.Fatalf("first parent query: %v", err)
	}
	if len(fp) != 3 {
		t.Fatalf("first parent commits = %+v, want 3", fp)
	}
	for _, c := range fp {
		if c.SHA == "side" {
			t.Fatalf("side branch commit leaked into first-parent query: %+v", fp)
		}
	}
}

func TestGooseMigrationsFreshAndLegacyBaseline(t *testing.T) {
	ctx := context.Background()
	fresh := openTestStore(t)
	var version int64
	if err := fresh.db.QueryRowContext(ctx, `SELECT MAX(version_id) FROM goose_db_version`).Scan(&version); err != nil {
		t.Fatalf("fresh goose version: %v", err)
	}
	if version != 2 {
		t.Fatalf("fresh goose version = %d, want 2", version)
	}
	dbPath := filepath.Join(t.TempDir(), "legacy.db")
	raw, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		t.Fatalf("open raw: %v", err)
	}
	if _, err := raw.Exec(schemaSQL); err != nil {
		raw.Close()
		t.Fatalf("create legacy schema: %v", err)
	}
	raw.Close()
	legacy, err := Open(dbPath)
	if err != nil {
		t.Fatalf("open legacy: %v", err)
	}
	defer legacy.Close()
	if err := legacy.db.QueryRowContext(ctx, `SELECT MAX(version_id) FROM goose_db_version`).Scan(&version); err != nil {
		t.Fatalf("legacy goose version: %v", err)
	}
	if version != 2 {
		t.Fatalf("legacy goose version = %d, want 2", version)
	}
}

func TestCommitDailyIncrementalUpdatesAndPrune(t *testing.T) {
	ctx := context.Background()
	st := openTestStore(t)
	repo, err := st.CreateRepo(ctx, Repository{Name: "daily", SourceType: "local", SourceLocation: "/tmp/daily", CachePath: "/tmp/daily", DefaultBranch: "main"})
	if err != nil {
		t.Fatalf("CreateRepo: %v", err)
	}
	day0 := int64(1700000000) - (int64(1700000000) % 86400)
	day1 := day0 + 86400
	commits := []gitlog.ParsedCommit{
		{SHA: "a", AuthoredAt: day0 + 10, Subject: "a", Files: []gitlog.ParsedFile{{Path: "a.go", Extension: ".go", Additions: 10, Deletions: 2}}},
		{SHA: "b", AuthoredAt: day0 + 20, Subject: "b", Files: []gitlog.ParsedFile{{Path: "b.go", Extension: ".go", Additions: 5, Deletions: 1}}},
		{SHA: "c", AuthoredAt: day1 + 30, Subject: "c", Files: []gitlog.ParsedFile{{Path: "c.go", Extension: ".go", Additions: 7, Deletions: 3}}},
	}
	if err := st.UpsertCommitsBatch(ctx, repo.ID, commits); err != nil {
		t.Fatalf("Upsert: %v", err)
	}
	stats, err := st.QueryCommitDaily(ctx, []int64{repo.ID}, nil, nil)
	if err != nil || len(stats) != 2 {
		t.Fatalf("daily stats = %+v err=%v, want 2 days", stats, err)
	}
	if stats[0].Day != day0 || stats[0].Commits != 2 || stats[0].Additions != 15 || stats[0].Deletions != 3 {
		t.Fatalf("day0 = %+v", stats[0])
	}
	if stats[1].Day != day1 || stats[1].Commits != 1 || stats[1].Additions != 7 || stats[1].Deletions != 3 {
		t.Fatalf("day1 = %+v", stats[1])
	}
	if err := st.UpsertCommitsBatch(ctx, repo.ID, []gitlog.ParsedCommit{{SHA: "a", AuthoredAt: day0 + 10, Subject: "a", Files: []gitlog.ParsedFile{{Path: "a.go", Extension: ".go", Additions: 100, Deletions: 50}}}}); err != nil {
		t.Fatalf("re-upsert: %v", err)
	}
	stats, _ = st.QueryCommitDaily(ctx, []int64{repo.ID}, &day0, &day0)
	if len(stats) != 1 || stats[0].Commits != 2 || stats[0].Additions != 105 || stats[0].Deletions != 51 {
		t.Fatalf("updated day0 = %+v", stats)
	}
	if err := st.ReplaceBranchCommits(ctx, repo.ID, "main", "c", []string{"c"}); err != nil {
		t.Fatalf("ReplaceBranch: %v", err)
	}
	if err := st.PruneOrphanCommits(ctx, repo.ID); err != nil {
		t.Fatalf("Prune: %v", err)
	}
	stats, _ = st.QueryCommitDaily(ctx, []int64{repo.ID}, nil, nil)
	if len(stats) != 1 || stats[0].Day != day1 || stats[0].Commits != 1 {
		t.Fatalf("after prune = %+v", stats)
	}
}

func TestMarshalPathsEscaping(t *testing.T) {
	got, err := marshalPaths([]string{"a\"b\\c", "line1\nline2\t\x01"})
	if err != nil {
		t.Fatalf("marshalPaths: %v", err)
	}
	want := `["a\"b\\c","line1\nline2\t\u0001"]`
	if got != want {
		t.Fatalf("marshalPaths = %s, want %s", got, want)
	}
	empty, err := marshalPaths(nil)
	if err != nil || empty != "[]" {
		t.Fatalf("marshalPaths(nil) = %q, %v", empty, err)
	}
}
