package updater

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestCompareSemver(t *testing.T) {
	tests := []struct {
		name string
		a    string
		b    string
		want int
	}{
		{name: "equal plain", a: "1.2.3", b: "1.2.3", want: 0},
		{name: "equal with v prefix", a: "v1.2.3", b: "1.2.3", want: 0},
		{name: "equal with uppercase V", a: "V2.0.0", b: "v2.0.0", want: 0},
		{name: "patch bump", a: "v1.2.3", b: "v1.2.4", want: -1},
		{name: "minor bump", a: "1.2.9", b: "1.3.0", want: -1},
		{name: "major bump", a: "1.9.9", b: "2.0.0", want: -1},
		{name: "downgrade patch", a: "1.2.4", b: "1.2.3", want: 1},
		{name: "downgrade minor", a: "1.4.0", b: "1.3.9", want: 1},
		{name: "ignores prerelease", a: "v1.2.3-beta.1", b: "1.2.3", want: 0},
		{name: "ignores build metadata", a: "1.2.3+build.42", b: "v1.2.3", want: 0},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := CompareSemver(tc.a, tc.b); got != tc.want {
				t.Errorf("CompareSemver(%q, %q) = %d, want %d", tc.a, tc.b, got, tc.want)
			}
		})
	}
}

func TestCheckForUpdate(t *testing.T) {
	expectedAsset := ExpectedAssetName(runtime.GOOS, runtime.GOARCH)

	makeServer := func(status int, rel githubRelease) *httptest.Server {
		return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/repos/krl76/GitCheckCommits/releases/latest" {
				t.Errorf("unexpected path: %s", r.URL.Path)
			}
			if got := r.Header.Get("Accept"); got != "application/vnd.github+json" {
				t.Errorf("unexpected Accept header: %q", got)
			}
			if got := r.Header.Get("User-Agent"); got != "GitCheckCommits" {
				t.Errorf("unexpected User-Agent header: %q", got)
			}
			w.WriteHeader(status)
			if status == http.StatusOK {
				_ = json.NewEncoder(w).Encode(rel)
			} else {
				_, _ = w.Write([]byte(`{"message":"error"}`))
			}
		}))
	}

	rel := githubRelease{
		TagName:     "v1.5.0",
		HTMLURL:     "https://github.com/krl76/GitCheckCommits/releases/tag/v1.5.0",
		Body:        "Release notes here",
		PublishedAt: "2026-12-01T00:00:00Z",
		Assets: []githubAsset{
			{Name: expectedAsset, BrowserDownloadURL: "https://example.com/" + expectedAsset},
			{Name: "SHA256SUMS.txt", BrowserDownloadURL: "https://example.com/SHA256SUMS.txt"},
		},
	}

	t.Run("newer available", func(t *testing.T) {
		srv := makeServer(http.StatusOK, rel)
		defer srv.Close()

		c := &Client{BaseURL: srv.URL, HTTPClient: srv.Client()}
		info, err := c.CheckForUpdate(context.Background(), "v1.4.0")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !info.Available {
			t.Fatalf("expected Available=true, got false")
		}
		if info.LatestVersion != "v1.5.0" {
			t.Errorf("LatestVersion = %q, want v1.5.0", info.LatestVersion)
		}
		if info.AssetName != expectedAsset {
			t.Errorf("AssetName = %q, want %q", info.AssetName, expectedAsset)
		}
		if info.AssetURL != "https://example.com/"+expectedAsset {
			t.Errorf("AssetURL = %q", info.AssetURL)
		}
		if info.ChecksumsURL != "https://example.com/SHA256SUMS.txt" {
			t.Errorf("ChecksumsURL = %q", info.ChecksumsURL)
		}
	})

	t.Run("already latest", func(t *testing.T) {
		srv := makeServer(http.StatusOK, rel)
		defer srv.Close()

		c := &Client{BaseURL: srv.URL, HTTPClient: srv.Client()}
		info, err := c.CheckForUpdate(context.Background(), "v1.5.0")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if info.Available {
			t.Fatalf("expected Available=false, got true")
		}
	})

	t.Run("dev version disables nagging", func(t *testing.T) {
		srv := makeServer(http.StatusOK, rel)
		defer srv.Close()

		c := &Client{BaseURL: srv.URL, HTTPClient: srv.Client()}
		info, err := c.CheckForUpdate(context.Background(), "dev")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if info.Available {
			t.Fatalf("expected Available=false for dev version")
		}
		if info.LatestVersion != "v1.5.0" || info.ReleaseURL != rel.HTMLURL {
			t.Fatalf("expected latest version and release URL to still be returned, got %+v", info)
		}
	})

	t.Run("http 404 error", func(t *testing.T) {
		srv := makeServer(http.StatusNotFound, rel)
		defer srv.Close()

		c := &Client{BaseURL: srv.URL, HTTPClient: srv.Client()}
		if _, err := c.CheckForUpdate(context.Background(), "v1.0.0"); err == nil {
			t.Fatal("expected error for HTTP 404")
		}
	})

	t.Run("http 403 error without valid redirect", func(t *testing.T) {
		srv := makeServer(http.StatusForbidden, rel)
		defer srv.Close()
		webSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusForbidden)
		}))
		defer webSrv.Close()

		c := &Client{BaseURL: srv.URL, WebBaseURL: webSrv.URL, HTTPClient: srv.Client()}
		if _, err := c.CheckForUpdate(context.Background(), "v1.0.0"); err == nil {
			t.Fatal("expected error for HTTP 403 without redirect")
		}
	})
}

func TestCheckForUpdateRateLimitRedirectFallback(t *testing.T) {
	expectedAsset := ExpectedAssetName(runtime.GOOS, runtime.GOARCH)

	for _, status := range []int{http.StatusForbidden, http.StatusTooManyRequests} {
		t.Run(fmt.Sprintf("http_%d_falls_back_to_redirect", status), func(t *testing.T) {
			var webBase string
			apiSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/repos/krl76/GitCheckCommits/releases/latest" {
					t.Errorf("unexpected API path: %s", r.URL.Path)
				}
				if got := r.Header.Get("Authorization"); got != "Bearer ghp_testtoken" {
					t.Errorf("unexpected Authorization header: %q", got)
				}
				w.WriteHeader(status)
				_, _ = w.Write([]byte(`{"message":"API rate limit exceeded"}`))
			}))
			defer apiSrv.Close()

			webSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/krl76/GitCheckCommits/releases/latest" {
					t.Errorf("unexpected web path: %s", r.URL.Path)
					w.WriteHeader(http.StatusNotFound)
					return
				}
				w.Header().Set("Location", webBase+"/krl76/GitCheckCommits/releases/tag/v2.2.2")
				w.WriteHeader(http.StatusFound)
			}))
			defer webSrv.Close()
			webBase = webSrv.URL

			c := &Client{
				BaseURL:    apiSrv.URL,
				WebBaseURL: webBase,
				Token:      "ghp_testtoken",
				HTTPClient: apiSrv.Client(),
			}

			info, err := c.CheckForUpdate(context.Background(), "v2.1.0")
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !info.Available {
				t.Fatalf("expected Available=true, got false")
			}
			if info.LatestVersion != "v2.2.2" {
				t.Errorf("LatestVersion = %q, want v2.2.2", info.LatestVersion)
			}
			wantReleaseURL := webBase + "/krl76/GitCheckCommits/releases/tag/v2.2.2"
			if info.ReleaseURL != wantReleaseURL {
				t.Errorf("ReleaseURL = %q, want %q", info.ReleaseURL, wantReleaseURL)
			}
			if info.AssetName != expectedAsset {
				t.Errorf("AssetName = %q, want %q", info.AssetName, expectedAsset)
			}
			wantAssetURL := webBase + "/krl76/GitCheckCommits/releases/download/v2.2.2/" + expectedAsset
			if info.AssetURL != wantAssetURL {
				t.Errorf("AssetURL = %q, want %q", info.AssetURL, wantAssetURL)
			}
			wantChecksumsURL := webBase + "/krl76/GitCheckCommits/releases/download/v2.2.2/SHA256SUMS.txt"
			if info.ChecksumsURL != wantChecksumsURL {
				t.Errorf("ChecksumsURL = %q, want %q", info.ChecksumsURL, wantChecksumsURL)
			}

			devInfo, err := c.CheckForUpdate(context.Background(), "dev")
			if err != nil {
				t.Fatalf("unexpected error for dev version: %v", err)
			}
			if devInfo.Available {
				t.Errorf("expected Available=false for dev version")
			}
		})
	}
}

func TestAppTranslocationHelpers(t *testing.T) {
	translocated := "/private/var/folders/ab/cd/T/AppTranslocation/12345678-ABCD/d/GitCheckCommits.app"
	normal := "/Applications/GitCheckCommits.app"

	if !isAppTranslocatedPath(translocated) {
		t.Errorf("expected %q to be detected as translocated", translocated)
	}
	if isAppTranslocatedPath(normal) {
		t.Errorf("expected %q not to be detected as translocated", normal)
	}

	writableDir := t.TempDir()
	if !isDirWritable(writableDir) {
		t.Errorf("expected temp dir %q to be writable", writableDir)
	}

	missingDir := filepath.Join(t.TempDir(), "does-not-exist")
	if isDirWritable(missingDir) {
		t.Errorf("expected missing dir %q not to be writable", missingDir)
	}

	// Normal path stays in place.
	got, err := resolveMacOSInstallTarget(normal, writableDir, t.TempDir())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != normal {
		t.Errorf("resolveMacOSInstallTarget(normal) = %q, want %q", got, normal)
	}

	// Translocated with writable system apps dir installs there.
	got, err = resolveMacOSInstallTarget(translocated, writableDir, t.TempDir())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	wantSys := filepath.Join(writableDir, "GitCheckCommits.app")
	if got != wantSys {
		t.Errorf("resolveMacOSInstallTarget(writable) = %q, want %q", got, wantSys)
	}

	// Translocated with non-writable system apps dir falls back to homeDir/Applications.
	homeDir := t.TempDir()
	got, err = resolveMacOSInstallTarget(translocated, missingDir, homeDir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	wantUser := filepath.Join(homeDir, "Applications", "GitCheckCommits.app")
	if got != wantUser {
		t.Errorf("resolveMacOSInstallTarget(fallback) = %q, want %q", got, wantUser)
	}
	if _, statErr := os.Stat(filepath.Join(homeDir, "Applications")); statErr != nil {
		t.Errorf("expected user Applications dir to be created: %v", statErr)
	}
}

func TestDownloadAndVerify(t *testing.T) {
	payload := []byte("fake binary content for updater test")
	sum := sha256.Sum256(payload)
	validHash := hex.EncodeToString(sum[:])
	assetName := "GitCheckCommits-windows-amd64.exe"

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/asset":
			_, _ = w.Write(payload)
		case "/sums-valid":
			_, _ = fmt.Fprintf(w, "%s  %s\n", validHash, assetName)
		case "/sums-invalid":
			_, _ = fmt.Fprintf(w, "0000000000000000000000000000000000000000000000000000000000000000  %s\n", assetName)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	c := &Client{HTTPClient: srv.Client()}

	t.Run("matching sha256 succeeds", func(t *testing.T) {
		dest := filepath.Join(t.TempDir(), assetName)
		err := c.DownloadAndVerify(context.Background(), srv.URL+"/asset", srv.URL+"/sums-valid", assetName, dest)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		got, err := os.ReadFile(dest)
		if err != nil {
			t.Fatalf("failed to read downloaded file: %v", err)
		}
		if string(got) != string(payload) {
			t.Fatalf("downloaded content mismatch")
		}
	})

	t.Run("mismatched sha256 fails and deletes dest", func(t *testing.T) {
		dest := filepath.Join(t.TempDir(), assetName)
		err := c.DownloadAndVerify(context.Background(), srv.URL+"/asset", srv.URL+"/sums-invalid", assetName, dest)
		if err == nil {
			t.Fatal("expected checksum mismatch error")
		}
		if _, statErr := os.Stat(dest); !os.IsNotExist(statErr) {
			t.Fatalf("expected dest file to be removed on checksum mismatch, statErr=%v", statErr)
		}
	})
}

func TestApplyWindowsUpdate(t *testing.T) {
	dir := t.TempDir()
	exePath := filepath.Join(dir, "app.exe")
	newPath := filepath.Join(dir, "app-new.exe")

	if err := os.WriteFile(exePath, []byte("old-binary"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(newPath, []byte("new-binary"), 0o755); err != nil {
		t.Fatal(err)
	}

	if err := ApplyWindowsUpdate(exePath, newPath); err != nil {
		t.Fatalf("ApplyWindowsUpdate failed: %v", err)
	}

	gotNew, err := os.ReadFile(exePath)
	if err != nil {
		t.Fatalf("failed reading replaced exe: %v", err)
	}
	if string(gotNew) != "new-binary" {
		t.Fatalf("exe content = %q, want %q", string(gotNew), "new-binary")
	}

	gotOld, err := os.ReadFile(exePath + ".old")
	if err != nil {
		t.Fatalf("failed reading .old backup: %v", err)
	}
	if string(gotOld) != "old-binary" {
		t.Fatalf("old backup content = %q, want %q", string(gotOld), "old-binary")
	}
}

func TestUpdateTrialRollbackOnFailedStart(t *testing.T) {
	dir := t.TempDir()
	installPath := filepath.Join(dir, "GitCheckCommits")
	oldBinary := []byte("old-binary")
	newBinary := []byte("new-binary")
	if err := os.WriteFile(installPath, newBinary, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(installPath+".old", oldBinary, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := BeginUpdateTrial(installPath); err != nil {
		t.Fatalf("BeginUpdateTrial: %v", err)
	}
	rolledBack, err := HandleUpdateStartup(installPath)
	if err != nil || rolledBack {
		t.Fatalf("first startup: rolledBack=%v err=%v", rolledBack, err)
	}
	// Simulate a crash before confirmation: next startup rolls back.
	rolledBack, err = HandleUpdateStartup(installPath)
	if err != nil || !rolledBack {
		t.Fatalf("second startup: rolledBack=%v err=%v", rolledBack, err)
	}
	got, err := os.ReadFile(installPath)
	if err != nil || string(got) != string(oldBinary) {
		t.Fatalf("install content = %q err=%v, want old binary", string(got), err)
	}
	if _, err := os.Stat(trialMarkerPath(installPath)); !os.IsNotExist(err) {
		t.Fatalf("trial marker should be removed after rollback, stat err=%v", err)
	}
}

func TestUpdateTrialConfirmRemovesBackup(t *testing.T) {
	dir := t.TempDir()
	installPath := filepath.Join(dir, "GitCheckCommits")
	if err := os.WriteFile(installPath, []byte("new-binary"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(installPath+".old", []byte("old-binary"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := BeginUpdateTrial(installPath); err != nil {
		t.Fatal(err)
	}
	rolledBack, err := HandleUpdateStartup(installPath)
	if err != nil || rolledBack {
		t.Fatalf("first startup: rolledBack=%v err=%v", rolledBack, err)
	}
	if err := ConfirmUpdateStartup(installPath); err != nil {
		t.Fatalf("ConfirmUpdateStartup: %v", err)
	}
	if _, err := os.Stat(trialMarkerPath(installPath)); !os.IsNotExist(err) {
		t.Fatalf("marker still exists")
	}
	if _, err := os.Stat(installPath + ".old"); !os.IsNotExist(err) {
		t.Fatalf("backup still exists")
	}
	got, _ := os.ReadFile(installPath)
	if string(got) != "new-binary" {
		t.Fatalf("install content = %q", string(got))
	}
}

func TestDownloadAndVerifyWithProgress(t *testing.T) {
	payload := []byte("progress test binary payload 1234567890")
	sum := sha256.Sum256(payload)
	validHash := hex.EncodeToString(sum[:])
	assetName := "GitCheckCommits-windows-amd64.exe"

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/asset":
			w.Header().Set("Content-Length", fmt.Sprintf("%d", len(payload)))
			_, _ = w.Write(payload)
		case "/sums":
			_, _ = fmt.Fprintf(w, "%s  %s\n", validHash, assetName)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	c := &Client{HTTPClient: srv.Client()}
	dest := filepath.Join(t.TempDir(), assetName)

	var events []UpdateProgress
	err := c.DownloadAndVerifyWithProgress(context.Background(), srv.URL+"/asset", srv.URL+"/sums", assetName, dest, func(p UpdateProgress) {
		events = append(events, p)
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(events) == 0 || events[0].Message != "Connecting..." || events[0].Downloaded != 0 || events[0].Total != 0 {
		t.Errorf("expected initial Connecting... event, got %+v", events)
	}

	var sawHeaderTotal bool
	var sawDownload100 bool
	var sawVerifying bool
	for _, ev := range events {
		if ev.Stage == "downloading" && ev.Downloaded == 0 && ev.Total == int64(len(payload)) {
			sawHeaderTotal = true
		}
		if ev.Stage == "downloading" && ev.Percent == 100 {
			sawDownload100 = true
		}
		if ev.Stage == "verifying" && ev.Percent == 100 {
			sawVerifying = true
		}
	}
	if !sawHeaderTotal {
		t.Errorf("expected downloading event with header Total==%d before reading body, got %+v", len(payload), events)
	}
	if !sawDownload100 {
		t.Errorf("expected downloading event with Percent==100, got %+v", events)
	}
	if !sawVerifying {
		t.Errorf("expected verifying event with Percent==100, got %+v", events)
	}
}

func TestApplyMacOSUpdate(t *testing.T) {
	root := t.TempDir()
	appDir := filepath.Join(root, "GitCheckCommits.app")
	exePath := filepath.Join(appDir, "Contents", "MacOS", "GitCheckCommits")
	if err := os.MkdirAll(filepath.Dir(exePath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(exePath, []byte("old-macos-binary"), 0o755); err != nil {
		t.Fatal(err)
	}

	zipPath := filepath.Join(root, "update.zip")
	zf, err := os.Create(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(zf)
	hdr := &zip.FileHeader{
		Name:   "GitCheckCommits.app/Contents/MacOS/GitCheckCommits",
		Method: zip.Deflate,
	}
	hdr.SetMode(0o755)
	w, err := zw.CreateHeader(hdr)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte("new-macos-binary")); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := zf.Close(); err != nil {
		t.Fatal(err)
	}

	tmpDir := filepath.Join(root, "staging")
	gotAppPath, err := ApplyMacOSUpdate(exePath, zipPath, tmpDir)
	if err != nil {
		t.Fatalf("ApplyMacOSUpdate failed: %v", err)
	}
	if gotAppPath != appDir {
		t.Fatalf("appBundlePath = %q, want %q", gotAppPath, appDir)
	}

	gotNew, err := os.ReadFile(exePath)
	if err != nil {
		t.Fatalf("failed reading replaced macOS binary: %v", err)
	}
	if string(gotNew) != "new-macos-binary" {
		t.Fatalf("binary content = %q, want %q", string(gotNew), "new-macos-binary")
	}

	gotOld, err := os.ReadFile(filepath.Join(appDir+".old", "Contents", "MacOS", "GitCheckCommits"))
	if err != nil {
		t.Fatalf("failed reading old macOS backup binary: %v", err)
	}
	if string(gotOld) != "old-macos-binary" {
		t.Fatalf("old backup content = %q, want %q", string(gotOld), "old-macos-binary")
	}
}

func TestApplyLinuxUpdate(t *testing.T) {
	root := t.TempDir()
	exePath := filepath.Join(root, "GitCheckCommits")
	if err := os.WriteFile(exePath, []byte("old-linux-binary"), 0o755); err != nil {
		t.Fatal(err)
	}

	tarGzPath := filepath.Join(root, "update.tar.gz")
	tf, err := os.Create(tarGzPath)
	if err != nil {
		t.Fatal(err)
	}
	gzw := gzip.NewWriter(tf)
	tw := tar.NewWriter(gzw)
	payload := []byte("new-linux-binary")
	hdr := &tar.Header{
		Name: "GitCheckCommits",
		Mode: 0o755,
		Size: int64(len(payload)),
	}
	if err := tw.WriteHeader(hdr); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write(payload); err != nil {
		t.Fatal(err)
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gzw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := tf.Close(); err != nil {
		t.Fatal(err)
	}

	tmpDir := filepath.Join(root, "staging")
	if err := ApplyLinuxUpdate(exePath, tarGzPath, tmpDir); err != nil {
		t.Fatalf("ApplyLinuxUpdate failed: %v", err)
	}

	gotNew, err := os.ReadFile(exePath)
	if err != nil {
		t.Fatalf("failed reading replaced linux binary: %v", err)
	}
	if string(gotNew) != "new-linux-binary" {
		t.Fatalf("binary content = %q, want %q", string(gotNew), "new-linux-binary")
	}

	gotOld, err := os.ReadFile(exePath + ".old")
	if err != nil {
		t.Fatalf("failed reading old linux backup binary: %v", err)
	}
	if string(gotOld) != "old-linux-binary" {
		t.Fatalf("old backup content = %q, want %q", string(gotOld), "old-linux-binary")
	}
}
