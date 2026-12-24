package analytics

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/krl76/GitCheckCommits/internal/gitlog"
	"github.com/krl76/GitCheckCommits/internal/store"
)

func seedAnalyticsFixture(t *testing.T) (*Engine, *store.Store, int64, int64) {
	t.Helper()
	ctx := context.Background()
	st, err := store.Open("file:" + t.Name() + "?mode=memory&cache=shared")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })

	r1, _ := st.CreateRepo(ctx, store.Repository{Name: "api", SourceType: "local", SourceLocation: "/api", CachePath: "/api", DefaultBranch: "main"})
	r2, _ := st.CreateRepo(ctx, store.Repository{Name: "web", SourceType: "local", SourceLocation: "/web", CachePath: "/web", DefaultBranch: "main"})

	w1 := time.Date(2026, 1, 5, 12, 0, 0, 0, time.UTC).Unix()
	w2 := time.Date(2026, 1, 19, 12, 0, 0, 0, time.UTC).Unix()

	_ = st.UpsertCommitsBatch(ctx, r1.ID, []gitlog.ParsedCommit{
		{
			SHA: "c1", AuthorName: "Alice", AuthorEmail: "alice@work.com", AuthoredAt: w1, Subject: "feat: api",
			ParentCount: 0, Files: []gitlog.ParsedFile{
				{Path: "internal/server/main.go", Extension: ".go", Additions: 100, Deletions: 10},
				{Path: "package-lock.json", Extension: ".json", Additions: 5000, Deletions: 0},
			},
		},
		{
			SHA: "c2", AuthorName: "Alice Personal", AuthorEmail: "alice@home.com", AuthoredAt: w2, Subject: "fix: api",
			ParentCount: 1, Files: []gitlog.ParsedFile{
				{Path: "internal/server/handler.go", Extension: ".go", Additions: 50, Deletions: 5},
			},
		},
		{
			SHA: "c3", AuthorName: "Bob", AuthorEmail: "bob@work.com", AuthoredAt: w2, Subject: "chore: lockfile only",
			ParentCount: 1, Files: []gitlog.ParsedFile{
				{Path: "package-lock.json", Extension: ".json", Additions: 200, Deletions: 100},
			},
		},
	})
	_ = st.ReplaceBranchCommits(ctx, r1.ID, "main", "c3", []string{"c1", "c2", "c3"})

	_ = st.UpsertCommitsBatch(ctx, r2.ID, []gitlog.ParsedCommit{
		{
			SHA: "w1", AuthorName: "Alice", AuthorEmail: "alice@work.com", AuthoredAt: w2, Subject: "feat: ui",
			ParentCount: 0, Files: []gitlog.ParsedFile{
				{Path: "src/App.tsx", Extension: ".tsx", Additions: 80, Deletions: 2},
			},
		},
	})
	_ = st.ReplaceBranchCommits(ctx, r2.ID, "main", "w1", []string{"w1"})

	// Merge Alice's two emails
	_, _ = st.SaveAliasGroup(ctx, store.AliasGroup{
		CanonicalName:  "Alice",
		CanonicalEmail: "alice@work.com",
		MemberEmails:   []string{"alice@work.com", "alice@home.com"},
	}, "manual")

	return NewEngine(st), st, r1.ID, r2.ID
}

func TestDashboardCacheInvalidation(t *testing.T) {
	ctx := context.Background()
	eng, st, r1, _ := seedAnalyticsFixture(t)
	q := AnalyticsQuery{RepoIDs: []int64{r1}, ExcludeMerges: true, NoiseFilterEnabled: true}
	first, err := eng.GetDashboard(ctx, q)
	if err != nil {
		t.Fatalf("first dashboard: %v", err)
	}
	if first.TotalCommits != 3 {
		t.Fatalf("first total = %d, want 3", first.TotalCommits)
	}
	extra := gitlog.ParsedCommit{
		SHA: "extra", AuthorName: "Alice", AuthorEmail: "alice@work.com", AuthoredAt: first.MaxTimestamp + 10, Subject: "feat: cached",
		ParentCount: 0, Files: []gitlog.ParsedFile{{Path: "internal/new.go", Extension: ".go", Additions: 1}},
	}
	if err := st.UpsertCommitsBatch(ctx, r1, []gitlog.ParsedCommit{extra}); err != nil {
		t.Fatalf("insert commit: %v", err)
	}
	if err := st.AppendBranchCommits(ctx, r1, "main", "extra", []string{"extra"}); err != nil {
		t.Fatalf("append branch: %v", err)
	}
	second, _ := eng.GetDashboard(ctx, q)
	if second.TotalCommits != 3 {
		t.Fatalf("expected cached total 3, got %d", second.TotalCommits)
	}
	eng.InvalidateCache()
	third, err := eng.GetDashboard(ctx, q)
	if err != nil {
		t.Fatalf("third dashboard: %v", err)
	}
	if third.TotalCommits != 4 {
		t.Fatalf("expected refreshed total 4, got %d", third.TotalCommits)
	}
}

func TestConcurrentDashboardRequestsShareResult(t *testing.T) {
	ctx := context.Background()
	eng, _, r1, r2 := seedAnalyticsFixture(t)
	q := AnalyticsQuery{RepoIDs: []int64{r1, r2}, ExcludeMerges: true, NoiseFilterEnabled: true}
	const workers = 8
	results := make([]DashboardResponse, workers)
	errs := make([]error, workers)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			results[idx], errs[idx] = eng.GetDashboard(ctx, q)
		}(i)
	}
	wg.Wait()
	for i := 0; i < workers; i++ {
		if errs[i] != nil {
			t.Fatalf("worker %d: %v", i, errs[i])
		}
		if !reflect.DeepEqual(results[i], results[0]) {
			t.Fatalf("worker %d got different dashboard result", i)
		}
	}
	if results[0].TotalCommits == 0 {
		t.Fatalf("expected non-empty dashboard")
	}
}

func TestExtensionToLanguage(t *testing.T) {
	if len(languageByExtension) < 150 {
		t.Fatalf("expected at least 150 language extensions, got %d", len(languageByExtension))
	}
	cases := map[string]string{
		".tsx": "TypeScript", ".vue": "Vue", ".svelte": "Svelte", ".hpp": "C++", ".rs": "Rust",
		".env": ".ENV", ".gitignore": "Git", ".xyz": "XYZ", "(none)": "No extension",
	}
	for ext, want := range cases {
		if got := ExtensionToLanguage(ext); got != want {
			t.Errorf("ExtensionToLanguage(%q) = %q, want %q", ext, got, want)
		}
	}
}

func TestDashboardMultiRepoAliasesNoiseAndSharedMaxY(t *testing.T) {
	ctx := context.Background()
	eng, _, r1, r2 := seedAnalyticsFixture(t)

	resp, err := eng.GetDashboard(ctx, AnalyticsQuery{
		RepoIDs:            []int64{r1, r2},
		BranchMode:         "default",
		ExcludeMerges:      true,
		Metric:             "commits",
		Granularity:        "week",
		NoiseFilterEnabled: true,
	})
	if err != nil {
		t.Fatalf("GetDashboard failed: %v", err)
	}
	if len(resp.Contributors) != 2 {
		t.Fatalf("expected 2 contributors after alias merge, got %d", len(resp.Contributors))
	}
	alice := resp.Contributors[0]
	if alice.DisplayName != "Alice" || alice.Rank != 1 || alice.Commits != 3 {
		t.Fatalf("unexpected #1 contributor: %+v", alice)
	}
	// Noise filter excluded 5000 additions from package-lock.json: 100 + 50 + 80 = 230
	if alice.Additions != 230 || alice.Deletions != 17 {
		t.Fatalf("expected filtered additions=230 deletions=17, got +%d -%d", alice.Additions, alice.Deletions)
	}
	if len(alice.RepoBreakdown) != 2 {
		t.Fatalf("expected 2 repos in breakdown, got %+v", alice.RepoBreakdown)
	}
	// Week gap between Jan 5 and Jan 19 must be zero-filled => 3 weekly buckets (Jan 4, Jan 11, Jan 18)
	if len(resp.WindowBuckets) != 3 {
		t.Fatalf("expected 3 contiguous weekly buckets, got %d", len(resp.WindowBuckets))
	}
	if resp.SharedMaxY < 2 {
		t.Fatalf("expected SharedMaxY >= 2 (Alice had 2 commits in week 2), got %d", resp.SharedMaxY)
	}

	// Now enable HideNoiseOnlyCommits -> Bob's lockfile-only commit disappears
	resp2, err := eng.GetDashboard(ctx, AnalyticsQuery{
		RepoIDs:              []int64{r1, r2},
		BranchMode:           "default",
		ExcludeMerges:        true,
		Metric:               "commits",
		Granularity:          "week",
		NoiseFilterEnabled:   true,
		HideNoiseOnlyCommits: true,
	})
	if err != nil || len(resp2.Contributors) != 1 {
		t.Fatalf("expected Bob hidden with HideNoiseOnlyCommits, got %d err=%v", len(resp2.Contributors), err)
	}
}

func TestDashboardMetricsDateWindowAndSearchAuthor(t *testing.T) {
	ctx := context.Background()
	eng, _, r1, r2 := seedAnalyticsFixture(t)

	// Metric: "additions" with NoiseFilterEnabled=false so Bob has 200 additions vs Alice's 5230
	respAdd, err := eng.GetDashboard(ctx, AnalyticsQuery{
		RepoIDs:            []int64{r1, r2},
		BranchMode:         "default",
		ExcludeMerges:      true,
		Metric:             "additions",
		Granularity:        "week",
		NoiseFilterEnabled: false,
	})
	if err != nil {
		t.Fatalf("GetDashboard additions failed: %v", err)
	}
	if len(respAdd.Contributors) != 2 {
		t.Fatalf("expected 2 contributors, got %d", len(respAdd.Contributors))
	}
	if respAdd.Contributors[0].DisplayName != "Alice" || respAdd.Contributors[0].Additions != 5230 {
		t.Fatalf("expected Alice first with 5230 additions, got %+v", respAdd.Contributors[0])
	}
	// Alice week 0 (Jan 4): 100+5000 = 5100, week 1: 0, week 2 (Jan 18): 50+80 = 130
	if len(respAdd.Contributors[0].Series) != 3 ||
		respAdd.Contributors[0].Series[0] != 5100 ||
		respAdd.Contributors[0].Series[1] != 0 ||
		respAdd.Contributors[0].Series[2] != 130 {
		t.Fatalf("unexpected additions series for Alice: %+v", respAdd.Contributors[0].Series)
	}
	if respAdd.SharedMaxY != 5100 {
		t.Fatalf("expected SharedMaxY=5100 for additions, got %d", respAdd.SharedMaxY)
	}

	// Metric: "deletions" with NoiseFilterEnabled=false -> Bob has 100 deletions vs Alice's 17, so Bob ranks #1
	respDel, err := eng.GetDashboard(ctx, AnalyticsQuery{
		RepoIDs:            []int64{r1, r2},
		BranchMode:         "default",
		ExcludeMerges:      true,
		Metric:             "deletions",
		Granularity:        "week",
		NoiseFilterEnabled: false,
	})
	if err != nil {
		t.Fatalf("GetDashboard deletions failed: %v", err)
	}
	if respDel.Contributors[0].DisplayName != "Bob" || respDel.Contributors[0].Rank != 1 || respDel.Contributors[0].Deletions != 100 {
		t.Fatalf("expected Bob #1 with 100 deletions, got %+v", respDel.Contributors[0])
	}
	if len(respDel.Contributors[0].Series) != 3 ||
		respDel.Contributors[0].Series[0] != 0 ||
		respDel.Contributors[0].Series[1] != 0 ||
		respDel.Contributors[0].Series[2] != 100 {
		t.Fatalf("unexpected deletions series for Bob: %+v", respDel.Contributors[0].Series)
	}
	if respDel.SharedMaxY != 100 {
		t.Fatalf("expected SharedMaxY=100 for deletions, got %d", respDel.SharedMaxY)
	}

	// Date window slicing: slice to week 2 only (Jan 18..Jan 20)
	from := time.Date(2026, 1, 18, 0, 0, 0, 0, time.UTC).Unix()
	to := time.Date(2026, 1, 20, 0, 0, 0, 0, time.UTC).Unix()
	respWin, err := eng.GetDashboard(ctx, AnalyticsQuery{
		RepoIDs:            []int64{r1, r2},
		BranchMode:         "default",
		ExcludeMerges:      true,
		FromUnix:           &from,
		ToUnix:             &to,
		Metric:             "commits",
		Granularity:        "week",
		NoiseFilterEnabled: true,
	})
	if err != nil {
		t.Fatalf("GetDashboard window failed: %v", err)
	}
	// FullTimeline must still span the full range (3 weekly buckets)
	if len(respWin.FullTimeline) != 3 {
		t.Fatalf("expected FullTimeline to span 3 weeks, got %d", len(respWin.FullTimeline))
	}
	// WindowBuckets reflects only the sliced window (1 weekly bucket: Jan 18)
	if len(respWin.WindowBuckets) != 1 {
		t.Fatalf("expected WindowBuckets to contain 1 week, got %d", len(respWin.WindowBuckets))
	}
	if respWin.TotalCommits != 3 || respWin.TotalAdditions != 130 {
		t.Fatalf("expected window totals commits=3 additions=130, got commits=%d additions=%d", respWin.TotalCommits, respWin.TotalAdditions)
	}
	if respWin.Contributors[0].DisplayName != "Alice" || respWin.Contributors[0].Commits != 2 || respWin.Contributors[0].Additions != 130 {
		t.Fatalf("expected Alice window totals commits=2 additions=130, got %+v", respWin.Contributors[0])
	}

	// SearchAuthor filtering
	respSearch, err := eng.GetDashboard(ctx, AnalyticsQuery{
		RepoIDs:            []int64{r1, r2},
		BranchMode:         "default",
		ExcludeMerges:      true,
		Metric:             "commits",
		Granularity:        "week",
		NoiseFilterEnabled: true,
		SearchAuthor:       "bob@work",
	})
	if err != nil {
		t.Fatalf("GetDashboard search failed: %v", err)
	}
	if len(respSearch.Contributors) != 1 || respSearch.Contributors[0].DisplayName != "Bob" {
		t.Fatalf("expected only Bob when searching 'bob@work', got %+v", respSearch.Contributors)
	}
}

func TestDashboardAndDetailNonNilEmptySlicesJSON(t *testing.T) {
	ctx := context.Background()
	eng, _, r1, _ := seedAnalyticsFixture(t)

	emptyDash, err := eng.GetDashboard(ctx, AnalyticsQuery{})
	if err != nil {
		t.Fatalf("empty GetDashboard failed: %v", err)
	}
	rawDash, err := json.Marshal(emptyDash)
	if err != nil {
		t.Fatalf("marshal emptyDash: %v", err)
	}
	if strings.Contains(string(rawDash), ":null") {
		t.Fatalf("expected no null slices in empty DashboardResponse JSON, got %s", string(rawDash))
	}

	emptyDetail, err := eng.GetContributorDetail(ctx, ContributorDetailQuery{
		AnalyticsQuery: AnalyticsQuery{RepoIDs: []int64{r1}},
		AuthorKey:      "email:nobody@example.com",
	})
	if err != nil {
		t.Fatalf("empty GetContributorDetail failed: %v", err)
	}
	rawDetail, err := json.Marshal(emptyDetail)
	if err != nil {
		t.Fatalf("marshal emptyDetail: %v", err)
	}
	if strings.Contains(string(rawDetail), ":null") {
		t.Fatalf("expected no null slices in empty ContributorDetailResponse JSON, got %s", string(rawDetail))
	}
}

func TestContributorDrillDown(t *testing.T) {
	ctx := context.Background()
	eng, _, r1, r2 := seedAnalyticsFixture(t)

	dash, _ := eng.GetDashboard(ctx, AnalyticsQuery{
		RepoIDs:            []int64{r1, r2},
		BranchMode:         "default",
		ExcludeMerges:      true,
		Metric:             "commits",
		Granularity:        "week",
		NoiseFilterEnabled: true,
	})
	aliceKey := dash.Contributors[0].Key

	detail, err := eng.GetContributorDetail(ctx, ContributorDetailQuery{
		AnalyticsQuery: AnalyticsQuery{
			RepoIDs:            []int64{r1, r2},
			BranchMode:         "default",
			ExcludeMerges:      true,
			Metric:             "commits",
			NoiseFilterEnabled: true,
		},
		AuthorKey: aliceKey,
	})
	if err != nil {
		t.Fatalf("GetContributorDetail failed: %v", err)
	}
	if len(detail.Commits) != 3 {
		t.Fatalf("expected 3 commits in drill-down, got %d", len(detail.Commits))
	}
	if len(detail.Languages) != 2 {
		t.Fatalf("expected 2 languages (Go + TypeScript), got %+v", detail.Languages)
	}
	if len(detail.TopDirectories) == 0 || detail.TopDirectories[0].Path != "internal/server" {
		t.Fatalf("expected top directory internal/server, got %+v", detail.TopDirectories)
	}
}

func TestDashboardDisjointAndOutOfRangeWindows(t *testing.T) {
	ctx := context.Background()
	eng, _, r1, r2 := seedAnalyticsFixture(t)

	// Fixture spans Jan 5 (w1) to Jan 19 (w2) => 3 weekly buckets in FullTimeline.
	afterMax := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC).Unix()
	afterMaxEnd := time.Date(2026, 2, 10, 0, 0, 0, 0, time.UTC).Unix()
	beforeMin := time.Date(2025, 12, 1, 0, 0, 0, 0, time.UTC).Unix()
	beforeMinStart := time.Date(2025, 11, 20, 0, 0, 0, 0, time.UTC).Unix()
	inW1 := time.Date(2026, 1, 5, 12, 0, 0, 0, time.UTC).Unix()
	inW2 := time.Date(2026, 1, 19, 12, 0, 0, 0, time.UTC).Unix()

	cases := []struct {
		name string
		from *int64
		to   *int64
	}{
		{name: "FromUnix>maxTS open end", from: &afterMax, to: nil},
		{name: "FromUnix>maxTS bounded", from: &afterMax, to: &afterMaxEnd},
		{name: "ToUnix<minTS open start", from: nil, to: &beforeMin},
		{name: "ToUnix<minTS bounded", from: &beforeMinStart, to: &beforeMin},
		{name: "FromUnix>ToUnix inverted", from: &inW2, to: &inW1},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			resp, err := eng.GetDashboard(ctx, AnalyticsQuery{
				RepoIDs:            []int64{r1, r2},
				BranchMode:         "default",
				ExcludeMerges:      true,
				FromUnix:           tc.from,
				ToUnix:             tc.to,
				Metric:             "commits",
				Granularity:        "week",
				NoiseFilterEnabled: true,
			})
			if err != nil {
				t.Fatalf("GetDashboard failed: %v", err)
			}
			if len(resp.FullTimeline) != 3 {
				t.Fatalf("expected FullTimeline to preserve 3 weekly buckets, got %d", len(resp.FullTimeline))
			}
			if resp.WindowBuckets == nil || len(resp.WindowBuckets) != 0 {
				t.Fatalf("expected non-nil empty WindowBuckets, got %#v", resp.WindowBuckets)
			}
			if resp.Contributors == nil || len(resp.Contributors) != 0 {
				t.Fatalf("expected non-nil empty Contributors, got %#v", resp.Contributors)
			}
			if resp.TotalCommits != 0 || resp.TotalAdditions != 0 || resp.TotalDeletions != 0 || resp.SharedMaxY != 0 {
				t.Fatalf("expected zero totals and SharedMaxY, got commits=%d add=%d del=%d maxY=%d",
					resp.TotalCommits, resp.TotalAdditions, resp.TotalDeletions, resp.SharedMaxY)
			}

			// Verify parity with GetContributorDetail for the same disjoint window.
			detail, err := eng.GetContributorDetail(ctx, ContributorDetailQuery{
				AnalyticsQuery: AnalyticsQuery{
					RepoIDs:            []int64{r1, r2},
					BranchMode:         "default",
					ExcludeMerges:      true,
					FromUnix:           tc.from,
					ToUnix:             tc.to,
					Metric:             "commits",
					NoiseFilterEnabled: true,
				},
				AuthorKey: "group:1",
			})
			if err != nil {
				t.Fatalf("GetContributorDetail failed: %v", err)
			}
			if len(detail.Commits) != 0 {
				t.Fatalf("expected 0 commits in GetContributorDetail for disjoint window, got %d", len(detail.Commits))
			}
		})
	}
}

func TestDeterministicTieOrdering(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open("file:" + t.Name() + "?mode=memory&cache=shared")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })

	// Create 3 repos where author1 contributes equally across all 3.
	rB, _ := st.CreateRepo(ctx, store.Repository{Name: "repo-b", SourceType: "local", SourceLocation: "/b", CachePath: "/b", DefaultBranch: "main"})
	rA, _ := st.CreateRepo(ctx, store.Repository{Name: "repo-a", SourceType: "local", SourceLocation: "/a", CachePath: "/a", DefaultBranch: "main"})
	rC, _ := st.CreateRepo(ctx, store.Repository{Name: "repo-c", SourceType: "local", SourceLocation: "/c", CachePath: "/c", DefaultBranch: "main"})

	ts := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC).Unix()

	// Build 45 zero-line binary files across 30 directories plus tied extensions so truncation (25 dirs / 40 files) and language ties are exercised.
	filesA := make([]gitlog.ParsedFile, 0, 45)
	for i := 45; i >= 1; i-- {
		dirIdx := (i % 30) + 1
		ext := []string{".png", ".bin", ".pdf"}[i%3]
		filesA = append(filesA, gitlog.ParsedFile{
			Path:      fmt.Sprintf("dir-%02d/file-%02d%s", dirIdx, i, ext),
			Extension: ext,
			Additions: 0,
			Deletions: 0,
			IsBinary:  true,
		})
	}

	_ = st.UpsertCommitsBatch(ctx, rA.ID, []gitlog.ParsedCommit{
		{SHA: "a1", AuthorName: "Same Name", AuthorEmail: "z@example.com", AuthoredAt: ts, Subject: "c1", Files: filesA},
		{SHA: "a2", AuthorName: "Same Name", AuthorEmail: "a@example.com", AuthoredAt: ts, Subject: "c2", Files: []gitlog.ParsedFile{{Path: "x.go", Extension: ".go", Additions: 10, Deletions: 2}}},
	})
	_ = st.ReplaceBranchCommits(ctx, rA.ID, "main", "a2", []string{"a1", "a2"})

	_ = st.UpsertCommitsBatch(ctx, rB.ID, []gitlog.ParsedCommit{
		{SHA: "b1", AuthorName: "Same Name", AuthorEmail: "z@example.com", AuthoredAt: ts, Subject: "b1", Files: []gitlog.ParsedFile{{Path: "readme.md", Extension: ".md", Additions: 0, Deletions: 0}}},
		{SHA: "b2", AuthorName: "Same Name", AuthorEmail: "a@example.com", AuthoredAt: ts, Subject: "b2", Files: []gitlog.ParsedFile{{Path: "y.go", Extension: ".go", Additions: 10, Deletions: 2}}},
	})
	_ = st.ReplaceBranchCommits(ctx, rB.ID, "main", "b2", []string{"b1", "b2"})

	_ = st.UpsertCommitsBatch(ctx, rC.ID, []gitlog.ParsedCommit{
		{SHA: "c1", AuthorName: "Same Name", AuthorEmail: "z@example.com", AuthoredAt: ts, Subject: "c1", Files: []gitlog.ParsedFile{{Path: "note.txt", Extension: ".txt", Additions: 0, Deletions: 0}}},
		{SHA: "c2", AuthorName: "Same Name", AuthorEmail: "a@example.com", AuthoredAt: ts, Subject: "c2", Files: []gitlog.ParsedFile{{Path: "z.go", Extension: ".go", Additions: 10, Deletions: 2}}},
	})
	_ = st.ReplaceBranchCommits(ctx, rC.ID, "main", "c2", []string{"c1", "c2"})

	eng := NewEngine(st)
	dashQuery := AnalyticsQuery{
		RepoIDs:            []int64{rA.ID, rB.ID, rC.ID},
		BranchMode:         "default",
		ExcludeMerges:      true,
		Metric:             "commits",
		Granularity:        "week",
		NoiseFilterEnabled: false,
	}

	firstDash, err := eng.GetDashboard(ctx, dashQuery)
	if err != nil {
		t.Fatalf("GetDashboard failed: %v", err)
	}
	if len(firstDash.Contributors) != 2 {
		t.Fatalf("expected 2 contributors, got %d", len(firstDash.Contributors))
	}
	// Tied on commits (3 vs 3), but a@example.com has more additions (30 vs 0).
	if firstDash.Contributors[0].Key != "email:a@example.com" {
		t.Fatalf("expected email:a@example.com first, got %s", firstDash.Contributors[0].Key)
	}
	// Verify repo breakdown tie-breaking by RepoName ("repo-a", "repo-b", "repo-c").
	rb := firstDash.Contributors[0].RepoBreakdown
	if len(rb) != 3 || rb[0].RepoName != "repo-a" || rb[1].RepoName != "repo-b" || rb[2].RepoName != "repo-c" {
		t.Fatalf("expected alphabetical repo breakdown tie order, got %+v", rb)
	}

	// Add a third contributor tied with z@example.com on commits, additions, deletions, and DisplayName.
	_ = st.UpsertCommitsBatch(ctx, rA.ID, []gitlog.ParsedCommit{
		{SHA: "a3", AuthorName: "Same Name", AuthorEmail: "m@example.com", AuthoredAt: ts, Subject: "m1"},
		{SHA: "a4", AuthorName: "Same Name", AuthorEmail: "m@example.com", AuthoredAt: ts, Subject: "m2"},
		{SHA: "a5", AuthorName: "Same Name", AuthorEmail: "m@example.com", AuthoredAt: ts, Subject: "m3"},
	})
	_ = st.ReplaceBranchCommits(ctx, rA.ID, "main", "a5", []string{"a1", "a2", "a3", "a4", "a5"})
	eng.InvalidateCache()

	firstDash, err = eng.GetDashboard(ctx, dashQuery)
	if err != nil {
		t.Fatalf("GetDashboard failed: %v", err)
	}
	// email:m@example.com must sort before email:z@example.com deterministically by Key.
	if len(firstDash.Contributors) != 3 ||
		firstDash.Contributors[1].Key != "email:m@example.com" ||
		firstDash.Contributors[2].Key != "email:z@example.com" {
		t.Fatalf("expected deterministic contributor tie order by Key, got %+v", firstDash.Contributors)
	}

	detailQuery := ContributorDetailQuery{
		AnalyticsQuery: dashQuery,
		AuthorKey:      "email:z@example.com",
	}
	firstDetail, err := eng.GetContributorDetail(ctx, detailQuery)
	if err != nil {
		t.Fatalf("GetContributorDetail failed: %v", err)
	}
	if len(firstDetail.TopDirectories) != 25 || len(firstDetail.TopFiles) != 40 {
		t.Fatalf("expected 25 dirs and 40 files, got %d dirs %d files", len(firstDetail.TopDirectories), len(firstDetail.TopFiles))
	}
	if firstDetail.TopDirectories[0].Path != "(root)" || firstDetail.TopDirectories[1].Path != "dir-01" {
		t.Fatalf("expected (root) then dir-01 in deterministic tie order, got %s, %s",
			firstDetail.TopDirectories[0].Path, firstDetail.TopDirectories[1].Path)
	}
	if len(firstDetail.Languages) != 5 ||
		firstDetail.Languages[0].Extension != ".bin" ||
		firstDetail.Languages[1].Extension != ".md" ||
		firstDetail.Languages[2].Extension != ".pdf" ||
		firstDetail.Languages[3].Extension != ".png" ||
		firstDetail.Languages[4].Extension != ".txt" {
		t.Fatalf("expected deterministic language tie order [.bin .md .pdf .png .txt], got %+v", firstDetail.Languages)
	}

	for iter := 0; iter < 20; iter++ {
		d, err := eng.GetDashboard(ctx, dashQuery)
		if err != nil {
			t.Fatalf("iter %d GetDashboard: %v", iter, err)
		}
		if !reflect.DeepEqual(d, firstDash) {
			t.Fatalf("iter %d GetDashboard order/output drifted", iter)
		}
		det, err := eng.GetContributorDetail(ctx, detailQuery)
		if err != nil {
			t.Fatalf("iter %d GetContributorDetail: %v", iter, err)
		}
		if !reflect.DeepEqual(det, firstDetail) {
			t.Fatalf("iter %d GetContributorDetail order/output drifted", iter)
		}
	}
}

func TestComputeBusFactorSeriesRollingWindow(t *testing.T) {
	buckets := []TimeBucket{{Timestamp: 1}, {Timestamp: 2}, {Timestamp: 3}, {Timestamp: 4}, {Timestamp: 5}}
	contributors := []ContributorSummary{
		{Series: []int{5, 0, 0, 0, 0}},
		{Series: []int{0, 5, 0, 0, 0}},
		{Series: []int{0, 0, 5, 5, 5}},
	}
	points := computeBusFactorSeries(buckets, contributors, 4)
	if len(points) != 5 {
		t.Fatalf("expected 5 points, got %d", len(points))
	}
	if points[2].BusFactor != 2 || points[2].TopShare != 33 {
		t.Fatalf("bucket 3: got %+v, want busFactor=2 topShare=33", points[2])
	}
	if points[3].BusFactor != 1 || points[3].TopShare != 50 {
		t.Fatalf("bucket 4: got %+v, want busFactor=1 topShare=50", points[3])
	}
	if points[4].BusFactor != 1 || points[4].TopShare != 75 {
		t.Fatalf("bucket 5: got %+v, want busFactor=1 topShare=75", points[4])
	}
}

func TestApplyTimezoneModeAuthorLocal(t *testing.T) {
	commits := []store.CommitRecord{
		{SHA: "a", AuthoredAt: 1704067200, AuthorOffsetMin: 180},
		{SHA: "b", AuthoredAt: 1704067200, AuthorOffsetMin: -300},
	}
	applyTimezoneMode(commits, "author")
	if commits[0].AuthoredAt != 1704067200-300*60 || commits[1].AuthoredAt != 1704067200+180*60 {
		t.Fatalf("unexpected shifted times: %+v", commits)
	}
	utc := []store.CommitRecord{{SHA: "c", AuthoredAt: 100, AuthorOffsetMin: 180}}
	applyTimezoneMode(utc, "utc")
	if utc[0].AuthoredAt != 100 {
		t.Fatalf("utc mode changed timestamp: %+v", utc)
	}
}
