package exporter

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/krl76/GitCheckCommits/internal/analytics"
	"github.com/xuri/excelize/v2"
)

// WriteSummaryCSV writes a contributor summary table in CSV format to w.
func WriteSummaryCSV(w io.Writer, dash analytics.DashboardResponse) error {
	cw := csv.NewWriter(w)
	if err := cw.Write([]string{"Rank", "Author", "Email", "Commits", "Additions", "Deletions"}); err != nil {
		return err
	}
	for _, c := range dash.Contributors {
		row := []string{
			strconv.Itoa(c.Rank),
			c.DisplayName,
			c.PrimaryEmail,
			strconv.Itoa(c.Commits),
			strconv.Itoa(c.Additions),
			strconv.Itoa(c.Deletions),
		}
		if err := cw.Write(row); err != nil {
			return err
		}
	}
	cw.Flush()
	return cw.Error()
}

// WriteCommitsCSV writes detailed commit rows in CSV format to w.
func WriteCommitsCSV(w io.Writer, commits []analytics.CommitDetail) error {
	cw := csv.NewWriter(w)
	if err := cw.Write([]string{"Repository", "SHA", "DateUTC", "Subject", "IsMerge", "Additions", "Deletions"}); err != nil {
		return err
	}
	for _, c := range commits {
		row := []string{
			c.RepoName,
			c.SHA,
			time.Unix(c.AuthoredAt, 0).UTC().Format(time.RFC3339),
			c.Subject,
			strconv.FormatBool(c.IsMerge),
			strconv.Itoa(c.Additions),
			strconv.Itoa(c.Deletions),
		}
		if err := cw.Write(row); err != nil {
			return err
		}
	}
	cw.Flush()
	return cw.Error()
}

// WriteReportHTML writes a self-contained HTML analytics report to w.
func WriteReportHTML(w io.Writer, q analytics.AnalyticsQuery, dash analytics.DashboardResponse) error {
	var b strings.Builder
	b.WriteString("<!doctype html><html lang=\"en\"><head><meta charset=\"utf-8\"><meta name=\"viewport\" content=\"width=device-width,initial-scale=1\"><title>GitCheckCommits Report</title><style>body{font-family:system-ui,sans-serif;margin:2rem;color:#1f2328;background:#fff}table{border-collapse:collapse;width:100%;margin-top:1.5rem}th,td{border:1px solid #d0d7de;padding:.4rem .6rem;text-align:left;font-size:14px}th{background:#f6f8fa}.cards{display:flex;gap:1rem;flex-wrap:wrap}.card{border:1px solid #d0d7de;border-radius:6px;padding:1rem;min-width:10rem}.muted{color:#59636e;font-size:12px}@media(prefers-color-scheme:dark){body{background:#0d1117;color:#e6edf3}th,td{border-color:#30363d}th{background:#161b22}.card{border-color:#30363d}.muted{color:#8b949e}}</style></head><body>")
	b.WriteString("<h1>GitCheckCommits Report</h1>")
	fmt.Fprintf(&b, "<p class=\"muted\">Generated %s · Repositories: %d</p>", html.EscapeString(time.Now().UTC().Format(time.RFC3339)), len(q.RepoIDs))
	b.WriteString("<div class=\"cards\">")
	fmt.Fprintf(&b, "<div class=\"card\"><div class=\"muted\">Commits</div><strong>%d</strong></div>", dash.TotalCommits)
	fmt.Fprintf(&b, "<div class=\"card\"><div class=\"muted\">Additions</div><strong>%d</strong></div>", dash.TotalAdditions)
	fmt.Fprintf(&b, "<div class=\"card\"><div class=\"muted\">Deletions</div><strong>%d</strong></div>", dash.TotalDeletions)
	fmt.Fprintf(&b, "<div class=\"card\"><div class=\"muted\">Contributors</div><strong>%d</strong></div>", len(dash.Contributors))
	b.WriteString("</div><table><thead><tr><th>#</th><th>Author</th><th>Email</th><th>Commits</th><th>Additions</th><th>Deletions</th></tr></thead><tbody>")
	for _, c := range dash.Contributors {
		fmt.Fprintf(&b, "<tr><td>%d</td><td>%s</td><td>%s</td><td>%d</td><td>%d</td><td>%d</td></tr>", c.Rank, html.EscapeString(c.DisplayName), html.EscapeString(c.PrimaryEmail), c.Commits, c.Additions, c.Deletions)
	}
	b.WriteString("</tbody></table></body></html>")
	_, err := io.WriteString(w, b.String())
	return err
}

func WriteReportXLSX(w io.Writer, dash analytics.DashboardResponse, commits []analytics.CommitDetail) error {
	f := excelize.NewFile()
	defer f.Close()
	summary := "Summary"
	if err := f.SetSheetName("Sheet1", summary); err != nil {
		return err
	}
	head := []any{"Rank", "Author", "Email", "Commits", "Additions", "Deletions"}
	if err := f.SetSheetRow(summary, "A1", &head); err != nil {
		return err
	}
	for i, c := range dash.Contributors {
		row := []any{c.Rank, c.DisplayName, c.PrimaryEmail, c.Commits, c.Additions, c.Deletions}
		cell := fmt.Sprintf("A%d", i+2)
		if err := f.SetSheetRow(summary, cell, &row); err != nil {
			return err
		}
	}
	const commitsSheet = "Commits"
	if _, err := f.NewSheet(commitsSheet); err != nil {
		return err
	}
	commitHead := []any{"Repository", "SHA", "DateUTC", "Subject", "IsMerge", "Additions", "Deletions"}
	if err := f.SetSheetRow(commitsSheet, "A1", &commitHead); err != nil {
		return err
	}
	for i, c := range commits {
		row := []any{c.RepoName, c.SHA, time.Unix(c.AuthoredAt, 0).UTC().Format(time.RFC3339), c.Subject, c.IsMerge, c.Additions, c.Deletions}
		cell := fmt.Sprintf("A%d", i+2)
		if err := f.SetSheetRow(commitsSheet, cell, &row); err != nil {
			return err
		}
	}
	_ = f.SetColWidth(summary, "B", "B", 28)
	_ = f.SetColWidth(summary, "C", "C", 28)
	_ = f.SetColWidth(commitsSheet, "D", "D", 60)
	return f.Write(w)
}

func WriteReportJSON(w io.Writer, q analytics.AnalyticsQuery, dash analytics.DashboardResponse) error {
	payload := map[string]any{
		"exportedAt": time.Now().UTC().Format(time.RFC3339),
		"query":      q,
		"dashboard":  dash,
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(payload)
}
