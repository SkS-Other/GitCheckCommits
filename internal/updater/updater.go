package updater

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// AppVersion is overridden at build time via -ldflags "-X github.com/krl76/GitCheckCommits/internal/updater.AppVersion=vX.Y.Z".
var AppVersion = "dev"

const (
	DefaultRepo    = "krl76/GitCheckCommits"
	defaultBaseURL = "https://api.github.com"
	checksumsAsset = "SHA256SUMS.txt"
)

type UpdateInfo struct {
	Available      bool   `json:"available"`
	CurrentVersion string `json:"currentVersion"`
	LatestVersion  string `json:"latestVersion"`
	ReleaseURL     string `json:"releaseUrl"`
	ReleaseNotes   string `json:"releaseNotes"`
	AssetName      string `json:"assetName"`
	AssetURL       string `json:"assetUrl"`
	ChecksumsURL   string `json:"checksumsUrl"`
	PublishedAt    string `json:"publishedAt"`
}

type Client struct {
	BaseURL    string
	HTTPClient *http.Client
	Repo       string
}

func (c *Client) baseURL() string {
	if c != nil && strings.TrimSpace(c.BaseURL) != "" {
		return strings.TrimRight(strings.TrimSpace(c.BaseURL), "/")
	}
	return defaultBaseURL
}

func (c *Client) repo() string {
	if c != nil && strings.TrimSpace(c.Repo) != "" {
		return strings.Trim(strings.TrimSpace(c.Repo), "/")
	}
	return DefaultRepo
}

func (c *Client) httpClient() *http.Client {
	if c != nil && c.HTTPClient != nil {
		return c.HTTPClient
	}
	return &http.Client{Timeout: 30 * time.Second}
}

// CompareSemver trims leading v/V, ignores prerelease and build metadata,
// and compares numeric major.minor.patch. Returns -1, 0, or 1.
func CompareSemver(a, b string) int {
	pa := parseSemverParts(a)
	pb := parseSemverParts(b)
	for i := 0; i < 3; i++ {
		if pa[i] < pb[i] {
			return -1
		}
		if pa[i] > pb[i] {
			return 1
		}
	}
	return 0
}

func parseSemverParts(v string) [3]int {
	var parts [3]int
	s := strings.TrimSpace(v)
	s = strings.TrimLeft(s, "vV")
	if idx := strings.IndexByte(s, '+'); idx != -1 {
		s = s[:idx]
	}
	if idx := strings.IndexByte(s, '-'); idx != -1 {
		s = s[:idx]
	}
	fields := strings.Split(s, ".")
	for i := 0; i < 3 && i < len(fields); i++ {
		n, err := strconv.Atoi(strings.TrimSpace(fields[i]))
		if err != nil || n < 0 {
			n = 0
		}
		parts[i] = n
	}
	return parts
}

func ExpectedAssetName(goos, goarch string) string {
	switch goos {
	case "windows":
		return "GitCheckCommits-windows-amd64.exe"
	case "darwin":
		return "GitCheckCommits-macos-universal.zip"
	case "linux":
		return "GitCheckCommits-linux-amd64.tar.gz"
	default:
		return ""
	}
}

type githubRelease struct {
	TagName     string        `json:"tag_name"`
	HTMLURL     string        `json:"html_url"`
	Body        string        `json:"body"`
	PublishedAt string        `json:"published_at"`
	Assets      []githubAsset `json:"assets"`
}

type githubAsset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
}

func (c *Client) CheckForUpdate(ctx context.Context, currentVersion string) (UpdateInfo, error) {
	url := fmt.Sprintf("%s/repos/%s/releases/latest", c.baseURL(), c.repo())
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return UpdateInfo{}, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "GitCheckCommits")

	resp, err := c.httpClient().Do(req)
	if err != nil {
		return UpdateInfo{}, fmt.Errorf("failed to check for updates: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return UpdateInfo{}, fmt.Errorf("update check failed with HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	var rel githubRelease
	if err := json.NewDecoder(resp.Body).Decode(&rel); err != nil {
		return UpdateInfo{}, fmt.Errorf("failed to decode release response: %w", err)
	}

	wantAsset := ExpectedAssetName(runtime.GOOS, runtime.GOARCH)
	info := UpdateInfo{
		CurrentVersion: currentVersion,
		LatestVersion:  rel.TagName,
		ReleaseURL:     rel.HTMLURL,
		ReleaseNotes:   rel.Body,
		AssetName:      wantAsset,
		PublishedAt:    rel.PublishedAt,
	}

	for _, asset := range rel.Assets {
		if wantAsset != "" && asset.Name == wantAsset {
			info.AssetURL = asset.BrowserDownloadURL
		}
		if asset.Name == checksumsAsset {
			info.ChecksumsURL = asset.BrowserDownloadURL
		}
	}

	if currentVersion == "" || currentVersion == "dev" {
		info.Available = false
	} else {
		info.Available = CompareSemver(currentVersion, rel.TagName) < 0
	}

	return info, nil
}

func (c *Client) DownloadAndVerify(ctx context.Context, assetURL, checksumsURL, assetName, destPath string) error {
	if err := os.MkdirAll(filepath.Dir(destPath), 0o755); err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, assetURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "GitCheckCommits")

	resp, err := c.httpClient().Do(req)
	if err != nil {
		return fmt.Errorf("failed to download update: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("update download failed with HTTP %d", resp.StatusCode)
	}

	f, err := os.Create(destPath)
	if err != nil {
		return err
	}
	h := sha256.New()
	_, copyErr := io.Copy(io.MultiWriter(f, h), resp.Body)
	closeErr := f.Close()
	if copyErr != nil {
		_ = os.Remove(destPath)
		return fmt.Errorf("failed to write update file: %w", copyErr)
	}
	if closeErr != nil {
		_ = os.Remove(destPath)
		return fmt.Errorf("failed to close update file: %w", closeErr)
	}

	if strings.TrimSpace(checksumsURL) == "" {
		return nil
	}

	expectedHash, err := c.fetchExpectedChecksum(ctx, checksumsURL, assetName)
	if err != nil {
		_ = os.Remove(destPath)
		return err
	}

	actualHash := hex.EncodeToString(h.Sum(nil))
	if !strings.EqualFold(expectedHash, actualHash) {
		_ = os.Remove(destPath)
		return fmt.Errorf("checksum mismatch for %s: expected %s, got %s", assetName, expectedHash, actualHash)
	}

	return nil
}

func (c *Client) fetchExpectedChecksum(ctx context.Context, checksumsURL, assetName string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, checksumsURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "GitCheckCommits")

	resp, err := c.httpClient().Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to download checksums: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("checksums download failed with HTTP %d", resp.StatusCode)
	}

	scanner := bufio.NewScanner(resp.Body)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 2 {
			continue
		}
		sum := strings.TrimSpace(fields[0])
		name := strings.TrimPrefix(strings.TrimSpace(fields[1]), "*")
		if name == assetName || filepath.Base(name) == assetName {
			return sum, nil
		}
	}
	if err := scanner.Err(); err != nil {
		return "", fmt.Errorf("failed to read checksums: %w", err)
	}
	return "", fmt.Errorf("checksum entry not found for %s", assetName)
}

func ApplyWindowsUpdate(exePath, newExePath string) error {
	oldPath := exePath + ".old"
	_ = os.Remove(oldPath)
	if err := os.Rename(exePath, oldPath); err != nil {
		return fmt.Errorf("failed to move current executable: %w", err)
	}
	if err := os.Rename(newExePath, exePath); err != nil {
		_ = os.Rename(oldPath, exePath)
		return fmt.Errorf("failed to place new executable: %w", err)
	}
	return nil
}

// CleanupOldWindowsBinary removes a leftover .old executable and any empty
// gcc-update-* staging directories left behind by a prior update.
func CleanupOldWindowsBinary() {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	oldPath := exe + ".old"
	for i := 0; i < 5; i++ {
		err := os.Remove(oldPath)
		if err == nil || os.IsNotExist(err) {
			break
		}
		time.Sleep(500 * time.Millisecond)
	}
	if matches, err := filepath.Glob(filepath.Join(filepath.Dir(exe), "gcc-update-*")); err == nil {
		for _, m := range matches {
			_ = os.RemoveAll(m)
		}
	}
}
