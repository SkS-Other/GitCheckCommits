package gitexec

import (
	"bufio"
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"sync"
)

// GitStatus describes whether git is available on the system and its version/path.
type GitStatus struct {
	Available      bool   `json:"available"`
	Version        string `json:"version"`
	BinaryPath     string `json:"binaryPath"`
	VersionWarning string `json:"versionWarning,omitempty"`
}

var gitVersionRe = regexp.MustCompile(`(\d+)\.(\d+)(?:\.(\d+))?`)

// ParseGitVersion extracts major/minor/patch from git --version output.
func ParseGitVersion(versionOutput string) (major, minor, patch int, ok bool) {
	m := gitVersionRe.FindStringSubmatch(versionOutput)
	if len(m) < 3 {
		return 0, 0, 0, false
	}
	major, _ = strconv.Atoi(m[1])
	minor, _ = strconv.Atoi(m[2])
	if len(m) > 3 && m[3] != "" {
		patch, _ = strconv.Atoi(m[3])
	}
	return major, minor, patch, true
}

// VersionAtLeast reports whether git --version output is at least major.minor.
func VersionAtLeast(versionOutput string, major, minor int) bool {
	gotMajor, gotMinor, _, ok := ParseGitVersion(versionOutput)
	if !ok {
		return false
	}
	if gotMajor != major {
		return gotMajor > major
	}
	return gotMinor >= minor
}

// GitError represents a failed git command execution with redacted stderr.
type GitError struct {
	Args   []string
	Stderr string
	Err    error
}

// Error returns a formatted error message from stderr or the underlying error.
func (e *GitError) Error() string {
	msg := strings.TrimSpace(e.Stderr)
	if msg == "" && e.Err != nil {
		msg = e.Err.Error()
	}
	return fmt.Sprintf("git error: %s", msg)
}

// Unwrap returns the underlying execution error.
func (e *GitError) Unwrap() error { return e.Err }

// StreamCmd wraps a running git command whose stdout is read incrementally.
type StreamCmd struct {
	Stdout io.ReadCloser
	cmd    *exec.Cmd
	stderr *bytes.Buffer
	args   []string
	token  string
}

// Wait waits for the streamed git command to exit and returns a redacted GitError on failure.
func (s *StreamCmd) Wait() error {
	err := s.cmd.Wait()
	if err != nil {
		return &GitError{
			Args:   s.args,
			Stderr: redactSecrets(s.stderr.String(), s.token),
			Err:    err,
		}
	}
	return nil
}

// Runner executes git commands safely without shell interpolation or interactive prompts.
type Runner struct {
	mu     sync.RWMutex
	gitBin string
	verMu  sync.Mutex
	verRaw string
	verBin string
}

// NewRunner creates a Runner using gitBin (defaulting to "git" if blank).
func NewRunner(gitBin string) *Runner {
	if strings.TrimSpace(gitBin) == "" {
		gitBin = "git"
	}
	return &Runner{gitBin: gitBin}
}

// SetBinary updates the git binary path used by subsequent invocations.
func (r *Runner) SetBinary(path string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if strings.TrimSpace(path) == "" {
		r.gitBin = "git"
	} else {
		r.gitBin = path
	}
	r.verMu.Lock()
	r.verRaw = ""
	r.verBin = ""
	r.verMu.Unlock()
}

func (r *Runner) binary() string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.gitBin
}

// CheckGit verifies that the configured git binary is reachable and returns its status.
func (r *Runner) CheckGit(ctx context.Context) GitStatus {
	bin := r.binary()
	resolved, err := exec.LookPath(bin)
	if err != nil {
		return GitStatus{Available: false}
	}
	out, err := r.Run(ctx, "", "", "--version")
	if err != nil {
		return GitStatus{Available: false, BinaryPath: resolved}
	}
	version := strings.TrimSpace(out)
	warning := ""
	if !VersionAtLeast(version, 2, 31) {
		if VersionAtLeast(version, 2, 19) {
			warning = "Git 2.31 or newer is required for authenticated private repositories; update Git to avoid authentication failures."
		} else {
			warning = "Git 2.31 or newer is required for authenticated repositories and Git 2.19+ for commits-only clones; update Git."
		}
	}
	return GitStatus{
		Available:      true,
		Version:        version,
		BinaryPath:     resolved,
		VersionWarning: warning,
	}
}

func (r *Runner) versionOutput(ctx context.Context) (string, error) {
	bin := r.binary()
	r.verMu.Lock()
	if r.verRaw != "" && r.verBin == bin {
		out := r.verRaw
		r.verMu.Unlock()
		return out, nil
	}
	r.verMu.Unlock()
	out, err := r.Run(ctx, "", "", "--version")
	if err != nil {
		return "", err
	}
	r.verMu.Lock()
	r.verRaw = out
	r.verBin = bin
	r.verMu.Unlock()
	return out, nil
}

// RequireVersion returns an explanatory error when installed git is older than major.minor.
func (r *Runner) RequireVersion(ctx context.Context, major, minor int, feature string) error {
	out, err := r.versionOutput(ctx)
	if err != nil {
		return fmt.Errorf("failed to determine git version for %s: %w", feature, err)
	}
	if VersionAtLeast(out, major, minor) {
		return nil
	}
	return fmt.Errorf("git %d.%d or newer is required for %s (installed: %s)", major, minor, feature, strings.TrimSpace(out))
}

func (r *Runner) prepareCmd(ctx context.Context, dir string, token string, args []string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, r.binary(), args...)
	if dir != "" {
		cmd.Dir = dir
	}
	env := append(os.Environ(),
		"GIT_TERMINAL_PROMPT=0",
		"GCM_INTERACTIVE=never",
		"LC_ALL=C",
	)
	if token != "" {
		// Pass token strictly via process environment (Git 2.31+ GIT_CONFIG_*), never in argv or disk.
		creds := token
		if !strings.Contains(creds, ":") {
			creds = "x-access-token:" + token
		}
		encoded := base64.StdEncoding.EncodeToString([]byte(creds))
		env = append(env,
			"GIT_CONFIG_COUNT=1",
			"GIT_CONFIG_KEY_0=http.extraheader",
			"GIT_CONFIG_VALUE_0=Authorization: Basic "+encoded,
		)
	}
	cmd.Env = env
	setHideWindow(cmd)
	return cmd
}

// Run executes git with the provided arguments and returns stdout or a redacted GitError.
func (r *Runner) Run(ctx context.Context, dir string, token string, args ...string) (string, error) {
	if token != "" {
		if err := r.RequireVersion(ctx, 2, 31, "authenticated remote access (GIT_CONFIG_COUNT)"); err != nil {
			return "", err
		}
	}
	cmd := r.prepareCmd(ctx, dir, token, args)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return "", &GitError{
			Args:   args,
			Stderr: redactSecrets(stderr.String(), token),
			Err:    err,
		}
	}
	return stdout.String(), nil
}

type ProgressUpdate struct {
	Stage   string
	Percent int
	Bytes   int64
}

var progressLineRe = regexp.MustCompile("(Receiving objects|Resolving deltas|Counting objects|Compressing objects):\\s+(\\d+)%(?: \\((\\d+)/(\\d+)\\))?(?:,\\s+([0-9.]+)\\s+(KiB|MiB|GiB))?")

func ParseProgressLine(line string) (ProgressUpdate, bool) {
	trimmed := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), "remote:"))
	m := progressLineRe.FindStringSubmatch(trimmed)
	if m == nil {
		return ProgressUpdate{}, false
	}
	percent, _ := strconv.Atoi(m[2])
	var bytes int64
	if m[5] != "" {
		value, err := strconv.ParseFloat(m[5], 64)
		if err == nil {
			factor := float64(1024)
			switch m[6] {
			case "MiB":
				factor = 1024 * 1024
			case "GiB":
				factor = 1024 * 1024 * 1024
			}
			bytes = int64(value * factor)
		}
	}
	return ProgressUpdate{Stage: m[1], Percent: percent, Bytes: bytes}, true
}

func scanCRLF(data []byte, atEOF bool) (advance int, token []byte, err error) {
	for i, b := range data {
		if b == '\n' || b == '\r' {
			if i == 0 {
				return 1, nil, nil
			}
			return i + 1, data[:i], nil
		}
	}
	if atEOF && len(data) > 0 {
		return len(data), data, nil
	}
	return 0, nil, nil
}

func (r *Runner) RunWithProgress(ctx context.Context, dir string, token string, onProgress func(ProgressUpdate), args ...string) (string, error) {
	if token != "" {
		if err := r.RequireVersion(ctx, 2, 31, "authenticated remote access (GIT_CONFIG_COUNT)"); err != nil {
			return "", err
		}
	}
	cmd := r.prepareCmd(ctx, dir, token, args)
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	stderrPipe, err := cmd.StderrPipe()
	if err != nil {
		return "", err
	}
	if err := cmd.Start(); err != nil {
		return "", err
	}
	scanner := bufio.NewScanner(stderrPipe)
	scanner.Buffer(make([]byte, 16*1024), 1024*1024)
	scanner.Split(scanCRLF)
	for scanner.Scan() {
		line := scanner.Text()
		stderr.WriteString(line)
		stderr.WriteByte('\n')
		if onProgress != nil {
			if update, ok := ParseProgressLine(line); ok {
				onProgress(update)
			}
		}
	}
	if scanErr := scanner.Err(); scanErr != nil {
		_, _ = io.Copy(io.Discard, stderrPipe)
	}
	err = cmd.Wait()
	if err != nil {
		return "", &GitError{Args: args, Stderr: redactSecrets(stderr.String(), token), Err: err}
	}
	return stdout.String(), nil
}

// StartStream starts git with stdout piped for streaming reads.
func (r *Runner) StartStream(ctx context.Context, dir string, token string, args ...string) (*StreamCmd, error) {
	if token != "" {
		if err := r.RequireVersion(ctx, 2, 31, "authenticated remote access (GIT_CONFIG_COUNT)"); err != nil {
			return nil, err
		}
	}
	cmd := r.prepareCmd(ctx, dir, token, args)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	return &StreamCmd{
		Stdout: stdout,
		cmd:    cmd,
		stderr: &stderr,
		args:   args,
		token:  token,
	}, nil
}

// SanitizeURL strips embedded credentials from remote URLs while preserving usernames on non-HTTP(S) schemes such as ssh://.
func SanitizeURL(raw string) string {
	trimmed := strings.TrimSpace(raw)
	u, err := url.Parse(trimmed)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return trimmed
	}
	switch strings.ToLower(u.Scheme) {
	case "http", "https":
		u.User = nil
	default:
		if u.User != nil {
			if _, hasPass := u.User.Password(); hasPass {
				if username := u.User.Username(); username != "" {
					u.User = url.User(username)
				} else {
					u.User = nil
				}
			}
		}
	}
	return u.String()
}

// IsAuthError reports whether err indicates a git authentication or permission failure.
func IsAuthError(err error) bool {
	if err == nil {
		return false
	}
	var ge *GitError
	text := err.Error()
	if errors.As(err, &ge) {
		text = ge.Stderr + " " + ge.Error()
	}
	lower := strings.ToLower(text)
	markers := []string{
		"authentication failed",
		"could not read username",
		"could not read password",
		"permission denied (publickey)",
		"repository not found",
		"http basic: access denied",
		"terminal prompts disabled",
		"401",
		"403",
	}
	for _, m := range markers {
		if strings.Contains(lower, m) {
			return true
		}
	}
	return false
}

func redactSecrets(s, token string) string {
	if token == "" {
		return s
	}
	return strings.ReplaceAll(s, token, "***")
}
