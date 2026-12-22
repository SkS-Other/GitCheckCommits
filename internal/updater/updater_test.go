package updater

import (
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

	t.Run("http 403 error", func(t *testing.T) {
		srv := makeServer(http.StatusForbidden, rel)
		defer srv.Close()

		c := &Client{BaseURL: srv.URL, HTTPClient: srv.Client()}
		if _, err := c.CheckForUpdate(context.Background(), "v1.0.0"); err == nil {
			t.Fatal("expected error for HTTP 403")
		}
	})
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
