package main

import (
	"archive/zip"
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"github.com/krl76/GitCheckCommits/internal/analytics"
	"github.com/krl76/GitCheckCommits/internal/exporter"
	"github.com/krl76/GitCheckCommits/internal/updater"
)

func (a *App) ExportCSV(q analytics.AnalyticsQuery, mode string) (string, error) {
	if len(q.RepoIDs) == 0 {
		return "", fmt.Errorf("no repositories selected for export")
	}
	defaultName := "contributors-summary.csv"
	if mode == "commits" {
		defaultName = "contributors-commits.csv"
	}
	var buf bytes.Buffer
	if mode == "commits" {
		all, err := a.analytics.ListCommitDetails(a.ctx, q)
		if err != nil {
			return "", err
		}
		if err := exporter.WriteCommitsCSV(&buf, all); err != nil {
			return "", err
		}
	} else {
		dash, err := a.analytics.GetDashboard(a.ctx, q)
		if err != nil {
			return "", err
		}
		if err := exporter.WriteSummaryCSV(&buf, dash); err != nil {
			return "", err
		}
	}
	outPath, err := a.saveDialog(defaultName, "*.csv")
	if err != nil || outPath == "" {
		return "", err
	}
	if err := os.WriteFile(outPath, buf.Bytes(), 0o644); err != nil {
		return "", err
	}
	return outPath, nil
}

func (a *App) ExportDiagnostics() (string, error) {
	outPath, err := a.saveDialog("gitcheckcommits-diagnostics.zip", "*.zip")
	if err != nil || outPath == "" {
		return "", err
	}
	dataDir := a.dataDir
	if dataDir == "" {
		cfgDir, cfgErr := os.UserConfigDir()
		if cfgErr != nil {
			cfgDir = "."
		}
		dataDir = filepath.Join(cfgDir, "GitCheckCommits")
	}
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	summary := fmt.Sprintf("version: %s\nos: %s/%s\ngo: %s\ndataDir: %s\n", updater.AppVersion, runtime.GOOS, runtime.GOARCH, runtime.Version(), dataDir)
	if a.runner != nil {
		ctx := a.ctx
		if ctx == nil {
			ctx = context.Background()
		}
		gitStatus := a.runner.CheckGit(ctx)
		summary += fmt.Sprintf("gitAvailable: %v\ngitVersion: %s\ngitPath: %s\n", gitStatus.Available, gitStatus.Version, gitStatus.BinaryPath)
	}
	summaryFile, err := zw.Create("summary.txt")
	if err != nil {
		return "", err
	}
	if _, err := summaryFile.Write([]byte(summary)); err != nil {
		return "", err
	}
	logsDir := filepath.Join(dataDir, "logs")
	if entries, readErr := os.ReadDir(logsDir); readErr == nil {
		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}
			name := entry.Name()
			content, err := os.ReadFile(filepath.Join(logsDir, name))
			if err != nil {
				continue
			}
			f, err := zw.Create("logs/" + name)
			if err != nil {
				return "", err
			}
			if _, err := f.Write(content); err != nil {
				return "", err
			}
		}
	}
	if err := zw.Close(); err != nil {
		return "", err
	}
	if err := os.WriteFile(outPath, buf.Bytes(), 0o600); err != nil {
		return "", err
	}
	return outPath, nil
}

func (a *App) ExportJSON(q analytics.AnalyticsQuery) (string, error) {
	if len(q.RepoIDs) == 0 {
		return "", fmt.Errorf("no repositories selected for export")
	}
	dash, err := a.analytics.GetDashboard(a.ctx, q)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	if err := exporter.WriteReportJSON(&buf, q, dash); err != nil {
		return "", err
	}
	outPath, err := a.saveDialog("contributors-report.json", "*.json")
	if err != nil || outPath == "" {
		return "", err
	}
	if err := os.WriteFile(outPath, buf.Bytes(), 0o644); err != nil {
		return "", err
	}
	return outPath, nil
}

func (a *App) ExportXLSX(q analytics.AnalyticsQuery) (string, error) {
	if len(q.RepoIDs) == 0 {
		return "", fmt.Errorf("no repositories selected for export")
	}
	dash, err := a.analytics.GetDashboard(a.ctx, q)
	if err != nil {
		return "", err
	}
	commits, err := a.analytics.ListCommitDetails(a.ctx, q)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	if err := exporter.WriteReportXLSX(&buf, dash, commits); err != nil {
		return "", err
	}
	outPath, err := a.saveDialog("contributors-report.xlsx", "*.xlsx")
	if err != nil || outPath == "" {
		return "", err
	}
	if err := os.WriteFile(outPath, buf.Bytes(), 0o644); err != nil {
		return "", err
	}
	return outPath, nil
}

func (a *App) ExportHTML(q analytics.AnalyticsQuery) (string, error) {
	dash, err := a.analytics.GetDashboard(a.ctx, q)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	if err := exporter.WriteReportHTML(&buf, q, dash); err != nil {
		return "", err
	}
	outPath, err := a.saveDialog("contributors-report.html", "*.html")
	if err != nil || outPath == "" {
		return "", err
	}
	if err := os.WriteFile(outPath, buf.Bytes(), 0o644); err != nil {
		return "", err
	}
	return outPath, nil
}
