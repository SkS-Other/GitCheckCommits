package updater

import (
	"archive/tar"
	"archive/zip"
	"bufio"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/krl76/GitCheckCommits/internal/retryhttp"
)

// AppVersion is overridden at build time via -ldflags "-X github.com/krl76/GitCheckCommits/internal/updater.AppVersion=vX.Y.Z".
var AppVersion = "dev"

const (
	DefaultRepo       = "krl76/GitCheckCommits"
	defaultBaseURL    = "https://api.github.com"
	defaultWebBaseURL = "https://github.com"
	checksumsAsset    = "SHA256SUMS.txt"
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

type UpdateProgress struct {
	Stage      string  `json:"stage"` // "downloading" | "verifying" | "installing" | "done" | "error"
	Downloaded int64   `json:"downloaded"`
	Total      int64   `json:"total"`
	Percent    float64 `json:"percent"`
	Message    string  `json:"message"`
}

type Client struct {
	BaseURL    string
	WebBaseURL string
	Token      string
	HTTPClient *http.Client
	Repo       string
}

func (c *Client) baseURL() string {
	if c != nil && strings.TrimSpace(c.BaseURL) != "" {
		return strings.TrimRight(strings.TrimSpace(c.BaseURL), "/")
	}
	return defaultBaseURL
}

func (c *Client) webBaseURL() string {
	if c != nil && strings.TrimSpace(c.WebBaseURL) != "" {
		return strings.TrimRight(strings.TrimSpace(c.WebBaseURL), "/")
	}
	return defaultWebBaseURL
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
	return retryhttp.NewClient(30 * time.Second)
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
	req.Header.Set("Accept-Encoding", "identity")
	if c != nil && strings.TrimSpace(c.Token) != "" {
		req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(c.Token))
	}

	resp, err := c.httpClient().Do(req)
	if err != nil {
		return UpdateInfo{}, fmt.Errorf("failed to check for updates: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusTooManyRequests {
		return c.checkForUpdateViaRedirect(ctx, currentVersion)
	}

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

func (c *Client) checkForUpdateViaRedirect(ctx context.Context, currentVersion string) (UpdateInfo, error) {
	webBase := c.webBaseURL()
	repo := c.repo()
	latestURL := fmt.Sprintf("%s/%s/releases/latest", webBase, repo)

	baseClient := c.httpClient()
	redirectClient := *baseClient
	redirectClient.CheckRedirect = func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, latestURL, nil)
	if err != nil {
		return UpdateInfo{}, err
	}
	req.Header.Set("User-Agent", "GitCheckCommits")
	req.Header.Set("Accept-Encoding", "identity")

	resp, err := redirectClient.Do(req)
	if err != nil {
		return UpdateInfo{}, fmt.Errorf("failed to check for updates via redirect: %w", err)
	}
	defer resp.Body.Close()

	location := resp.Header.Get("Location")
	idx := strings.Index(location, "/tag/")
	if idx == -1 {
		return UpdateInfo{}, fmt.Errorf("update redirect check failed with HTTP %d: missing release tag in Location %q", resp.StatusCode, location)
	}

	tag := location[idx+len("/tag/"):]
	if q := strings.IndexAny(tag, "?#"); q != -1 {
		tag = tag[:q]
	}
	tag = strings.TrimRight(strings.TrimSpace(tag), "/")
	if tag == "" {
		return UpdateInfo{}, fmt.Errorf("update redirect check failed: empty release tag in Location %q", location)
	}

	wantAsset := ExpectedAssetName(runtime.GOOS, runtime.GOARCH)
	assetURL := ""
	if wantAsset != "" {
		assetURL = fmt.Sprintf("%s/%s/releases/download/%s/%s", webBase, repo, tag, wantAsset)
	}

	info := UpdateInfo{
		Available:      currentVersion != "" && currentVersion != "dev" && CompareSemver(currentVersion, tag) < 0,
		CurrentVersion: currentVersion,
		LatestVersion:  tag,
		ReleaseURL:     fmt.Sprintf("%s/%s/releases/tag/%s", webBase, repo, tag),
		AssetName:      wantAsset,
		AssetURL:       assetURL,
		ChecksumsURL:   fmt.Sprintf("%s/%s/releases/download/%s/%s", webBase, repo, tag, checksumsAsset),
	}
	return info, nil
}

func (c *Client) DownloadAndVerify(ctx context.Context, assetURL, checksumsURL, assetName, destPath string) error {
	return c.DownloadAndVerifyWithProgress(ctx, assetURL, checksumsURL, assetName, destPath, nil)
}

func (c *Client) DownloadAndVerifyWithProgress(ctx context.Context, assetURL, checksumsURL, assetName, destPath string, onProgress func(UpdateProgress)) error {
	if err := os.MkdirAll(filepath.Dir(destPath), 0o755); err != nil {
		return err
	}

	emit := func(p UpdateProgress) {
		if onProgress != nil {
			onProgress(p)
		}
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, assetURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "GitCheckCommits")
	req.Header.Set("Accept-Encoding", "identity")

	emit(UpdateProgress{
		Stage:      "downloading",
		Downloaded: 0,
		Total:      0,
		Percent:    0,
		Message:    "Connecting...",
	})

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

	total := resp.ContentLength
	h := sha256.New()
	mw := io.MultiWriter(f, h)

	buf := make([]byte, 32*1024)
	var downloaded int64
	lastEmit := time.Time{}

	if total > 0 {
		emit(UpdateProgress{
			Stage:      "downloading",
			Downloaded: 0,
			Total:      total,
			Percent:    0,
			Message:    "Downloading update...",
		})
	}

	calcPercent := func(done, tot int64) float64 {
		if tot <= 0 {
			return 0
		}
		pct := float64(done) * 100.0 / float64(tot)
		if pct < 0 {
			return 0
		}
		if pct > 100 {
			return 100
		}
		return pct
	}

	var copyErr error
	for {
		n, readErr := resp.Body.Read(buf)
		if n > 0 {
			if _, wErr := mw.Write(buf[:n]); wErr != nil {
				copyErr = wErr
				break
			}
			downloaded += int64(n)
			now := time.Now()
			if lastEmit.IsZero() || now.Sub(lastEmit) >= 80*time.Millisecond {
				lastEmit = now
				emit(UpdateProgress{
					Stage:      "downloading",
					Downloaded: downloaded,
					Total:      total,
					Percent:    calcPercent(downloaded, total),
					Message:    "Downloading update...",
				})
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			copyErr = readErr
			break
		}
	}

	closeErr := f.Close()
	if copyErr != nil {
		_ = os.Remove(destPath)
		return fmt.Errorf("failed to write update file: %w", copyErr)
	}
	if closeErr != nil {
		_ = os.Remove(destPath)
		return fmt.Errorf("failed to close update file: %w", closeErr)
	}

	finalTotal := total
	if finalTotal < downloaded {
		finalTotal = downloaded
	}
	emit(UpdateProgress{
		Stage:      "downloading",
		Downloaded: downloaded,
		Total:      finalTotal,
		Percent:    100,
		Message:    "Download complete",
	})

	if strings.TrimSpace(checksumsURL) == "" {
		return nil
	}

	emit(UpdateProgress{
		Stage:      "verifying",
		Downloaded: downloaded,
		Total:      finalTotal,
		Percent:    100,
		Message:    "Verifying checksum...",
	})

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
	req.Header.Set("Accept-Encoding", "identity")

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

func findAppBundle(exePath string) (string, error) {
	dir := filepath.Dir(filepath.Clean(exePath))
	for {
		if strings.HasSuffix(strings.ToLower(filepath.Base(dir)), ".app") {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("executable %q is not inside a .app bundle", exePath)
		}
		dir = parent
	}
}

func extractZip(zipPath, destDir string) error {
	r, err := zip.OpenReader(zipPath)
	if err != nil {
		return fmt.Errorf("failed to open zip archive: %w", err)
	}
	defer r.Close()

	cleanDest := filepath.Clean(destDir)
	if err := os.MkdirAll(cleanDest, 0o755); err != nil {
		return fmt.Errorf("failed to create extract directory: %w", err)
	}

	for _, f := range r.File {
		targetPath := filepath.Join(cleanDest, filepath.FromSlash(f.Name))
		rel, err := filepath.Rel(cleanDest, targetPath)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
			return fmt.Errorf("unsafe zip entry path: %q", f.Name)
		}

		mode := f.Mode()
		if mode&os.ModeSymlink != 0 {
			if err := os.MkdirAll(filepath.Dir(targetPath), 0o755); err != nil {
				return err
			}
			rc, err := f.Open()
			if err != nil {
				return err
			}
			linkTarget, err := io.ReadAll(rc)
			_ = rc.Close()
			if err != nil {
				return err
			}
			_ = os.Remove(targetPath)
			if err := os.Symlink(string(linkTarget), targetPath); err != nil {
				return fmt.Errorf("failed to create symlink %q: %w", targetPath, err)
			}
			continue
		}

		if f.FileInfo().IsDir() {
			dirMode := mode.Perm()
			if dirMode == 0 {
				dirMode = 0o755
			}
			if err := os.MkdirAll(targetPath, dirMode|0o700); err != nil {
				return err
			}
			continue
		}

		if err := os.MkdirAll(filepath.Dir(targetPath), 0o755); err != nil {
			return err
		}

		fileMode := mode.Perm()
		if fileMode == 0 {
			fileMode = 0o644
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		out, err := os.OpenFile(targetPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, fileMode)
		if err != nil {
			_ = rc.Close()
			return err
		}
		_, copyErr := io.Copy(out, rc)
		closeErr := out.Close()
		_ = rc.Close()
		if copyErr != nil {
			return copyErr
		}
		if closeErr != nil {
			return closeErr
		}
	}

	return nil
}

func findExtractedAppBundle(extractDir string) (string, error) {
	var preferred string
	var first string

	err := filepath.WalkDir(extractDir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			return nil
		}
		name := d.Name()
		if strings.HasSuffix(strings.ToLower(name), ".app") {
			if strings.EqualFold(name, "GitCheckCommits.app") {
				preferred = path
				return filepath.SkipAll
			}
			if first == "" {
				first = path
			}
			return filepath.SkipDir
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	if preferred != "" {
		return preferred, nil
	}
	if first != "" {
		return first, nil
	}
	return "", fmt.Errorf("no .app bundle found in extracted archive")
}

func isAppTranslocatedPath(path string) bool {
	return strings.Contains(filepath.ToSlash(path), "/AppTranslocation/")
}

func isDirWritable(dir string) bool {
	f, err := os.CreateTemp(dir, ".gcc-write-test-*")
	if err != nil {
		return false
	}
	name := f.Name()
	_ = f.Close()
	_ = os.Remove(name)
	return true
}

func resolveMacOSInstallTarget(appBundlePath, systemAppsDir, homeDir string) (string, error) {
	if !isAppTranslocatedPath(appBundlePath) {
		return appBundlePath, nil
	}

	targetDir := systemAppsDir
	if !isDirWritable(targetDir) {
		if strings.TrimSpace(homeDir) == "" {
			return "", fmt.Errorf("cannot determine writable Applications directory for translocated app")
		}
		targetDir = filepath.Join(homeDir, "Applications")
		if err := os.MkdirAll(targetDir, 0o755); err != nil {
			return "", fmt.Errorf("failed to create user Applications directory: %w", err)
		}
	}
	return filepath.Join(targetDir, filepath.Base(appBundlePath)), nil
}

// ApplyMacOSUpdate extracts a zipped .app bundle into tmpDir/extract and
// atomically replaces the enclosing .app bundle of currentExe with rollback.
// If running from a read-only macOS AppTranslocation mount, it installs into
// /Applications (or ~/Applications if /Applications is not writable).
func ApplyMacOSUpdate(currentExe, zipPath, tmpDir string) (string, error) {
	appBundlePath, err := findAppBundle(currentExe)
	if err != nil {
		return "", err
	}

	extractDir := filepath.Join(tmpDir, "extract")
	if err := extractZip(zipPath, extractDir); err != nil {
		return "", err
	}

	newBundle, err := findExtractedAppBundle(extractDir)
	if err != nil {
		return "", err
	}

	if isAppTranslocatedPath(appBundlePath) {
		homeDir, _ := os.UserHomeDir()
		targetBundle, err := resolveMacOSInstallTarget(appBundlePath, "/Applications", homeDir)
		if err != nil {
			return "", err
		}

		oldBundle := targetBundle + ".old"
		_ = os.RemoveAll(oldBundle)

		movedOld := false
		if _, statErr := os.Stat(targetBundle); statErr == nil {
			if err := os.Rename(targetBundle, oldBundle); err != nil {
				return "", fmt.Errorf("failed to move existing app bundle: %w", err)
			}
			movedOld = true
		}

		if err := os.Rename(newBundle, targetBundle); err != nil {
			if movedOld {
				_ = os.Rename(oldBundle, targetBundle)
			}
			return "", fmt.Errorf("failed to install new app bundle: %w", err)
		}

		if runtime.GOOS == "darwin" {
			_ = exec.Command("xattr", "-dr", "com.apple.quarantine", targetBundle).Run()
		}

		return targetBundle, nil
	}

	oldBundle := appBundlePath + ".old"
	_ = os.RemoveAll(oldBundle)

	if err := os.Rename(appBundlePath, oldBundle); err != nil {
		return "", fmt.Errorf("failed to move current app bundle: %w", err)
	}
	if err := os.Rename(newBundle, appBundlePath); err != nil {
		_ = os.Rename(oldBundle, appBundlePath)
		return "", fmt.Errorf("failed to place new app bundle: %w", err)
	}

	if runtime.GOOS == "darwin" {
		_ = exec.Command("xattr", "-dr", "com.apple.quarantine", appBundlePath).Run()
	}

	return appBundlePath, nil
}

// ApplyLinuxUpdate extracts the GitCheckCommits binary from a .tar.gz archive
// and replaces currentExe atomically using the same .old rename + rollback logic.
func ApplyLinuxUpdate(currentExe, tarGzPath, tmpDir string) error {
	f, err := os.Open(tarGzPath)
	if err != nil {
		return fmt.Errorf("failed to open tar.gz archive: %w", err)
	}
	defer f.Close()

	gzr, err := gzip.NewReader(f)
	if err != nil {
		return fmt.Errorf("failed to read gzip stream: %w", err)
	}
	defer gzr.Close()

	tr := tar.NewReader(gzr)
	if err := os.MkdirAll(tmpDir, 0o755); err != nil {
		return fmt.Errorf("failed to create temp directory: %w", err)
	}

	extractedPath := filepath.Join(tmpDir, "GitCheckCommits.new")
	found := false
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("failed to read tar archive: %w", err)
		}
		if hdr.Typeflag != tar.TypeReg && hdr.Typeflag != tar.TypeRegA {
			continue
		}
		if filepath.Base(hdr.Name) != "GitCheckCommits" {
			continue
		}
		out, err := os.OpenFile(extractedPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
		if err != nil {
			return fmt.Errorf("failed to create extracted binary: %w", err)
		}
		_, copyErr := io.Copy(out, tr)
		closeErr := out.Close()
		if copyErr != nil {
			_ = os.Remove(extractedPath)
			return fmt.Errorf("failed to extract binary: %w", copyErr)
		}
		if closeErr != nil {
			_ = os.Remove(extractedPath)
			return fmt.Errorf("failed to close extracted binary: %w", closeErr)
		}
		found = true
		break
	}
	if !found {
		return fmt.Errorf("GitCheckCommits binary not found in archive")
	}

	return ApplyWindowsUpdate(currentExe, extractedPath)
}

type updateTrial struct {
	Attempt int `json:"attempt"`
}

func trialMarkerPath(installPath string) string {
	return installPath + ".trial"
}

// InstalledPath resolves the path that owns update backups: the .app bundle on
// macOS when available, otherwise the executable itself.
func InstalledPath(exe string) string {
	if appDir, err := findAppBundle(exe); err == nil {
		return appDir
	}
	return filepath.Clean(exe)
}

// BeginUpdateTrial records a pending update before launching the new build.
func BeginUpdateTrial(installPath string) error {
	data, err := json.Marshal(updateTrial{Attempt: 0})
	if err != nil {
		return err
	}
	if err := os.WriteFile(trialMarkerPath(installPath), data, 0o600); err != nil {
		return fmt.Errorf("failed to write update trial marker: %w", err)
	}
	return nil
}

// RollbackUpdate restores the previous install from the .old backup and clears the trial marker.
func RollbackUpdate(installPath string) error {
	backupPath := installPath + ".old"
	if _, err := os.Stat(backupPath); err != nil {
		return fmt.Errorf("update backup not found: %w", err)
	}
	failedPath := installPath + ".failed"
	_ = os.RemoveAll(failedPath)
	if err := os.Rename(installPath, failedPath); err != nil {
		return fmt.Errorf("failed to move failed update aside: %w", err)
	}
	if err := os.Rename(backupPath, installPath); err != nil {
		_ = os.Rename(failedPath, installPath)
		return fmt.Errorf("failed to restore previous version: %w", err)
	}
	_ = os.RemoveAll(failedPath)
	_ = os.Remove(trialMarkerPath(installPath))
	return nil
}

// HandleUpdateStartup returns rolledBack=true when the previous launch after an
// update failed to reach confirmation and the backup was restored.
func HandleUpdateStartup(installPath string) (rolledBack bool, err error) {
	markerPath := trialMarkerPath(installPath)
	data, err := os.ReadFile(markerPath)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}
	var trial updateTrial
	if err := json.Unmarshal(data, &trial); err != nil {
		return false, fmt.Errorf("invalid update trial marker: %w", err)
	}
	if trial.Attempt >= 1 {
		if err := RollbackUpdate(installPath); err != nil {
			return false, err
		}
		return true, nil
	}
	trial.Attempt = 1
	updated, err := json.Marshal(trial)
	if err != nil {
		return false, err
	}
	if err := os.WriteFile(markerPath, updated, 0o600); err != nil {
		return false, fmt.Errorf("failed to update trial marker: %w", err)
	}
	return false, nil
}

// ConfirmUpdateStartup marks the updated build as healthy and removes backup files.
func ConfirmUpdateStartup(installPath string) error {
	if err := os.Remove(trialMarkerPath(installPath)); err != nil && !os.IsNotExist(err) {
		return err
	}
	_ = os.RemoveAll(installPath + ".old")
	_ = os.RemoveAll(installPath + ".failed")
	return nil
}

// CleanupOldWindowsBinary removes staging directories and stale backups when no
// update trial is pending.
func CleanupOldWindowsBinary() {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	installPath := InstalledPath(exe)
	if _, statErr := os.Stat(trialMarkerPath(installPath)); os.IsNotExist(statErr) {
		oldPath := installPath + ".old"
		for i := 0; i < 5; i++ {
			err := os.RemoveAll(oldPath)
			if err == nil || os.IsNotExist(err) {
				break
			}
			time.Sleep(500 * time.Millisecond)
		}
	}

	dirsToClean := []string{filepath.Dir(exe)}
	if appBundle, err := findAppBundle(exe); err == nil {
		_ = os.RemoveAll(appBundle + ".old")
		dirsToClean = append(dirsToClean, filepath.Dir(appBundle))
	}

	for _, dir := range dirsToClean {
		for _, pattern := range []string{"gcc-update-*", "gitcheckcommits-update-*"} {
			if matches, err := filepath.Glob(filepath.Join(dir, pattern)); err == nil {
				for _, m := range matches {
					_ = os.RemoveAll(m)
				}
			}
		}
	}
}
