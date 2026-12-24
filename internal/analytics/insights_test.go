package analytics

import (
	"testing"
	"time"

	"github.com/krl76/GitCheckCommits/internal/filter"
	"github.com/krl76/GitCheckCommits/internal/store"
)

func TestComputeTeamInsights(t *testing.T) {
	t.Run("empty input", func(t *testing.T) {
		got := ComputeTeamInsights(nil, nil, nil, false)
		if got.TotalCommits != 0 || got.Chronotype != "balanced" {
			t.Fatalf("unexpected empty insights: %+v", got)
		}
		if got.Hotspots == nil || got.Ownership == nil {
			t.Fatalf("expected non-nil empty slices, got hotspots=%v ownership=%v", got.Hotspots, got.Ownership)
		}
	})

	// 2024-01-01 is Monday.
	monNight := time.Date(2024, 1, 1, 23, 0, 0, 0, time.UTC).Unix()
	tueNight := time.Date(2024, 1, 2, 2, 0, 0, 0, time.UTC).Unix()
	satAfternoon := time.Date(2024, 1, 6, 15, 0, 0, 0, time.UTC).Unix()
	sunAfternoon := time.Date(2024, 1, 7, 15, 0, 0, 0, time.UTC).Unix()

	aliases := []store.AliasGroup{
		{
			ID:             1,
			CanonicalName:  "Alice Canonical",
			CanonicalEmail: "alice@example.com",
			MemberEmails:   []string{"alice@example.com", "alice.alt@example.com"},
		},
	}

	commits := []store.CommitRecord{
		{
			SHA:         "c1",
			AuthorName:  "Alice Alt",
			AuthorEmail: "alice.alt@example.com",
			AuthoredAt:  monNight,
			Files: []store.CommitFileRecord{
				{FilePath: "internal/app.go", Additions: 100, Deletions: 20},
				{FilePath: "README.md", Additions: 10, Deletions: 5},
			},
		},
		{
			SHA:         "c2",
			AuthorName:  "Alice",
			AuthorEmail: "alice@example.com",
			AuthoredAt:  tueNight,
			Files: []store.CommitFileRecord{
				{FilePath: "internal/app.go", Additions: 40, Deletions: 10},
				{FilePath: "internal/util.go", Additions: 10, Deletions: 5},
			},
		},
		{
			SHA:         "c3",
			AuthorName:  "Bob",
			AuthorEmail: "bob@example.com",
			AuthoredAt:  satAfternoon,
			Files: []store.CommitFileRecord{
				{FilePath: "internal/app.go", Additions: 20, Deletions: 30},
			},
		},
		{
			SHA:         "c4",
			AuthorName:  "",
			AuthorEmail: "carol@example.com",
			AuthoredAt:  sunAfternoon,
			Files: []store.CommitFileRecord{
				{FilePath: "web/index.ts", Additions: 30, Deletions: 10},
			},
		},
	}

	got := ComputeTeamInsights(commits, aliases, nil, false)

	if got.TotalCommits != 4 {
		t.Fatalf("TotalCommits = %d, want 4", got.TotalCommits)
	}
	if got.TotalLines != 290 { // add=210, del=80
		t.Fatalf("TotalLines = %d, want 290", got.TotalLines)
	}
	if got.ChurnRatio != 0.38 { // 80 / 210
		t.Fatalf("ChurnRatio = %v, want 0.38", got.ChurnRatio)
	}
	if got.AvgCommitSize != 72.5 { // 290 / 4
		t.Fatalf("AvgCommitSize = %v, want 72.5", got.AvgCommitSize)
	}
	if got.WeekendPct != 50 {
		t.Fatalf("WeekendPct = %v, want 50", got.WeekendPct)
	}
	if got.NightPct != 50 {
		t.Fatalf("NightPct = %v, want 50", got.NightPct)
	}
	if got.Chronotype != "owl" {
		t.Fatalf("Chronotype = %q, want owl", got.Chronotype)
	}
	if got.Heatmap[0][23] != 1 || got.Heatmap[1][2] != 1 || got.Heatmap[5][15] != 1 || got.Heatmap[6][15] != 1 {
		t.Fatalf("unexpected heatmap values")
	}
	if got.PeakHour != 15 {
		t.Fatalf("PeakHour = %d, want 15", got.PeakHour)
	}

	// Hotspots: internal/app.go has 3 commits.
	if len(got.Hotspots) != 4 {
		t.Fatalf("len(Hotspots) = %d, want 4", len(got.Hotspots))
	}
	if got.Hotspots[0].FilePath != "internal/app.go" || got.Hotspots[0].Commits != 3 || got.Hotspots[0].Churn != 220 {
		t.Fatalf("unexpected top hotspot: %+v", got.Hotspots[0])
	}

	// Ownership: internal has 3 commits (2 Alice Canonical, 1 Bob) -> top=Alice Canonical, 66.7%, busFactor=1.
	if len(got.Ownership) != 3 {
		t.Fatalf("len(Ownership) = %d, want 3", len(got.Ownership))
	}
	if got.Ownership[0].Directory != "internal" || got.Ownership[0].TopAuthor != "Alice Canonical" || got.Ownership[0].Commits != 3 || got.Ownership[0].BusFactor != 1 {
		t.Fatalf("unexpected top ownership: %+v", got.Ownership[0])
	}
	if got.Ownership[0].SharePct != 66.7 {
		t.Fatalf("SharePct = %v, want 66.7", got.Ownership[0].SharePct)
	}

	// Root file mapped to "/"
	foundRoot := false
	for _, o := range got.Ownership {
		if o.Directory == "/" && o.TopAuthor == "Alice Canonical" && o.Commits == 1 {
			foundRoot = true
		}
	}
	if !foundRoot {
		t.Fatalf("expected root directory '/' owned by Alice Canonical, got %+v", got.Ownership)
	}

	noisy := []store.NoiseRule{{Pattern: "docs/**", Enabled: true}}
	matcher := filter.NewMatcher(noisy)
	commitsWithNested := append([]store.CommitRecord{}, commits...)
	commitsWithNested = append(commitsWithNested, store.CommitRecord{
		SHA: "c5", AuthorName: "Bob", AuthorEmail: "bob@example.com", AuthoredAt: monNight,
		Files: []store.CommitFileRecord{{FilePath: "docs/guide.md", Additions: 999, Deletions: 999}},
	})
	filtered := ComputeTeamInsights(commitsWithNested, aliases, matcher, true)
	if filtered.TotalCommits != 4 {
		t.Fatalf("TotalCommits with noise = %d, want 4", filtered.TotalCommits)
	}
	if filtered.TotalLines != 290 {
		t.Fatalf("TotalLines with noise = %d, want 290", filtered.TotalLines)
	}

	// Lark chronotype check
	larkCommits := []store.CommitRecord{
		{SHA: "l1", AuthorName: "Early", AuthoredAt: time.Date(2024, 1, 1, 7, 0, 0, 0, time.UTC).Unix()},
		{SHA: "l2", AuthorName: "Early", AuthoredAt: time.Date(2024, 1, 2, 8, 0, 0, 0, time.UTC).Unix()},
	}
	lark := ComputeTeamInsights(larkCommits, nil, nil, false)
	if lark.Chronotype != "lark" {
		t.Fatalf("expected lark chronotype, got %q", lark.Chronotype)
	}
}

func TestComputeTeamInsightsKeepsSameNameDifferentEmailsSeparate(t *testing.T) {
	ts := time.Date(2024, 1, 1, 10, 0, 0, 0, time.UTC).Unix()
	commits := []store.CommitRecord{
		{
			SHA: "a", AuthorName: "Bob", AuthorEmail: "bob@one.example", AuthoredAt: ts,
			Files: []store.CommitFileRecord{{FilePath: "internal/a.go", Additions: 1}},
		},
		{
			SHA: "b", AuthorName: "Bob", AuthorEmail: "bob@two.example", AuthoredAt: ts,
			Files: []store.CommitFileRecord{{FilePath: "internal/b.go", Additions: 1}},
		},
		{
			SHA: "c", AuthorName: "Bob", AuthorEmail: "bob@three.example", AuthoredAt: ts,
			Files: []store.CommitFileRecord{{FilePath: "internal/c.go", Additions: 1}},
		},
	}
	got := ComputeTeamInsights(commits, nil, nil, false)
	if len(got.Ownership) != 1 {
		t.Fatalf("len(Ownership) = %d, want 1", len(got.Ownership))
	}
	if got.Ownership[0].BusFactor != 2 || got.Ownership[0].SharePct != 33.3 {
		t.Fatalf("same-name authors merged: %+v", got.Ownership[0])
	}
}

func TestComputeTeamInsightsCommitHygiene(t *testing.T) {
	commits := []store.CommitRecord{
		{SHA: "1", AuthorEmail: "a@x.com", AuthoredAt: 1704067200, Subject: "feat(ui): add chart"},
		{SHA: "2", AuthorEmail: "a@x.com", AuthoredAt: 1704067201, Subject: "fix: repair bug"},
		{SHA: "3", AuthorEmail: "a@x.com", AuthoredAt: 1704067202, Subject: "fixup! feat(ui): add chart"},
		{SHA: "4", AuthorEmail: "a@x.com", AuthoredAt: 1704067203, Subject: "this subject is intentionally made longer than seventy two characters to test the limit"},
	}
	got := ComputeTeamInsights(commits, nil, nil, false)
	h := got.Hygiene
	if h.Total != 4 || h.Conventional != 2 || h.ConventionalPct != 50 {
		t.Fatalf("unexpected hygiene totals: %+v", h)
	}
	if h.TypeCounts["feat"] != 1 || h.TypeCounts["fix"] != 1 {
		t.Fatalf("unexpected type counts: %+v", h.TypeCounts)
	}
	if h.FixupWIP != 1 || h.LongSubjects != 1 {
		t.Fatalf("unexpected fixup/long counts: %+v", h)
	}
}
