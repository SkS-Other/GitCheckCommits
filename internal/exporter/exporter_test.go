package exporter

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"strings"
	"testing"

	"github.com/krl76/GitCheckCommits/internal/analytics"
	"github.com/xuri/excelize/v2"
)

func TestExportCSVAndJSON(t *testing.T) {
	dash := analytics.DashboardResponse{
		TotalCommits: 10,
		Contributors: []analytics.ContributorSummary{
			{Rank: 1, DisplayName: "Alice, Dev", PrimaryEmail: "alice@example.com", Commits: 10, Additions: 500, Deletions: 25},
		},
	}

	var csvBuf bytes.Buffer
	if err := WriteSummaryCSV(&csvBuf, dash); err != nil {
		t.Fatalf("WriteSummaryCSV failed: %v", err)
	}
	out := csvBuf.String()
	if !strings.Contains(out, `"Alice, Dev"`) || !strings.Contains(out, "500") {
		t.Fatalf("unexpected CSV: %s", out)
	}

	var jsonBuf bytes.Buffer
	if err := WriteReportJSON(&jsonBuf, analytics.AnalyticsQuery{Metric: "commits"}, dash); err != nil {
		t.Fatalf("WriteReportJSON failed: %v", err)
	}
	var parsed map[string]any
	if err := json.Unmarshal(jsonBuf.Bytes(), &parsed); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if parsed["query"] == nil || parsed["dashboard"] == nil || parsed["exportedAt"] == nil {
		t.Fatalf("missing top-level fields: %+v", parsed)
	}
}

func TestWriteCommitsCSV(t *testing.T) {
	commits := []analytics.CommitDetail{
		{
			RepoName:   "sample-repo",
			SHA:        "abc1234567890",
			AuthoredAt: 1700000000,
			Subject:    `fix: handle "quoted", comma`,
			IsMerge:    false,
			Additions:  42,
			Deletions:  7,
		},
		{
			RepoName:   "sample-repo",
			SHA:        "def9876543210",
			AuthoredAt: 1700003600,
			Subject:    "Merge pull request #1",
			IsMerge:    true,
			Additions:  0,
			Deletions:  0,
		},
	}

	var buf bytes.Buffer
	if err := WriteCommitsCSV(&buf, commits); err != nil {
		t.Fatalf("WriteCommitsCSV failed: %v", err)
	}

	records, err := csv.NewReader(&buf).ReadAll()
	if err != nil {
		t.Fatalf("invalid CSV output: %v", err)
	}
	if len(records) != 3 {
		t.Fatalf("expected 3 CSV rows (header + 2 commits), got %d", len(records))
	}
	expectedHeader := []string{"Repository", "SHA", "DateUTC", "Subject", "IsMerge", "Additions", "Deletions"}
	for i, h := range expectedHeader {
		if records[0][i] != h {
			t.Fatalf("header[%d] = %q, want %q", i, records[0][i], h)
		}
	}
	if records[1][0] != "sample-repo" || records[1][1] != "abc1234567890" || records[1][2] != "2023-11-14T22:13:20Z" ||
		records[1][3] != `fix: handle "quoted", comma` || records[1][4] != "false" || records[1][5] != "42" || records[1][6] != "7" {
		t.Fatalf("unexpected first commit row: %+v", records[1])
	}
	if records[2][4] != "true" {
		t.Fatalf("expected IsMerge=true on second row, got %+v", records[2])
	}
}

func TestWriteReportHTMLSelfContainedAndEscaped(t *testing.T) {
	dash := analytics.DashboardResponse{
		TotalCommits: 2, TotalAdditions: 10, TotalDeletions: 3,
		Contributors: []analytics.ContributorSummary{{Rank: 1, DisplayName: "<Alice>", PrimaryEmail: "alice@example.com", Commits: 2, Additions: 10, Deletions: 3}},
	}
	var buf bytes.Buffer
	if err := WriteReportHTML(&buf, analytics.AnalyticsQuery{RepoIDs: []int64{1}}, dash); err != nil {
		t.Fatalf("WriteReportHTML failed: %v", err)
	}
	html := buf.String()
	if !strings.Contains(html, "<!doctype html>") || !strings.Contains(html, "&lt;Alice&gt;") || !strings.Contains(html, "alice@example.com") {
		t.Fatalf("unexpected HTML report: %s", html)
	}
	if strings.Contains(html, "<script") || strings.Contains(html, "<link") {
		t.Fatalf("HTML report should be self-contained: %s", html)
	}
}

func TestWriteReportXLSX(t *testing.T) {
	dash := analytics.DashboardResponse{Contributors: []analytics.ContributorSummary{{Rank: 1, DisplayName: "Alice", PrimaryEmail: "a@x.com", Commits: 3, Additions: 10, Deletions: 2}}}
	commits := []analytics.CommitDetail{{RepoName: "repo", SHA: "abc", AuthoredAt: 1700000000, Subject: "feat: x", Additions: 5, Deletions: 1}}
	var buf bytes.Buffer
	if err := WriteReportXLSX(&buf, dash, commits); err != nil {
		t.Fatalf("WriteReportXLSX failed: %v", err)
	}
	f, err := excelize.OpenReader(&buf)
	if err != nil {
		t.Fatalf("OpenReader failed: %v", err)
	}
	defer f.Close()
	rows, err := f.GetRows("Summary")
	if err != nil || len(rows) != 2 || rows[1][1] != "Alice" {
		t.Fatalf("unexpected summary rows: %v err=%v", rows, err)
	}
	crows, err := f.GetRows("Commits")
	if err != nil || len(crows) != 2 || crows[1][3] != "feat: x" {
		t.Fatalf("unexpected commits rows: %v err=%v", crows, err)
	}
}
