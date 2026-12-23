package store

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/krl76/GitCheckCommits/internal/gitlog"
)

func TestGitHubProfilesUpsertListAndSelf(t *testing.T) {
	ctx := context.Background()
	st := openTestStore(t)

	// Empty login must be rejected.
	if _, err := st.UpsertGitHubProfile(ctx, GitHubProfile{Login: "   "}); err == nil {
		t.Fatalf("expected error for empty login, got nil")
	}

	zoe, err := st.UpsertGitHubProfile(ctx, GitHubProfile{
		Login:       "  ZoeDev ",
		DisplayName: "Zoe",
		IsSelf:      false,
	})
	if err != nil {
		t.Fatalf("UpsertGitHubProfile zoe failed: %v", err)
	}
	if zoe.Login != "ZoeDev" || zoe.ID == 0 {
		t.Fatalf("unexpected zoe profile: %+v", zoe)
	}

	alice, err := st.UpsertGitHubProfile(ctx, GitHubProfile{
		Login:       "alice",
		DisplayName: "Alice",
		IsSelf:      false,
	})
	if err != nil {
		t.Fatalf("UpsertGitHubProfile alice failed: %v", err)
	}

	bob, err := st.UpsertGitHubProfile(ctx, GitHubProfile{
		Login:       "bob",
		DisplayName: "Bob",
		IsSelf:      true,
		HasToken:    true,
	})
	if err != nil {
		t.Fatalf("UpsertGitHubProfile bob failed: %v", err)
	}

	// Ordering: is_self DESC, login COLLATE NOCASE ASC -> bob, alice, ZoeDev
	list, err := st.ListGitHubProfiles(ctx)
	if err != nil {
		t.Fatalf("ListGitHubProfiles failed: %v", err)
	}
	if len(list) != 3 {
		t.Fatalf("expected 3 profiles, got %d", len(list))
	}
	if list[0].ID != bob.ID || !list[0].IsSelf || !list[0].HasToken {
		t.Fatalf("expected bob first as self, got %+v", list[0])
	}
	if list[1].ID != alice.ID || list[2].ID != zoe.ID {
		t.Fatalf("expected [bob, alice, ZoeDev], got [%s, %s, %s]", list[0].Login, list[1].Login, list[2].Login)
	}

	// Upserting case-insensitively with IsSelf=true updates existing row and clears bob's IsSelf.
	zoeUpdated, err := st.UpsertGitHubProfile(ctx, GitHubProfile{
		Login:       "zoedev",
		DisplayName: "Zoe Updated",
		Bio:         "Systems",
		IsSelf:      true,
	})
	if err != nil {
		t.Fatalf("UpsertGitHubProfile zoeUpdated failed: %v", err)
	}
	if zoeUpdated.ID != zoe.ID {
		t.Fatalf("expected case-insensitive upsert to keep ID %d, got %d", zoe.ID, zoeUpdated.ID)
	}
	if zoeUpdated.DisplayName != "Zoe Updated" || zoeUpdated.Bio != "Systems" || !zoeUpdated.IsSelf {
		t.Fatalf("unexpected updated profile: %+v", zoeUpdated)
	}

	list, err = st.ListGitHubProfiles(ctx)
	if err != nil {
		t.Fatalf("ListGitHubProfiles after upsert failed: %v", err)
	}
	if list[0].ID != zoe.ID || !list[0].IsSelf {
		t.Fatalf("expected zoe first as self, got %+v", list[0])
	}
	if list[1].IsSelf || list[2].IsSelf {
		t.Fatalf("expected only one self profile, got %+v", list)
	}

	// SetSelfGitHubProfile switches self to alice.
	if err := st.SetSelfGitHubProfile(ctx, alice.ID); err != nil {
		t.Fatalf("SetSelfGitHubProfile failed: %v", err)
	}
	list, err = st.ListGitHubProfiles(ctx)
	if err != nil {
		t.Fatalf("ListGitHubProfiles after SetSelf failed: %v", err)
	}
	if list[0].ID != alice.ID || !list[0].IsSelf {
		t.Fatalf("expected alice first as self, got %+v", list[0])
	}
	selfCount := 0
	for _, p := range list {
		if p.IsSelf {
			selfCount++
		}
	}
	if selfCount != 1 {
		t.Fatalf("expected exactly 1 self profile, got %d", selfCount)
	}
}

func TestGitHubProfileReplaceDataAndDetailMatching(t *testing.T) {
	ctx := context.Background()
	st := openTestStore(t)

	// Local repository 1 matched by normalized URL (trailing slash + .git + case difference).
	rURL, err := st.CreateRepo(ctx, Repository{
		Name:           "other-name",
		SourceType:     "remote",
		SourceLocation: "https://github.com/OctoCat/Hello-World.git/",
		CachePath:      "/tmp/hello-world",
		DefaultBranch:  "main",
	})
	if err != nil {
		t.Fatalf("CreateRepo rURL failed: %v", err)
	}
	if err := st.UpsertCommitsBatch(ctx, rURL.ID, []gitlog.ParsedCommit{
		{SHA: "c1", AuthorName: "Octo", AuthorEmail: "octo@example.com", AuthoredAt: 1700000001, Subject: "init"},
		{SHA: "c2", AuthorName: "Octo", AuthorEmail: "octo@example.com", AuthoredAt: 1700000002, Subject: "feat"},
	}); err != nil {
		t.Fatalf("UpsertCommitsBatch rURL failed: %v", err)
	}

	// Local repository 2 matched by case-insensitive (owner_name, name).
	rOwner, err := st.CreateRepo(ctx, Repository{
		Name:           "spoon-knife",
		SourceType:     "local",
		SourceLocation: "/local/path/spoon-knife",
		CachePath:      "/local/path/spoon-knife",
		OwnerName:      "OCTOCAT",
		DefaultBranch:  "main",
	})
	if err != nil {
		t.Fatalf("CreateRepo rOwner failed: %v", err)
	}
	if err := st.UpsertCommitsBatch(ctx, rOwner.ID, []gitlog.ParsedCommit{
		{SHA: "d1", AuthorName: "Octo", AuthorEmail: "octo@example.com", AuthoredAt: 1700000003, Subject: "one"},
	}); err != nil {
		t.Fatalf("UpsertCommitsBatch rOwner failed: %v", err)
	}

	prof, err := st.UpsertGitHubProfile(ctx, GitHubProfile{
		Login: "octocat",
	})
	if err != nil {
		t.Fatalf("UpsertGitHubProfile failed: %v", err)
	}

	if err := st.UpdateGitHubProfileError(ctx, prof.ID, "rate limited"); err != nil {
		t.Fatalf("UpdateGitHubProfileError failed: %v", err)
	}
	got, err := st.GetGitHubProfile(ctx, prof.ID)
	if err != nil || got.LastError != "rate limited" {
		t.Fatalf("expected last_error='rate limited', got %+v err=%v", got, err)
	}

	ghCreated := int64(1300000000)
	pushed1 := int64(1700000100)
	repos := []GitHubProfileRepo{
		{
			RepoName:    "Spoon-Knife",
			FullName:    "octocat/Spoon-Knife",
			Description: "fork test",
			Language:    "HTML",
			Stars:       10,
			Forks:       5,
			HTMLURL:     "https://github.com/octocat/Spoon-Knife",
			CloneURL:    "https://github.com/octocat/Spoon-Knife.git",
			PushedAt:    &pushed1,
		},
		{
			RepoName:    "hello-world",
			FullName:    "octocat/hello-world",
			Description: "my first repo",
			Language:    "Go",
			Stars:       50,
			Forks:       12,
			HTMLURL:     "https://github.com/octocat/hello-world",
			CloneURL:    "https://github.com/octocat/hello-world.git",
		},
		{
			RepoName:    "alpha-untracked",
			FullName:    "octocat/alpha-untracked",
			Language:    "TypeScript",
			Stars:       10,
			Forks:       1,
		},
	}
	activity := []GitHubProfileActivity{
		{DayBucket: "2026-12-20", Commits: 4, PRs: 1, Issues: 0},
		{DayBucket: "2026-12-19", Commits: 3, PRs: 0, Issues: 2},
	}

	err = st.ReplaceGitHubProfileData(ctx, prof.ID, GitHubProfile{
		Login:           "octocat",
		DisplayName:     "The Octocat",
		AvatarURL:       "https://avatars.githubusercontent.com/u/583231",
		Bio:             "Mascot",
		Company:         "GitHub",
		Location:        "San Francisco",
		Blog:            "https://github.blog",
		HTMLURL:         "https://github.com/octocat",
		PublicRepos:     3,
		Followers:       100,
		Following:       5,
		GitHubCreatedAt: &ghCreated,
		HasToken:        true,
	}, repos, activity)
	if err != nil {
		t.Fatalf("ReplaceGitHubProfileData failed: %v", err)
	}

	detail, err := st.GetGitHubProfileDetail(ctx, prof.ID)
	if err != nil {
		t.Fatalf("GetGitHubProfileDetail failed: %v", err)
	}
	if detail.Profile.LastError != "" {
		t.Fatalf("expected last_error cleared after sync, got %q", detail.Profile.LastError)
	}
	if detail.Profile.LastSyncedAt == nil || *detail.Profile.LastSyncedAt == 0 {
		t.Fatalf("expected last_synced_at populated, got %v", detail.Profile.LastSyncedAt)
	}
	if detail.Profile.DisplayName != "The Octocat" || detail.Profile.Followers != 100 || !detail.Profile.HasToken {
		t.Fatalf("unexpected synced profile metadata: %+v", detail.Profile)
	}
	if detail.Profile.GitHubCreatedAt == nil || *detail.Profile.GitHubCreatedAt != ghCreated {
		t.Fatalf("unexpected github_created_at: %v", detail.Profile.GitHubCreatedAt)
	}

	if detail.TotalStars != 70 || detail.TotalForks != 18 || detail.RecentCommits != 7 || detail.LocalCommits != 3 {
		t.Fatalf("unexpected totals: stars=%d forks=%d recent=%d local=%d",
			detail.TotalStars, detail.TotalForks, detail.RecentCommits, detail.LocalCommits)
	}

	// Repos sorted by stars DESC, repo_name COLLATE NOCASE ASC:
	// hello-world (50), alpha-untracked (10), Spoon-Knife (10)
	if len(detail.Repos) != 3 {
		t.Fatalf("expected 3 repos, got %d", len(detail.Repos))
	}
	if detail.Repos[0].RepoName != "hello-world" || detail.Repos[1].RepoName != "alpha-untracked" || detail.Repos[2].RepoName != "Spoon-Knife" {
		t.Fatalf("unexpected repo ordering: %s, %s, %s",
			detail.Repos[0].RepoName, detail.Repos[1].RepoName, detail.Repos[2].RepoName)
	}

	if detail.Repos[0].TrackedRepoID == nil || *detail.Repos[0].TrackedRepoID != rURL.ID || detail.Repos[0].LocalCommits != 2 {
		t.Fatalf("expected hello-world matched to rURL(%d) with 2 commits, got %+v", rURL.ID, detail.Repos[0])
	}
	if detail.Repos[1].TrackedRepoID != nil || detail.Repos[1].LocalCommits != 0 {
		t.Fatalf("expected alpha-untracked unmatched, got %+v", detail.Repos[1])
	}
	if detail.Repos[2].TrackedRepoID == nil || *detail.Repos[2].TrackedRepoID != rOwner.ID || detail.Repos[2].LocalCommits != 1 {
		t.Fatalf("expected Spoon-Knife matched to rOwner(%d) with 1 commit, got %+v", rOwner.ID, detail.Repos[2])
	}

	// Activity sorted by day_bucket ASC.
	if len(detail.Activity) != 2 || detail.Activity[0].DayBucket != "2026-12-19" || detail.Activity[1].DayBucket != "2026-12-20" {
		t.Fatalf("unexpected activity ordering: %+v", detail.Activity)
	}

	// Delete cascades repos & activity.
	if err := st.DeleteGitHubProfile(ctx, prof.ID); err != nil {
		t.Fatalf("DeleteGitHubProfile failed: %v", err)
	}
	if _, err := st.GetGitHubProfile(ctx, prof.ID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected sql.ErrNoRows after delete, got %v", err)
	}
	var repoCount, actCount int
	if err := st.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM github_profile_repos WHERE profile_id = ?`, prof.ID).Scan(&repoCount); err != nil {
		t.Fatalf("count repos failed: %v", err)
	}
	if err := st.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM github_profile_activity WHERE profile_id = ?`, prof.ID).Scan(&actCount); err != nil {
		t.Fatalf("count activity failed: %v", err)
	}
	if repoCount != 0 || actCount != 0 {
		t.Fatalf("expected cascade delete, got repos=%d activity=%d", repoCount, actCount)
	}
}

func TestGitHubProfilesSameLoginDifferentProviders(t *testing.T) {
	ctx := context.Background()
	st := openTestStore(t)

	gh, err := st.UpsertGitHubProfile(ctx, GitHubProfile{Login: "alice", DisplayName: "GitHub Alice"})
	if err != nil {
		t.Fatalf("UpsertGitHubProfile github failed: %v", err)
	}
	gl, err := st.UpsertGitHubProfile(ctx, GitHubProfile{
		Provider: "gitlab",
		BaseURL:  "https://gitlab.com",
		Login:    "alice",
	})
	if err != nil {
		t.Fatalf("UpsertGitHubProfile gitlab failed: %v", err)
	}
	if gl.ID == gh.ID {
		t.Fatalf("expected distinct GitLab profile ID, got same ID %d", gl.ID)
	}
	if gl.Provider != "gitlab" || gl.BaseURL != "https://gitlab.com" {
		t.Fatalf("unexpected gitlab profile: %+v", gl)
	}

	ghAfter, err := st.GetGitHubProfile(ctx, gh.ID)
	if err != nil {
		t.Fatalf("GetGitHubProfile failed: %v", err)
	}
	if ghAfter.Provider != "github" || ghAfter.DisplayName != "GitHub Alice" {
		t.Fatalf("github profile was modified by gitlab upsert: %+v", ghAfter)
	}

	updated, err := st.UpsertGitHubProfile(ctx, GitHubProfile{
		Provider:    "gitlab",
		BaseURL:     "https://gitlab.com",
		Login:       "ALICE",
		DisplayName: "GitLab Alice",
	})
	if err != nil {
		t.Fatalf("UpsertGitHubProfile gitlab update failed: %v", err)
	}
	if updated.ID != gl.ID || updated.DisplayName != "GitLab Alice" {
		t.Fatalf("expected case-insensitive gitlab upsert to update ID %d, got %+v", gl.ID, updated)
	}

	selfHosted, err := st.UpsertGitHubProfile(ctx, GitHubProfile{
		Provider: "gitlab",
		BaseURL:  "https://gitlab.example.com",
		Login:    "alice",
	})
	if err != nil {
		t.Fatalf("UpsertGitHubProfile self-hosted gitlab failed: %v", err)
	}
	if selfHosted.ID == gl.ID || selfHosted.ID == gh.ID {
		t.Fatalf("expected separate profile for self-hosted GitLab, got %+v", selfHosted)
	}

	list, err := st.ListGitHubProfiles(ctx)
	if err != nil {
		t.Fatalf("ListGitHubProfiles failed: %v", err)
	}
	if len(list) != 3 {
		t.Fatalf("expected 3 profiles, got %d: %+v", len(list), list)
	}
}

func TestMigrateLegacyProfileLoginUniqueConstraint(t *testing.T) {
	ctx := context.Background()
	dbPath := t.TempDir() + "/legacy-profiles.db"

	st1, err := Open(dbPath)
	if err != nil {
		t.Fatalf("initial Open failed: %v", err)
	}
	if _, err := st1.db.ExecContext(ctx, `
		DROP TABLE IF EXISTS github_profiles;
		CREATE TABLE github_profiles (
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
		INSERT INTO github_profiles(login, display_name, created_at)
		VALUES ('alice', 'Legacy Alice', 1700000000);
		INSERT INTO github_profile_repos(profile_id, repo_name, full_name)
		VALUES (1, 'repo', 'alice/repo');
	`); err != nil {
		_ = st1.Close()
		t.Fatalf("seed legacy table failed: %v", err)
	}
	if err := st1.Close(); err != nil {
		t.Fatalf("close legacy db failed: %v", err)
	}

	st2, err := Open(dbPath)
	if err != nil {
		t.Fatalf("re-Open after legacy profile schema failed: %v", err)
	}
	defer st2.Close()

	legacy, err := st2.GetGitHubProfile(ctx, 1)
	if err != nil {
		t.Fatalf("GetGitHubProfile failed: %v", err)
	}
	if legacy.Login != "alice" || legacy.DisplayName != "Legacy Alice" || legacy.Provider != "github" || legacy.BaseURL != "" {
		t.Fatalf("unexpected migrated profile: %+v", legacy)
	}
	var repoCount int
	if err := st2.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM github_profile_repos WHERE profile_id = 1`).Scan(&repoCount); err != nil {
		t.Fatalf("count child repos failed: %v", err)
	}
	if repoCount != 1 {
		t.Fatalf("expected child repo preserved, got %d", repoCount)
	}
	fkViolations, err := st2.db.QueryContext(ctx, `PRAGMA foreign_key_check`)
	if err != nil {
		t.Fatalf("foreign_key_check failed: %v", err)
	}
	defer fkViolations.Close()
	if fkViolations.Next() {
		t.Fatalf("expected no foreign key violations after migration")
	}

	gl, err := st2.UpsertGitHubProfile(ctx, GitHubProfile{
		Provider: "gitlab",
		BaseURL:  "https://gitlab.com",
		Login:    "alice",
	})
	if err != nil {
		t.Fatalf("UpsertGitHubProfile gitlab after migration failed: %v", err)
	}
	if gl.ID == legacy.ID {
		t.Fatalf("expected distinct gitlab profile after migration, got ID %d", gl.ID)
	}
}
