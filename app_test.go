package main

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/krl76/GitCheckCommits/internal/analytics"
	"github.com/krl76/GitCheckCommits/internal/gitexec"
	"github.com/krl76/GitCheckCommits/internal/keyring"
	"github.com/krl76/GitCheckCommits/internal/store"
)

func setupTestRepo(t *testing.T, files map[string]string, name, email, msg string) string {
	t.Helper()
	repoDir := t.TempDir()
	runner := gitexec.NewRunner("")
	ctx := context.Background()
	cmds := [][]string{
		{"init", "-b", "main"},
		{"config", "user.name", name},
		{"config", "user.email", email},
	}
	for _, args := range cmds {
		if _, err := runner.Run(ctx, repoDir, "", args...); err != nil {
			t.Fatalf("git %v: %v", args, err)
		}
	}
	for rel, content := range files {
		full := filepath.Join(repoDir, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", full, err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatalf("write %s: %v", full, err)
		}
	}
	if _, err := runner.Run(ctx, repoDir, "", "add", "."); err != nil {
		t.Fatalf("git add: %v", err)
	}
	if _, err := runner.Run(ctx, repoDir, "", "commit", "-m", msg); err != nil {
		t.Fatalf("git commit: %v", err)
	}
	return repoDir
}

func TestAppEndToEndWithoutGUI(t *testing.T) {
	st, err := store.Open("file:" + t.Name() + "?mode=memory&cache=shared")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer st.Close()

	savePath := filepath.Join(t.TempDir(), "out.png")
	app := newAppWithDeps(st, gitexec.NewRunner(""), keyring.NewMemoryStore(), t.TempDir())
	app.ctx = context.Background()
	app.saveDialog = func(defaultName string, pattern string) (string, error) { return savePath, nil }

	repoDir := setupTestRepo(t, map[string]string{"main.go": "package main\n"}, "krl76", "krl76@example.com", "first")

	r, err := app.AddLocalRepo(repoDir, "sample")
	if err != nil {
		t.Fatalf("AddLocalRepo: %v", err)
	}
	if err := app.SyncRepo(r.ID); err != nil {
		t.Fatalf("SyncRepo: %v", err)
	}

	dash, err := app.GetDashboard(analytics.AnalyticsQuery{
		RepoIDs:            []int64{r.ID},
		BranchMode:         "default",
		ExcludeMerges:      true,
		Metric:             "commits",
		NoiseFilterEnabled: true,
	})
	if err != nil || dash.TotalCommits != 1 || len(dash.Contributors) != 1 {
		t.Fatalf("unexpected dashboard: %+v err=%v", dash, err)
	}

	// Verify PNG saving
	raw := base64.StdEncoding.EncodeToString([]byte("fakepng"))
	written, err := app.SavePNGFile("chart.png", "data:image/png;base64,"+raw)
	if err != nil || written != savePath {
		t.Fatalf("SavePNGFile failed: %q err=%v", written, err)
	}
	gotBytes, err := os.ReadFile(savePath)
	if err != nil || string(gotBytes) != "fakepng" {
		t.Fatalf("saved PNG content mismatch: %q err=%v", string(gotBytes), err)
	}
}

func TestAppExportCSVAndJSON(t *testing.T) {
	st, err := store.Open("file:" + t.Name() + "?mode=memory&cache=shared")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer st.Close()

	outDir := t.TempDir()
	var nextSave string
	app := newAppWithDeps(st, gitexec.NewRunner(""), keyring.NewMemoryStore(), t.TempDir())
	app.ctx = context.Background()
	app.saveDialog = func(defaultName, pattern string) (string, error) { return nextSave, nil }

	repoDir := setupTestRepo(t, map[string]string{"main.go": "package main\nfunc main() {}\n"}, "Alice", "alice@example.com", "init repo")
	r, err := app.AddLocalRepo(repoDir, "export-repo")
	if err != nil {
		t.Fatalf("AddLocalRepo: %v", err)
	}
	if err := app.SyncRepo(r.ID); err != nil {
		t.Fatalf("SyncRepo: %v", err)
	}

	q := analytics.AnalyticsQuery{
		RepoIDs:            []int64{r.ID},
		BranchMode:         "default",
		ExcludeMerges:      true,
		Metric:             "commits",
		NoiseFilterEnabled: true,
	}

	// Summary CSV
	nextSave = filepath.Join(outDir, "summary.csv")
	summaryPath, err := app.ExportCSV(q, "summary")
	if err != nil || summaryPath != nextSave {
		t.Fatalf("ExportCSV summary failed: %q err=%v", summaryPath, err)
	}
	summaryData, err := os.ReadFile(summaryPath)
	if err != nil {
		t.Fatalf("read summary.csv: %v", err)
	}
	summaryRows, err := csv.NewReader(strings.NewReader(string(summaryData))).ReadAll()
	if err != nil || len(summaryRows) != 2 || summaryRows[1][1] != "Alice" {
		t.Fatalf("unexpected summary CSV rows: %+v err=%v", summaryRows, err)
	}

	// Commits CSV
	nextSave = filepath.Join(outDir, "commits.csv")
	commitsPath, err := app.ExportCSV(q, "commits")
	if err != nil || commitsPath != nextSave {
		t.Fatalf("ExportCSV commits failed: %q err=%v", commitsPath, err)
	}
	commitsData, err := os.ReadFile(commitsPath)
	if err != nil {
		t.Fatalf("read commits.csv: %v", err)
	}
	commitsRows, err := csv.NewReader(strings.NewReader(string(commitsData))).ReadAll()
	if err != nil || len(commitsRows) != 2 || commitsRows[1][0] != "export-repo" || commitsRows[1][3] != "init repo" {
		t.Fatalf("unexpected commits CSV rows: %+v err=%v", commitsRows, err)
	}

	// JSON report
	nextSave = filepath.Join(outDir, "report.json")
	jsonPath, err := app.ExportJSON(q)
	if err != nil || jsonPath != nextSave {
		t.Fatalf("ExportJSON failed: %q err=%v", jsonPath, err)
	}
	jsonData, err := os.ReadFile(jsonPath)
	if err != nil {
		t.Fatalf("read report.json: %v", err)
	}
	var parsed map[string]any
	if err := json.Unmarshal(jsonData, &parsed); err != nil {
		t.Fatalf("unmarshal report.json: %v", err)
	}
	if parsed["exportedAt"] == nil || parsed["query"] == nil || parsed["dashboard"] == nil {
		t.Fatalf("missing top-level JSON fields: %+v", parsed)
	}
}

func TestSyncReposReturnsAllErrors(t *testing.T) {
	st, err := store.Open("file:" + t.Name() + "?mode=memory&cache=shared")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer st.Close()
	app := newAppWithDeps(st, gitexec.NewRunner(""), keyring.NewMemoryStore(), t.TempDir())
	app.ctx = context.Background()
	err = app.SyncRepos([]int64{999, 998})
	if err == nil {
		t.Fatal("expected errors for missing repositories")
	}
	msg := err.Error()
	if !strings.Contains(msg, "repo 999") || !strings.Contains(msg, "repo 998") {
		t.Fatalf("expected both repo errors, got %q", msg)
	}
}

func TestExportCSVRejectsEmptyQueryWithoutCreatingFile(t *testing.T) {
	st, err := store.Open("file:" + t.Name() + "?mode=memory&cache=shared")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer st.Close()
	app := newAppWithDeps(st, gitexec.NewRunner(""), keyring.NewMemoryStore(), t.TempDir())
	app.ctx = context.Background()
	outPath := filepath.Join(t.TempDir(), "should-not-exist.csv")
	dialogCalled := false
	app.saveDialog = func(defaultName, pattern string) (string, error) {
		dialogCalled = true
		return outPath, nil
	}
	if _, err := app.ExportCSV(analytics.AnalyticsQuery{}, "summary"); err == nil {
		t.Fatal("expected validation error for empty repo selection")
	}
	if dialogCalled {
		t.Fatal("save dialog should not open before query validation")
	}
	if _, err := os.Stat(outPath); !os.IsNotExist(err) {
		t.Fatalf("file must not be created on validation failure, stat err=%v", err)
	}
}

func TestAppAliasesAndMailmap(t *testing.T) {
	st, err := store.Open("file:" + t.Name() + "?mode=memory&cache=shared")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer st.Close()

	app := newAppWithDeps(st, gitexec.NewRunner(""), keyring.NewMemoryStore(), t.TempDir())
	app.ctx = context.Background()

	// Empty state must have non-nil slices for Wails/JSON serialization
	initialState, err := app.ListAliases()
	if err != nil {
		t.Fatalf("ListAliases initial: %v", err)
	}
	if initialState.Groups == nil || initialState.Ungrouped == nil || initialState.Suggestions == nil {
		t.Fatalf("expected non-nil slices in AliasState, got %+v", initialState)
	}

	mailmapContent := "Bob Canonical <bob@company.com> <bob.old@gmail.com>\n"
	repoDir := setupTestRepo(t, map[string]string{
		"main.go":  "package main\n",
		".mailmap": mailmapContent,
	}, "Bob Old", "bob.old@gmail.com", "add mailmap")

	r, err := app.AddLocalRepo(repoDir, "mailmap-repo")
	if err != nil {
		t.Fatalf("AddLocalRepo: %v", err)
	}
	if err := app.SyncRepo(r.ID); err != nil {
		t.Fatalf("SyncRepo: %v", err)
	}

	// Ungrouped should now contain bob@company.com (git log applies .mailmap to %aN/%aE) and Suggestions should be non-nil
	beforeImport, err := app.ListAliases()
	if err != nil {
		t.Fatalf("ListAliases before import: %v", err)
	}
	if len(beforeImport.Ungrouped) != 1 || beforeImport.Ungrouped[0].EmailNorm != "bob@company.com" {
		t.Fatalf("expected 1 ungrouped author, got %+v", beforeImport.Ungrouped)
	}
	if beforeImport.Suggestions == nil {
		t.Fatalf("expected non-nil Suggestions slice")
	}

	importedCount, err := app.ImportMailmap(r.ID)
	if err != nil || importedCount != 1 {
		t.Fatalf("ImportMailmap = (%d, %v), want (1, nil)", importedCount, err)
	}

	afterImport, err := app.ListAliases()
	if err != nil {
		t.Fatalf("ListAliases after import: %v", err)
	}
	if len(afterImport.Groups) != 1 || afterImport.Groups[0].CanonicalName != "Bob Canonical" || len(afterImport.Ungrouped) != 0 {
		t.Fatalf("unexpected AliasState after ImportMailmap: %+v", afterImport)
	}

	saved, err := app.SaveAliasGroup(store.AliasGroup{
		CanonicalName:  "Manual Person",
		CanonicalEmail: "manual@example.com",
		MemberEmails:   []string{"manual@example.com", "manual2@example.com"},
	})
	if err != nil || saved.ID == 0 {
		t.Fatalf("SaveAliasGroup failed: %+v err=%v", saved, err)
	}

	afterSave, err := app.ListAliases()
	if err != nil {
		t.Fatalf("ListAliases after SaveAliasGroup: %v", err)
	}
	if len(afterSave.Groups) != 2 {
		t.Fatalf("expected 2 alias groups, got %d", len(afterSave.Groups))
	}
}

func TestAppImportMailmapTwiceNoDuplicatesOrOrphans(t *testing.T) {
	st, err := store.Open("file:" + t.Name() + "?mode=memory&cache=shared")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer st.Close()

	app := newAppWithDeps(st, gitexec.NewRunner(""), keyring.NewMemoryStore(), t.TempDir())
	app.ctx = context.Background()

	mailmapContent := "Bob Canonical <bob@company.com> <bob.old@gmail.com>\nAlice Canonical <alice@company.com> <alice.old@gmail.com>\n"
	repoDir := setupTestRepo(t, map[string]string{
		"main.go":  "package main\n",
		".mailmap": mailmapContent,
	}, "Bob Old", "bob.old@gmail.com", "add mailmap")

	r, err := app.AddLocalRepo(repoDir, "mailmap-repeat-repo")
	if err != nil {
		t.Fatalf("AddLocalRepo: %v", err)
	}
	if err := app.SyncRepo(r.ID); err != nil {
		t.Fatalf("SyncRepo: %v", err)
	}

	for attempt := 1; attempt <= 2; attempt++ {
		count, err := app.ImportMailmap(r.ID)
		if err != nil || count != 2 {
			t.Fatalf("ImportMailmap attempt %d = (%d, %v), want (2, nil)", attempt, count, err)
		}
	}

	state, err := app.ListAliases()
	if err != nil {
		t.Fatalf("ListAliases after repeated ImportMailmap: %v", err)
	}
	if len(state.Groups) != 2 {
		t.Fatalf("expected exactly 2 alias groups with no orphans or duplicates, got %d: %+v", len(state.Groups), state.Groups)
	}
	seenEmail := make(map[string]bool)
	for _, g := range state.Groups {
		if len(g.MemberEmails) == 0 {
			t.Fatalf("found empty orphan alias group: %+v", g)
		}
		if seenEmail[g.CanonicalEmail] {
			t.Fatalf("found duplicate alias group for %q: %+v", g.CanonicalEmail, state.Groups)
		}
		seenEmail[g.CanonicalEmail] = true
	}
}

func TestAppSettings(t *testing.T) {
	st, err := store.Open("file:" + t.Name() + "?mode=memory&cache=shared")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer st.Close()

	app := newAppWithDeps(st, gitexec.NewRunner(""), keyring.NewMemoryStore(), t.TempDir())
	app.ctx = context.Background()

	def, err := app.GetSettings()
	if err != nil {
		t.Fatalf("GetSettings default: %v", err)
	}
	if def.Theme != "dark" || !def.AvatarsOnlineEnabled || def.GitBinaryPath != "" || def.Language != "en" || def.CustomTheme != "" || def.AutoSyncIntervalMin != 0 {
		t.Fatalf("unexpected default settings: %+v", def)
	}

	want := AppSettings{
		Theme:                "light",
		AvatarsOnlineEnabled: false,
		GitBinaryPath:        "git",
		Language:             "en",
		CustomTheme:          "",
		AutoSyncIntervalMin:  15,
		TimezoneMode:         "utc",
	}
	if err := app.SaveSettings(want); err != nil {
		t.Fatalf("SaveSettings: %v", err)
	}

	got, err := app.GetSettings()
	if err != nil {
		t.Fatalf("GetSettings after save: %v", err)
	}
	if got != want {
		t.Fatalf("GetSettings = %+v, want %+v", got, want)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func imageTestResponse(req *http.Request, status int, contentType string, body []byte) *http.Response {
	header := make(http.Header)
	if contentType != "" {
		header.Set("Content-Type", contentType)
	}
	return &http.Response{
		StatusCode: status,
		Header:     header,
		Body:       io.NopCloser(bytes.NewReader(body)),
		Request:    req,
	}
}

func testImagePNG() []byte {
	return []byte{
		0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a,
		0x00, 0x00, 0x00, 0x0d, 0x49, 0x48, 0x44, 0x52,
	}
}

func publicTestLookup(context.Context, string) ([]net.IPAddr, error) {
	return []net.IPAddr{{IP: net.ParseIP("140.82.112.3")}}, nil
}

func TestUISessionPersistence(t *testing.T) {
	st, err := store.Open("file:" + t.Name() + "?mode=memory&cache=shared")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer st.Close()
	app := newAppWithDeps(st, gitexec.NewRunner(""), keyring.NewMemoryStore(), t.TempDir())
	app.ctx = context.Background()
	empty, err := app.GetUISession()
	if err != nil || empty.ViewMode != "dashboard" || empty.SelectedRepoIDs == nil || empty.SelectedProfileIDs == nil {
		t.Fatalf("empty session = %+v err=%v", empty, err)
	}
	want := UISession{ViewMode: "profile", SelectedRepoIDs: []int64{1, 2}, SelectedProfileIDs: []int64{7}, ActiveUnifiedProfileID: 0}
	if err := app.SaveUISession(want); err != nil {
		t.Fatalf("SaveUISession: %v", err)
	}
	got, err := app.GetUISession()
	if err != nil || got.ViewMode != "profile" || len(got.SelectedRepoIDs) != 2 || len(got.SelectedProfileIDs) != 1 {
		t.Fatalf("saved session = %+v err=%v", got, err)
	}
}

func TestExportDiagnosticsZip(t *testing.T) {
	st, err := store.Open("file:" + t.Name() + "?mode=memory&cache=shared")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer st.Close()
	app := newAppWithDeps(st, gitexec.NewRunner(""), keyring.NewMemoryStore(), t.TempDir())
	app.ctx = context.Background()
	app.dataDir = t.TempDir()
	if err := os.MkdirAll(filepath.Join(app.dataDir, "logs"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(app.dataDir, "logs", "app.log"), []byte("sample log line\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	outPath := filepath.Join(t.TempDir(), "diag.zip")
	app.saveDialog = func(defaultName, pattern string) (string, error) { return outPath, nil }
	got, err := app.ExportDiagnostics()
	if err != nil || got != outPath {
		t.Fatalf("ExportDiagnostics = %q err=%v", got, err)
	}
	zr, err := zip.OpenReader(outPath)
	if err != nil {
		t.Fatalf("open zip: %v", err)
	}
	defer zr.Close()
	found := map[string]bool{}
	for _, f := range zr.File {
		found[f.Name] = true
	}
	if !found["summary.txt"] || !found["logs/app.log"] {
		t.Fatalf("missing diagnostics entries: %+v", found)
	}
}

func TestFetchImageDataURL(t *testing.T) {
	pngBytes := testImagePNG()
	var mu sync.Mutex
	var hits int
	app := NewApp()
	app.ctx = context.Background()
	app.imageLookupIP = publicTestLookup
	app.imageHTTPClient = &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		if req.URL.Hostname() != "avatars.githubusercontent.com" {
			t.Errorf("unexpected host %q", req.URL.Hostname())
		}
		switch req.URL.Path {
		case "/avatar.png":
			mu.Lock()
			hits++
			mu.Unlock()
			if got := req.Header.Get("User-Agent"); got != "GitCheckCommits" {
				t.Errorf("User-Agent = %q, want GitCheckCommits", got)
			}
			return imageTestResponse(req, http.StatusOK, "image/png; charset=binary", pngBytes), nil
		case "/not-image":
			return imageTestResponse(req, http.StatusOK, "text/plain", []byte("hello")), nil
		case "/redirect":
			resp := imageTestResponse(req, http.StatusFound, "", nil)
			resp.Header.Set("Location", "http://127.0.0.1/secret")
			return resp, nil
		default:
			return imageTestResponse(req, http.StatusNotFound, "text/plain", nil), nil
		}
	})}

	avatarURL := "https://avatars.githubusercontent.com/avatar.png"
	want := "data:image/png;base64," + base64.StdEncoding.EncodeToString(pngBytes)
	got1, err := app.FetchImageDataURL(avatarURL)
	if err != nil {
		t.Fatalf("FetchImageDataURL first call failed: %v", err)
	}
	if got1 != want {
		t.Fatalf("FetchImageDataURL = %q, want %q", got1, want)
	}
	if hits != 1 {
		t.Fatalf("expected 1 server hit, got %d", hits)
	}

	got2, err := app.FetchImageDataURL(avatarURL)
	if err != nil {
		t.Fatalf("FetchImageDataURL cached call failed: %v", err)
	}
	if got2 != want || hits != 1 {
		t.Fatalf("cached call mismatch: got=%q hits=%d", got2, hits)
	}

	if _, err := app.FetchImageDataURL("https://avatars.githubusercontent.com/not-image"); err == nil {
		t.Fatalf("expected error for non-image content type")
	}
	if _, err := app.FetchImageDataURL("https://avatars.githubusercontent.com/redirect"); err == nil {
		t.Fatalf("expected redirect to private IP to be rejected")
	}

	for _, bad := range []string{
		"", "file:///etc/passwd", "data:image/png;base64,AAAA", "ftp://example.com/a.png",
		"https://example.com/avatar.png", "https://avatars.githubusercontent.com:8443/avatar.png",
		"https://user:pass@avatars.githubusercontent.com/avatar.png",
	} {
		if _, err := app.FetchImageDataURL(bad); err == nil {
			t.Fatalf("expected error for invalid URL %q", bad)
		}
	}

	blocked := NewApp()
	blocked.ctx = context.Background()
	blocked.imageLookupIP = func(context.Context, string) ([]net.IPAddr, error) {
		return []net.IPAddr{{IP: net.ParseIP("127.0.0.1")}}, nil
	}
	if _, err := blocked.FetchImageDataURL(avatarURL); err == nil {
		t.Fatal("expected private IP to be rejected")
	}
}

func TestFetchImageDataURLLRUEviction(t *testing.T) {
	pngBytes := testImagePNG()
	var mu sync.Mutex
	hits := make(map[string]int)
	app := NewApp()
	app.ctx = context.Background()
	app.imageLookupIP = publicTestLookup
	app.imageHTTPClient = &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		mu.Lock()
		hits[req.URL.Path]++
		mu.Unlock()
		return imageTestResponse(req, http.StatusOK, "image/png", pngBytes), nil
	})}
	urlFor := func(i int) string {
		return fmt.Sprintf("https://avatars.githubusercontent.com/img-%d.png", i)
	}
	for i := 0; i < maxImageCacheEntries; i++ {
		if _, err := app.FetchImageDataURL(urlFor(i)); err != nil {
			t.Fatalf("fetch %d: %v", i, err)
		}
	}
	if _, err := app.FetchImageDataURL(urlFor(0)); err != nil {
		t.Fatalf("touch 0: %v", err)
	}
	if _, err := app.FetchImageDataURL(urlFor(maxImageCacheEntries)); err != nil {
		t.Fatalf("fetch 64: %v", err)
	}
	if _, err := app.FetchImageDataURL(urlFor(0)); err != nil {
		t.Fatalf("cached 0: %v", err)
	}
	if _, err := app.FetchImageDataURL(urlFor(1)); err != nil {
		t.Fatalf("evicted 1: %v", err)
	}
	if got := hits["/img-0.png"]; got != 1 {
		t.Fatalf("recently used entry was evicted, hits=%d", got)
	}
	if got := hits["/img-1.png"]; got != 2 {
		t.Fatalf("expected least recently used entry to be evicted, hits=%d", got)
	}
}
