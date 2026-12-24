package gitexec

import (
	"context"
	"io"
	"slices"
	"strings"
	"testing"
)

func TestCheckGitAndRun(t *testing.T) {
	r := NewRunner("")
	st := r.CheckGit(context.Background())
	if !st.Available || !strings.Contains(strings.ToLower(st.Version), "git version") {
		t.Fatalf("expected git available, got %+v", st)
	}

	out, err := r.Run(context.Background(), "", "", "--version")
	if err != nil || !strings.Contains(strings.ToLower(out), "git version") {
		t.Fatalf("unexpected Run output: %q err=%v", out, err)
	}
}

func TestStartStream(t *testing.T) {
	r := NewRunner("")
	sc, err := r.StartStream(context.Background(), "", "", "--version")
	if err != nil {
		t.Fatalf("StartStream failed: %v", err)
	}
	data, err := io.ReadAll(sc.Stdout)
	if err != nil {
		t.Fatalf("read stdout failed: %v", err)
	}
	if err := sc.Wait(); err != nil {
		t.Fatalf("Wait failed: %v", err)
	}
	if !strings.Contains(strings.ToLower(string(data)), "git version") {
		t.Fatalf("unexpected stream output: %q", string(data))
	}
}

func TestParseGitVersion(t *testing.T) {
	cases := []struct {
		in                  string
		major, minor, patch int
		ok                  bool
	}{
		{"git version 2.39.3 (Apple Git-146)", 2, 39, 3, true},
		{"git version 2.31.0.windows.1", 2, 31, 0, true},
		{"git version 2.20", 2, 20, 0, true},
		{"not a version", 0, 0, 0, false},
	}
	for _, tc := range cases {
		maj, min, pat, ok := ParseGitVersion(tc.in)
		if ok != tc.ok || maj != tc.major || min != tc.minor || pat != tc.patch {
			t.Errorf("ParseGitVersion(%q) = %d.%d.%d,%v want %d.%d.%d,%v", tc.in, maj, min, pat, ok, tc.major, tc.minor, tc.patch, tc.ok)
		}
	}
	if !VersionAtLeast("git version 2.31.0", 2, 31) || VersionAtLeast("git version 2.30.9", 2, 31) || VersionAtLeast("git version 2.18.0", 2, 19) {
		t.Fatal("unexpected VersionAtLeast results")
	}
}

func TestSanitizeURL(t *testing.T) {
	cases := map[string]string{
		"https://user:ghp_secret@github.com/krl76/repo.git": "https://github.com/krl76/repo.git",
		"HTTPS://user:secret@github.com/krl76/repo.git":     "https://github.com/krl76/repo.git",
		"http://user:pass@example.com/repo.git":             "http://example.com/repo.git",
		"https://ghp_onlytoken@gitlab.com/team/app.git":     "https://gitlab.com/team/app.git",
		"git@github.com:krl76/repo.git":                     "git@github.com:krl76/repo.git",
		"ssh://git@github.com:22/krl76/repo.git":            "ssh://git@github.com:22/krl76/repo.git",
		"ssh://git:secret@host/repo.git":                    "ssh://git@host/repo.git",
		"  https://github.com/krl76/repo.git  ":             "https://github.com/krl76/repo.git",
	}
	for in, want := range cases {
		if got := SanitizeURL(in); got != want {
			t.Errorf("SanitizeURL(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestIsAuthError(t *testing.T) {
	if !IsAuthError(&GitError{Stderr: "fatal: Authentication failed for 'https://github.com/a/b.git'"}) {
		t.Fatal("expected auth error to be detected")
	}
	if !IsAuthError(&GitError{Stderr: "Permission denied (publickey)."}) {
		t.Fatal("expected SSH permission denied to be detected")
	}
	if IsAuthError(&GitError{Stderr: "fatal: not a git repository"}) {
		t.Fatal("did not expect non-auth error to match")
	}
}

func TestPrepareCmdWithTokenAndRedactSecrets(t *testing.T) {
	r := NewRunner("")
	token := "ghp_supersecret_token_123"
	cmd := r.prepareCmd(context.Background(), "", token, []string{"ls-remote", "https://github.com/krl76/repo.git"})

	for _, arg := range cmd.Args {
		if strings.Contains(arg, token) {
			t.Fatalf("cmd.Args must not contain token, found in %q", arg)
		}
	}

	if !slices.Contains(cmd.Env, "GIT_CONFIG_COUNT=1") {
		t.Fatalf("expected GIT_CONFIG_COUNT=1 in cmd.Env")
	}
	if !slices.Contains(cmd.Env, "GIT_CONFIG_KEY_0=http.extraheader") {
		t.Fatalf("expected GIT_CONFIG_KEY_0=http.extraheader in cmd.Env")
	}
	if !slices.Contains(cmd.Env, "GIT_TERMINAL_PROMPT=0") {
		t.Fatalf("expected GIT_TERMINAL_PROMPT=0 in cmd.Env")
	}
	if !slices.Contains(cmd.Env, "GCM_INTERACTIVE=never") {
		t.Fatalf("expected GCM_INTERACTIVE=never in cmd.Env")
	}

	hasAuthHeader := false
	for _, e := range cmd.Env {
		if strings.HasPrefix(e, "GIT_CONFIG_VALUE_0=Authorization: Basic ") {
			hasAuthHeader = true
			if strings.Contains(e, token) {
				t.Fatalf("GIT_CONFIG_VALUE_0 should contain base64-encoded credentials, not raw token")
			}
		}
	}
	if !hasAuthHeader {
		t.Fatalf("expected GIT_CONFIG_VALUE_0=Authorization: Basic ... in cmd.Env")
	}

	stderr := "fatal: unable to access 'https://x:" + token + "@github.com/a/b.git': The requested URL returned error: 403"
	redacted := redactSecrets(stderr, token)
	if strings.Contains(redacted, token) {
		t.Fatalf("redactSecrets failed to strip token: %q", redacted)
	}
	if !strings.Contains(redacted, "***") {
		t.Fatalf("expected redacted stderr to contain ***, got %q", redacted)
	}
	if got := redactSecrets(stderr, ""); got != stderr {
		t.Fatalf("redactSecrets with empty token modified string: %q", got)
	}
}

func TestParseProgressLine(t *testing.T) {
	update, ok := ParseProgressLine("Receiving objects:  42% (123/456), 1.50 MiB | 500.00 KiB/s")
	if !ok || update.Stage != "Receiving objects" || update.Percent != 42 || update.Bytes != int64(1.5*1024*1024) {
		t.Fatalf("unexpected update: %+v ok=%v", update, ok)
	}
	if _, ok := ParseProgressLine("fatal: repository not found"); ok {
		t.Fatalf("non-progress line parsed as progress")
	}
}
