package repo

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/krl76/GitCheckCommits/internal/gitexec"
	"github.com/krl76/GitCheckCommits/internal/keyring"
	"github.com/krl76/GitCheckCommits/internal/store"
)

func setupTestEnv(t *testing.T) (*Manager, *store.Store, *gitexec.Runner) {
	t.Helper()
	return setupTestEnvWithOptions(t, keyring.NewMemoryStore(), nil)
}

var testDBSeq atomic.Int64

func setupTestEnvWithOptions(t *testing.T, tokens keyring.TokenStore, onProgress func(SyncProgress)) (*Manager, *store.Store, *gitexec.Runner) {
	t.Helper()
	dsn := fmt.Sprintf("file:%s_%d?mode=memory&cache=shared", t.Name(), testDBSeq.Add(1))
	st, err := store.Open(dsn)
	if err != nil {
		t.Fatalf("Open store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	runner := gitexec.NewRunner("")
	mgr := NewManager(st, runner, tokens, t.TempDir(), onProgress)
	return mgr, st, runner
}

type failingSetTokenStore struct {
	err error
}

func (f failingSetTokenStore) Set(int64, string) error   { return f.err }
func (f failingSetTokenStore) Get(int64) (string, error) { return "", keyring.ErrNotFound }
func (f failingSetTokenStore) Delete(int64) error        { return nil }

func TestLocalRepoSyncIncrementalAndForcePush(t *testing.T) {
	ctx := context.Background()
	mgr, st, runner := setupTestEnv(t)

	workDir := t.TempDir()
	mustGit := func(args ...string) {
		t.Helper()
		if _, err := runner.Run(ctx, workDir, "", args...); err != nil {
			t.Fatalf("git %v: %v", args, err)
		}
	}
	mustGit("init", "-b", "main")
	mustGit("config", "user.name", "Alice")
	mustGit("config", "user.email", "alice@example.com")
	_ = os.WriteFile(filepath.Join(workDir, "a.go"), []byte("package a\n"), 0o644)
	mustGit("add", ".")
	mustGit("commit", "--date=2025-01-01T00:00:00Z", "-m", "c1")

	r, err := mgr.AddLocal(ctx, workDir, "local-demo")
	if err != nil {
		t.Fatalf("AddLocal failed: %v", err)
	}
	if err := mgr.Sync(ctx, r.ID); err != nil {
		t.Fatalf("Sync #1 failed: %v", err)
	}
	commits, err := st.QueryCommitsWithFiles(ctx, []int64{r.ID}, "default", "", true, nil, nil)
	if err != nil || len(commits) != 1 {
		t.Fatalf("expected 1 commit, got %d err=%v", len(commits), err)
	}

	// Add second commit -> incremental sync
	_ = os.WriteFile(filepath.Join(workDir, "b.go"), []byte("package a\nvar x = 1\n"), 0o644)
	mustGit("add", ".")
	mustGit("commit", "--date=2025-01-02T00:00:00Z", "-m", "c2")
	if err := mgr.Sync(ctx, r.ID); err != nil {
		t.Fatalf("Sync #2 failed: %v", err)
	}
	commits, err = st.QueryCommitsWithFiles(ctx, []int64{r.ID}, "default", "", true, nil, nil)
	if err != nil || len(commits) != 2 {
		t.Fatalf("expected 2 commits after incremental sync, got %d", len(commits))
	}

	// Simulate force-push rewrite (reset hard HEAD~1 + new commit)
	mustGit("reset", "--hard", "HEAD~1")
	_ = os.WriteFile(filepath.Join(workDir, "c.go"), []byte("package a\nvar y = 2\n"), 0o644)
	mustGit("add", ".")
	mustGit("commit", "--date=2025-01-03T00:00:00Z", "-m", "c2-rewritten")
	if err := mgr.Sync(ctx, r.ID); err != nil {
		t.Fatalf("Sync #3 after rewrite failed: %v", err)
	}
	commits, err = st.QueryCommitsWithFiles(ctx, []int64{r.ID}, "default", "", true, nil, nil)
	if err != nil || len(commits) != 2 {
		t.Fatalf("expected 2 commits after rewrite, got %d", len(commits))
	}
	if commits[1].Subject != "c2-rewritten" {
		t.Fatalf("expected rewritten commit subject, got %q", commits[1].Subject)
	}
}

func TestRemoteBareCloneAndRemoveCleansCache(t *testing.T) {
	ctx := context.Background()
	mgr, st, runner := setupTestEnv(t)

	// Create a local repo that serves as a "remote" URL via file path
	originDir := t.TempDir()
	mustGit := func(args ...string) {
		t.Helper()
		if _, err := runner.Run(ctx, originDir, "", args...); err != nil {
			t.Fatalf("git %v: %v", args, err)
		}
	}
	mustGit("init", "-b", "main")
	mustGit("config", "user.name", "Bob")
	mustGit("config", "user.email", "bob@example.com")
	_ = os.WriteFile(filepath.Join(originDir, "hello.txt"), []byte("hi\n"), 0o644)
	mustGit("add", ".")
	mustGit("commit", "-m", "remote init")

	r, err := mgr.AddRemote(ctx, originDir, "remote-demo", "")
	if err != nil {
		t.Fatalf("AddRemote failed: %v", err)
	}
	if err := mgr.Sync(ctx, r.ID); err != nil {
		t.Fatalf("Sync remote failed: %v", err)
	}
	commits, _ := st.QueryCommitsWithFiles(ctx, []int64{r.ID}, "default", "", true, nil, nil)
	if len(commits) != 1 {
		t.Fatalf("expected 1 commit in bare clone, got %d", len(commits))
	}

	// Add second commit to originDir and verify bare fetch picks it up!
	_ = os.WriteFile(filepath.Join(originDir, "hello2.txt"), []byte("hi2\n"), 0o644)
	mustGit("add", ".")
	mustGit("commit", "-m", "remote second")
	if err := mgr.Sync(ctx, r.ID); err != nil {
		t.Fatalf("Sync #2 remote failed: %v", err)
	}
	commits, _ = st.QueryCommitsWithFiles(ctx, []int64{r.ID}, "default", "", true, nil, nil)
	if len(commits) != 2 {
		t.Fatalf("expected 2 commits after bare fetch, got %d", len(commits))
	}

	if err := mgr.Remove(ctx, r.ID); err != nil {
		t.Fatalf("Remove failed: %v", err)
	}
	if _, err := os.Stat(r.CachePath); !os.IsNotExist(err) {
		t.Fatalf("expected bare cache %s to be deleted", r.CachePath)
	}
	// Original originDir must still exist untouched
	if _, err := os.Stat(originDir); err != nil {
		t.Fatalf("originDir should never be removed: %v", err)
	}
}

func TestDetachedHEADAndEmptyRepoSync(t *testing.T) {
	ctx := context.Background()
	mgr, st, runner := setupTestEnv(t)

	// Case 1: Empty repository (no commits yet) syncs cleanly with 0 commits.
	emptyDir := t.TempDir()
	if _, err := runner.Run(ctx, emptyDir, "", "init", "-b", "main"); err != nil {
		t.Fatalf("git init empty: %v", err)
	}
	emptyRepo, err := mgr.AddLocal(ctx, emptyDir, "empty-demo")
	if err != nil {
		t.Fatalf("AddLocal empty failed: %v", err)
	}
	if err := mgr.Sync(ctx, emptyRepo.ID); err != nil {
		t.Fatalf("Sync empty repo failed: %v", err)
	}
	commits, err := st.QueryCommitsWithFiles(ctx, []int64{emptyRepo.ID}, "default", "", true, nil, nil)
	if err != nil || len(commits) != 0 {
		t.Fatalf("expected 0 commits for empty repo, got %d err=%v", len(commits), err)
	}

	// Case 2: Detached HEAD with no remaining local branches.
	detachedDir := t.TempDir()
	mustGit := func(args ...string) {
		t.Helper()
		if _, err := runner.Run(ctx, detachedDir, "", args...); err != nil {
			t.Fatalf("git %v: %v", args, err)
		}
	}
	mustGit("init", "-b", "main")
	mustGit("config", "user.name", "Carol")
	mustGit("config", "user.email", "carol@example.com")
	_ = os.WriteFile(filepath.Join(detachedDir, "main.go"), []byte("package main\n"), 0o644)
	mustGit("add", ".")
	mustGit("commit", "-m", "detached commit")
	mustGit("checkout", "--detach", "HEAD")
	mustGit("branch", "-D", "main")

	detachedRepo, err := mgr.AddLocal(ctx, detachedDir, "detached-demo")
	if err != nil {
		t.Fatalf("AddLocal detached failed: %v", err)
	}
	if err := mgr.Sync(ctx, detachedRepo.ID); err != nil {
		t.Fatalf("Sync detached repo failed: %v", err)
	}
	updated, err := st.GetRepo(ctx, detachedRepo.ID)
	if err != nil {
		t.Fatalf("GetRepo failed: %v", err)
	}
	if !strings.HasPrefix(updated.DefaultBranch, "HEAD (") {
		t.Fatalf("expected DefaultBranch to start with 'HEAD (', got %q", updated.DefaultBranch)
	}
	commits, err = st.QueryCommitsWithFiles(ctx, []int64{detachedRepo.ID}, "default", "", true, nil, nil)
	if err != nil || len(commits) != 1 || commits[0].Subject != "detached commit" {
		t.Fatalf("expected 1 detached commit, got %+v err=%v", commits, err)
	}
}

func TestAddLocalRejectsBlankPathAndRemovePreservesLocalTree(t *testing.T) {
	ctx := context.Background()
	mgr, st, runner := setupTestEnv(t)

	for _, blank := range []string{"", "   ", "\t\n"} {
		if _, err := mgr.AddLocal(ctx, blank, "bad"); err == nil {
			t.Fatalf("expected AddLocal(%q) to fail", blank)
		}
	}

	workDir := t.TempDir()
	if _, err := runner.Run(ctx, workDir, "", "init", "-b", "main"); err != nil {
		t.Fatalf("git init: %v", err)
	}
	sentinel := filepath.Join(workDir, "keep-me.txt")
	if err := os.WriteFile(sentinel, []byte("precious\n"), 0o644); err != nil {
		t.Fatalf("write sentinel: %v", err)
	}

	r, err := mgr.AddLocal(ctx, workDir, "")
	if err != nil {
		t.Fatalf("AddLocal failed: %v", err)
	}
	if r.Name != filepath.Base(workDir) {
		t.Fatalf("expected default name %q, got %q", filepath.Base(workDir), r.Name)
	}
	if err := mgr.Remove(ctx, r.ID); err != nil {
		t.Fatalf("Remove local failed: %v", err)
	}
	repos, err := st.ListRepos(ctx)
	if err != nil || len(repos) != 0 {
		t.Fatalf("expected repo removed from store, got len=%d err=%v", len(repos), err)
	}
	if _, err := os.Stat(sentinel); err != nil {
		t.Fatalf("local repository working tree must never be deleted: %v", err)
	}
}

func TestRemoteTokenLifecycleAndRollback(t *testing.T) {
	ctx := context.Background()
	tokens := keyring.NewMemoryStore()
	mgr, st, _ := setupTestEnvWithOptions(t, tokens, nil)

	r, err := mgr.AddRemote(ctx, "https://alice:ghp_secret@github.com/krl76/demo.git", "", "pat_initial")
	if err != nil {
		t.Fatalf("AddRemote failed: %v", err)
	}
	if r.SourceLocation != "https://github.com/krl76/demo.git" {
		t.Fatalf("expected credentials stripped from URL, got %q", r.SourceLocation)
	}
	if r.Name != "demo" {
		t.Fatalf("expected derived name 'demo', got %q", r.Name)
	}
	if !r.HasToken {
		t.Fatal("expected HasToken=true")
	}
	gotTok, err := tokens.Get(r.ID)
	if err != nil || gotTok != "pat_initial" {
		t.Fatalf("expected token persisted in keyring, got %q err=%v", gotTok, err)
	}

	// UpdateRemoteToken with new value
	if err := mgr.UpdateRemoteToken(ctx, r.ID, "pat_updated"); err != nil {
		t.Fatalf("UpdateRemoteToken failed: %v", err)
	}
	gotTok, err = tokens.Get(r.ID)
	if err != nil || gotTok != "pat_updated" {
		t.Fatalf("expected updated token, got %q err=%v", gotTok, err)
	}

	// Clear token
	if err := mgr.UpdateRemoteToken(ctx, r.ID, ""); err != nil {
		t.Fatalf("UpdateRemoteToken clear failed: %v", err)
	}
	if _, err := tokens.Get(r.ID); !errors.Is(err, keyring.ErrNotFound) {
		t.Fatalf("expected ErrNotFound after clearing token, got %v", err)
	}
	updated, err := st.GetRepo(ctx, r.ID)
	if err != nil || updated.HasToken {
		t.Fatalf("expected HasToken=false after clear, got %+v err=%v", updated, err)
	}

	// Keyring failure during AddRemote must roll back the DB record.
	failMgr, failStore, _ := setupTestEnvWithOptions(t, failingSetTokenStore{err: errors.New("keyring locked")}, nil)
	if _, err := failMgr.AddRemote(ctx, "https://github.com/krl76/rollback.git", "rb", "pat_fail"); err == nil {
		t.Fatal("expected AddRemote to fail when keyring Set fails")
	}
	repos, err := failStore.ListRepos(ctx)
	if err != nil || len(repos) != 0 {
		t.Fatalf("expected DB rollback on keyring failure, got %d repos err=%v", len(repos), err)
	}
}

func TestReadMailmapPresentAndAbsent(t *testing.T) {
	ctx := context.Background()
	mgr, _, runner := setupTestEnv(t)

	workDir := t.TempDir()
	mustGit := func(args ...string) {
		t.Helper()
		if _, err := runner.Run(ctx, workDir, "", args...); err != nil {
			t.Fatalf("git %v: %v", args, err)
		}
	}
	mustGit("init", "-b", "main")
	mustGit("config", "user.name", "Alice")
	mustGit("config", "user.email", "alice@example.com")
	_ = os.WriteFile(filepath.Join(workDir, "a.txt"), []byte("1\n"), 0o644)
	mustGit("add", ".")
	mustGit("commit", "-m", "no mailmap yet")

	r, err := mgr.AddLocal(ctx, workDir, "mailmap-demo")
	if err != nil {
		t.Fatalf("AddLocal failed: %v", err)
	}
	mm, err := mgr.ReadMailmap(ctx, r.ID)
	if err != nil || mm != "" {
		t.Fatalf("expected empty mailmap when absent, got %q err=%v", mm, err)
	}

	want := "Alice <alice@example.com> <alice.alt@example.com>\n"
	if err := os.WriteFile(filepath.Join(workDir, ".mailmap"), []byte(want), 0o644); err != nil {
		t.Fatalf("write .mailmap: %v", err)
	}
	mustGit("add", ".mailmap")
	mustGit("commit", "-m", "add mailmap")

	mm, err = mgr.ReadMailmap(ctx, r.ID)
	if err != nil || mm != want {
		t.Fatalf("expected mailmap %q, got %q err=%v", want, mm, err)
	}
}

func TestProgressStagesAndPartialBareCacheRecovery(t *testing.T) {
	ctx := context.Background()

	var mu sync.Mutex
	var stages []string
	mgr, st, runner := setupTestEnvWithOptions(t, keyring.NewMemoryStore(), func(p SyncProgress) {
		mu.Lock()
		stages = append(stages, p.Stage)
		mu.Unlock()
	})

	originDir := t.TempDir()
	mustGit := func(args ...string) {
		t.Helper()
		if _, err := runner.Run(ctx, originDir, "", args...); err != nil {
			t.Fatalf("git %v: %v", args, err)
		}
	}
	mustGit("init", "-b", "main")
	mustGit("config", "user.name", "Bob")
	mustGit("config", "user.email", "bob@example.com")
	_ = os.WriteFile(filepath.Join(originDir, "f1.txt"), []byte("one\n"), 0o644)
	mustGit("add", ".")
	mustGit("commit", "-m", "init")

	r, err := mgr.AddRemote(ctx, originDir, "recovery-demo", "")
	if err != nil {
		t.Fatalf("AddRemote failed: %v", err)
	}

	// Simulate an interrupted/partial bare clone directory without HEAD.
	if err := os.MkdirAll(filepath.Join(r.CachePath, "objects"), 0o755); err != nil {
		t.Fatalf("create partial cache: %v", err)
	}
	if err := mgr.Sync(ctx, r.ID); err != nil {
		t.Fatalf("Sync after partial cache failed: %v", err)
	}
	commits, err := st.QueryCommitsWithFiles(ctx, []int64{r.ID}, "default", "", true, nil, nil)
	if err != nil || len(commits) != 1 {
		t.Fatalf("expected 1 commit after recovery clone, got %d err=%v", len(commits), err)
	}

	mu.Lock()
	firstStages := append([]string(nil), stages...)
	stages = nil
	mu.Unlock()
	for _, want := range []string{"cloning", "indexing", "done"} {
		if !slices.Contains(firstStages, want) {
			t.Fatalf("expected stage %q in first sync stages %v", want, firstStages)
		}
	}

	// Second sync exercises fetch stage.
	_ = os.WriteFile(filepath.Join(originDir, "f2.txt"), []byte("two\n"), 0o644)
	mustGit("add", ".")
	mustGit("commit", "-m", "second")
	if err := mgr.Sync(ctx, r.ID); err != nil {
		t.Fatalf("Sync #2 failed: %v", err)
	}
	mu.Lock()
	secondStages := append([]string(nil), stages...)
	mu.Unlock()
	for _, want := range []string{"fetching", "indexing", "done"} {
		if !slices.Contains(secondStages, want) {
			t.Fatalf("expected stage %q in second sync stages %v", want, secondStages)
		}
	}

	// Failed initial clone must not leave partial cache directory behind.
	badRemote, err := mgr.AddRemote(ctx, filepath.Join(t.TempDir(), "missing-origin"), "bad-remote", "")
	if err != nil {
		t.Fatalf("AddRemote bad failed: %v", err)
	}
	if err := mgr.Sync(ctx, badRemote.ID); err == nil {
		t.Fatal("expected Sync of missing remote to fail")
	}
	if _, statErr := os.Stat(badRemote.CachePath); !os.IsNotExist(statErr) {
		t.Fatalf("expected failed clone not to leave partial cache %s", badRemote.CachePath)
	}
}

func TestCancelConcurrentSyncAndRemoveDuringSync(t *testing.T) {
	ctx := context.Background()

	var (
		mu         sync.Mutex
		stages     []string
		cancelOnce sync.Once
		mgrRef     *Manager
		targetID   int64
	)
	mgr, st, runner := setupTestEnvWithOptions(t, keyring.NewMemoryStore(), func(p SyncProgress) {
		mu.Lock()
		stages = append(stages, p.Stage)
		mgr := mgrRef
		id := targetID
		mu.Unlock()
		if p.Stage == "indexing" && mgr != nil && id == p.RepoID {
			cancelOnce.Do(func() {
				mgr.Cancel(id)
			})
		}
	})

	workDir := t.TempDir()
	mustGit := func(args ...string) {
		t.Helper()
		if _, err := runner.Run(ctx, workDir, "", args...); err != nil {
			t.Fatalf("git %v: %v", args, err)
		}
	}
	mustGit("init", "-b", "main")
	mustGit("config", "user.name", "Dave")
	mustGit("config", "user.email", "dave@example.com")
	_ = os.WriteFile(filepath.Join(workDir, "1.txt"), []byte("1\n"), 0o644)
	mustGit("add", ".")
	mustGit("commit", "--date=2025-01-01T00:00:00Z", "-m", "one")

	r, err := mgr.AddLocal(ctx, workDir, "cancel-demo")
	if err != nil {
		t.Fatalf("AddLocal failed: %v", err)
	}

	mu.Lock()
	mgrRef = mgr
	targetID = r.ID
	mu.Unlock()

	if err := mgr.Sync(ctx, r.ID); err == nil {
		t.Fatal("expected cancelled Sync to return error")
	}
	mu.Lock()
	gotStages := append([]string(nil), stages...)
	targetID = 0
	mu.Unlock()
	if !slices.Contains(gotStages, "cancelled") {
		t.Fatalf("expected 'cancelled' stage, got %v", gotStages)
	}
	repoRow, err := st.GetRepo(ctx, r.ID)
	if err != nil || repoRow.LastError == "" {
		t.Fatalf("expected LastError recorded after cancellation, got %+v err=%v", repoRow, err)
	}

	// Concurrent overlapping Sync calls on the same repoID must serialize cleanly with no races.
	_ = os.WriteFile(filepath.Join(workDir, "2.txt"), []byte("2\n"), 0o644)
	mustGit("add", ".")
	mustGit("commit", "--date=2025-01-02T00:00:00Z", "-m", "two")

	var wg sync.WaitGroup
	errs := make([]error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			errs[idx] = mgr.Sync(ctx, r.ID)
		}(i)
	}
	wg.Wait()
	if errs[0] != nil && errs[1] != nil {
		t.Fatalf("expected at least one overlapping Sync to succeed, got errs=%v", errs)
	}
	// Ensure a subsequent clean sync has empty LastError and all commits.
	if err := mgr.Sync(ctx, r.ID); err != nil {
		t.Fatalf("clean Sync failed: %v", err)
	}
	repoRow, err = st.GetRepo(ctx, r.ID)
	if err != nil || repoRow.LastError != "" {
		t.Fatalf("expected LastError cleared, got %+v err=%v", repoRow, err)
	}
	commits, err := st.QueryCommitsWithFiles(ctx, []int64{r.ID}, "default", "", true, nil, nil)
	if err != nil || len(commits) != 2 {
		t.Fatalf("expected 2 commits after concurrent syncs, got %d err=%v", len(commits), err)
	}

	// Remove invoked concurrently while remote Sync is in-flight must wait and leave no orphaned cache.
	originDir := t.TempDir()
	mustOrigin := func(args ...string) {
		t.Helper()
		if _, err := runner.Run(ctx, originDir, "", args...); err != nil {
			t.Fatalf("git %v: %v", args, err)
		}
	}
	mustOrigin("init", "-b", "main")
	mustOrigin("config", "user.name", "Eve")
	mustOrigin("config", "user.email", "eve@example.com")
	_ = os.WriteFile(filepath.Join(originDir, "x.txt"), []byte("x\n"), 0o644)
	mustOrigin("add", ".")
	mustOrigin("commit", "-m", "x")

	var removeOnce sync.Once
	removeDone := make(chan error, 1)
	var remMgr *Manager
	var remID int64
	var remMu sync.Mutex
	remMgr, remStore, _ := setupTestEnvWithOptions(t, keyring.NewMemoryStore(), func(p SyncProgress) {
		remMu.Lock()
		m := remMgr
		id := remID
		remMu.Unlock()
		if p.Stage == "cloning" && m != nil && id == p.RepoID {
			removeOnce.Do(func() {
				go func() {
					removeDone <- m.Remove(ctx, id)
				}()
			})
		}
	})
	rr, err := remMgr.AddRemote(ctx, originDir, "remove-during-sync", "")
	if err != nil {
		t.Fatalf("AddRemote failed: %v", err)
	}
	remMu.Lock()
	remID = rr.ID
	remMu.Unlock()

	_ = remMgr.Sync(ctx, rr.ID)
	if err := <-removeDone; err != nil {
		t.Fatalf("concurrent Remove failed: %v", err)
	}
	if _, err := os.Stat(rr.CachePath); !os.IsNotExist(err) {
		t.Fatalf("expected bare cache %s to be deleted after concurrent Remove", rr.CachePath)
	}
	if repos, err := remStore.ListRepos(ctx); err != nil || len(repos) != 0 {
		t.Fatalf("expected repo deleted from store, got %d err=%v", len(repos), err)
	}
}

func TestParseRepoOwnerAndLocalOriginDetection(t *testing.T) {
	cases := []struct {
		url        string
		wantOwner  string
		wantAvatar string
	}{
		{"https://github.com/krl76/GitCheckCommits.git", "krl76", "https://github.com/krl76.png?size=64"},
		{"git@github.com:MyOrg/BuyMyTag.git", "MyOrg", "https://github.com/MyOrg.png?size=64"},
		{"ssh://git@github.com:22/krl76/StarsFish.git", "krl76", "https://github.com/krl76.png?size=64"},
		{"https://gitlab.com/team-x/backend.git", "team-x", ""},
		{"/local/path/only", "", ""},
	}
	for _, tc := range cases {
		owner, avatar := ParseRepoOwner(tc.url)
		if owner != tc.wantOwner || avatar != tc.wantAvatar {
			t.Errorf("ParseRepoOwner(%q) = (%q, %q), want (%q, %q)", tc.url, owner, avatar, tc.wantOwner, tc.wantAvatar)
		}
	}

	ctx := context.Background()
	mgr, _, runner := setupTestEnv(t)
	dir := t.TempDir()
	_, _ = runner.Run(ctx, dir, "", "init", "-b", "main")
	_, _ = runner.Run(ctx, dir, "", "remote", "add", "origin", "https://github.com/MyOrg/BuyMyTag.git")

	r, err := mgr.AddLocal(ctx, dir, "BuyMyTag")
	if err != nil {
		t.Fatalf("AddLocal failed: %v", err)
	}
	if r.OwnerName != "MyOrg" || r.OwnerAvatarURL != "https://github.com/MyOrg.png?size=64" {
		t.Fatalf("unexpected local repo owner metadata: %+v", r)
	}
}

func TestProbeRemoteSuccessAndFailure(t *testing.T) {
	ctx := context.Background()
	mgr, _, runner := setupTestEnv(t)

	originDir := t.TempDir()
	mustGit := func(args ...string) {
		t.Helper()
		if _, err := runner.Run(ctx, originDir, "", args...); err != nil {
			t.Fatalf("git %v: %v", args, err)
		}
	}
	mustGit("init", "-b", "main")
	mustGit("config", "user.name", "Alice")
	mustGit("config", "user.email", "alice@example.com")
	_ = os.WriteFile(filepath.Join(originDir, "README.md"), []byte("hello\n"), 0o644)
	mustGit("add", ".")
	mustGit("commit", "-m", "init")
	mustGit("checkout", "-b", "feat")
	mustGit("checkout", "main")

	okPreview := mgr.ProbeRemote(ctx, originDir, "")
	if !okPreview.Reachable {
		t.Fatalf("expected ProbeRemote to succeed, got error: %s", okPreview.Error)
	}
	if okPreview.DefaultBranch != "main" {
		t.Fatalf("expected defaultBranch=main, got %q", okPreview.DefaultBranch)
	}
	if okPreview.BranchCount != 2 {
		t.Fatalf("expected branchCount=2, got %d", okPreview.BranchCount)
	}
	if okPreview.Name != filepath.Base(originDir) {
		t.Fatalf("expected derived name %q, got %q", filepath.Base(originDir), okPreview.Name)
	}

	missingPath := filepath.Join(t.TempDir(), "does-not-exist.git")
	badPreview := mgr.ProbeRemote(ctx, missingPath, "")
	if badPreview.Reachable {
		t.Fatalf("expected missing repo ProbeRemote to fail")
	}
	if strings.TrimSpace(badPreview.Error) == "" {
		t.Fatalf("expected error message when ProbeRemote fails")
	}
}

func TestRemoteCommitsOnlyFallsBackWhenFilterIgnored(t *testing.T) {
	ctx := context.Background()
	mgr, st, runner := setupTestEnv(t)
	originDir := t.TempDir()
	mustGit := func(args ...string) {
		t.Helper()
		if _, err := runner.Run(ctx, originDir, "", args...); err != nil {
			t.Fatalf("git %v: %v", args, err)
		}
	}
	mustGit("init", "-b", "main")
	mustGit("config", "user.name", "Bob")
	mustGit("config", "user.email", "bob@example.com")
	_ = os.WriteFile(filepath.Join(originDir, "a.txt"), []byte("one\ntwo\n"), 0o644)
	mustGit("add", ".")
	mustGit("commit", "-m", "full fallback")

	fileURL := "file://" + filepath.ToSlash(originDir)
	r, err := mgr.AddRemoteWithMode(ctx, fileURL, "commits-only-fallback", "", CloneModeCommitsOnly)
	if err != nil {
		t.Fatalf("AddRemoteWithMode failed: %v", err)
	}
	if err := mgr.Sync(ctx, r.ID); err != nil {
		t.Fatalf("Sync failed: %v", err)
	}
	commits, err := st.QueryCommitsWithFiles(ctx, []int64{r.ID}, "default", "", true, nil, nil)
	if err != nil || len(commits) != 1 {
		t.Fatalf("expected 1 commit, got %d err=%v", len(commits), err)
	}
	if len(commits[0].Files) != 1 || commits[0].Files[0].FilePath != "a.txt" {
		t.Fatalf("expected file stats when server ignores filter, got %+v", commits[0].Files)
	}
}

func TestRemoteCommitsOnlyMode(t *testing.T) {
	ctx := context.Background()
	mgr, st, runner := setupTestEnv(t)

	originDir := t.TempDir()
	mustGit := func(args ...string) {
		t.Helper()
		if _, err := runner.Run(ctx, originDir, "", args...); err != nil {
			t.Fatalf("git %v: %v", args, err)
		}
	}
	mustGit("init", "-b", "main")
	mustGit("config", "user.name", "Alice")
	mustGit("config", "user.email", "alice@example.com")
	mustGit("config", "uploadpack.allowFilter", "true")
	_ = os.WriteFile(filepath.Join(originDir, "a.txt"), []byte("one\ntwo\n"), 0o644)
	mustGit("add", ".")
	mustGit("commit", "-m", "first commit")

	fileURL := "file://" + filepath.ToSlash(originDir)
	r, err := mgr.AddRemoteWithMode(ctx, fileURL, "commits-only-demo", "", CloneModeCommitsOnly)
	if err != nil {
		t.Fatalf("AddRemoteWithMode failed: %v", err)
	}
	if r.CloneMode != CloneModeCommitsOnly {
		t.Fatalf("expected CloneMode=%q, got %q", CloneModeCommitsOnly, r.CloneMode)
	}

	if err := mgr.Sync(ctx, r.ID); err != nil {
		t.Fatalf("Sync commits-only failed: %v", err)
	}
	commits, err := st.QueryCommitsWithFiles(ctx, []int64{r.ID}, "default", "", true, nil, nil)
	if err != nil || len(commits) != 1 {
		t.Fatalf("expected 1 commit, got %d err=%v", len(commits), err)
	}
	if len(commits[0].Files) != 0 {
		t.Fatalf("expected 0 file stats in commits-only mode, got %+v", commits[0].Files)
	}
	if commits[0].Subject != "first commit" || commits[0].AuthorName != "Alice" {
		t.Fatalf("unexpected commit metadata: %+v", commits[0])
	}

	// Incremental fetch picks up second commit without file stats
	_ = os.WriteFile(filepath.Join(originDir, "b.txt"), []byte("three\n"), 0o644)
	mustGit("add", ".")
	mustGit("commit", "-m", "second commit")
	if err := mgr.Sync(ctx, r.ID); err != nil {
		t.Fatalf("Sync #2 commits-only failed: %v", err)
	}
	commits, err = st.QueryCommitsWithFiles(ctx, []int64{r.ID}, "default", "", true, nil, nil)
	if err != nil || len(commits) != 2 {
		t.Fatalf("expected 2 commits after fetch, got %d err=%v", len(commits), err)
	}
	for _, c := range commits {
		if len(c.Files) != 0 {
			t.Fatalf("expected no files recorded for commit %s in commits-only mode", c.SHA)
		}
	}

	if err := mgr.Remove(ctx, r.ID); err != nil {
		t.Fatalf("Remove failed: %v", err)
	}
	if _, err := os.Stat(r.CachePath); !os.IsNotExist(err) {
		t.Fatalf("expected cache %s to be deleted", r.CachePath)
	}
}
