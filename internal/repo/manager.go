package repo

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/krl76/GitCheckCommits/internal/gitexec"
	"github.com/krl76/GitCheckCommits/internal/gitlog"
	"github.com/krl76/GitCheckCommits/internal/keyring"
	"github.com/krl76/GitCheckCommits/internal/store"
)

const (
	CloneModeFull        = "full"
	CloneModeCommitsOnly = "commits_only"
)

// RemoteRepoPreview describes the result of probing a remote Git URL before cloning.
type RemoteRepoPreview struct {
	Reachable      bool   `json:"reachable"`
	SanitizedURL   string `json:"sanitizedUrl"`
	Name           string `json:"name"`
	OwnerName      string `json:"ownerName"`
	OwnerAvatarURL string `json:"ownerAvatarUrl"`
	DefaultBranch  string `json:"defaultBranch"`
	BranchCount    int    `json:"branchCount"`
	Error          string `json:"error"`
}

// SyncProgress reports incremental synchronization status for a repository.
type SyncProgress struct {
	RepoID           int64  `json:"repoId"`
	Stage            string `json:"stage"` // "cloning"|"fetching"|"indexing"|"done"|"error"|"cancelled"
	ProcessedCommits int    `json:"processedCommits"`
	Message          string `json:"message"`
	Percent          int    `json:"percent,omitempty"`
	Bytes            int64  `json:"bytes,omitempty"`
}

// syncHandle tracks an active sync's cancellation function and completion signal.
type syncHandle struct {
	cancel context.CancelFunc
	done   chan struct{}
}

// Manager coordinates adding, removing, and incrementally syncing local and remote repositories.
type Manager struct {
	store      *store.Store
	runner     *gitexec.Runner
	tokens     keyring.TokenStore
	cacheRoot  string
	onProgress func(SyncProgress)

	mu            sync.Mutex
	cancels       map[int64]*syncHandle
	syncSem       chan struct{}
	configMu      sync.RWMutex
	detectRenames bool
}

const maxConcurrentSyncs = 4

// NewManager creates a repository Manager backed by st, runner, tokens, and cacheRoot.
func NewManager(st *store.Store, runner *gitexec.Runner, tokens keyring.TokenStore, cacheRoot string, onProgress func(SyncProgress)) *Manager {
	return &Manager{
		store:         st,
		runner:        runner,
		tokens:        tokens,
		cacheRoot:     cacheRoot,
		onProgress:    onProgress,
		cancels:       make(map[int64]*syncHandle),
		syncSem:       make(chan struct{}, maxConcurrentSyncs),
		detectRenames: true,
	}
}

func (m *Manager) SetRenameDetection(enabled bool) {
	m.configMu.Lock()
	m.detectRenames = enabled
	m.configMu.Unlock()
}

func (m *Manager) renameDetectionEnabled() bool {
	m.configMu.RLock()
	defer m.configMu.RUnlock()
	return m.detectRenames
}

func (m *Manager) emit(p SyncProgress) {
	if m.onProgress != nil {
		m.onProgress(p)
	}
}

// AddLocal validates and registers a local git working tree in read-only mode.
func (m *Manager) AddLocal(ctx context.Context, path string, name string) (store.Repository, error) {
	trimmed := strings.TrimSpace(path)
	if trimmed == "" {
		return store.Repository{}, errors.New("repository path is required")
	}
	abs, err := filepath.Abs(trimmed)
	if err != nil {
		return store.Repository{}, err
	}
	if _, err := m.runner.Run(ctx, abs, "", "rev-parse", "--git-dir"); err != nil {
		return store.Repository{}, fmt.Errorf("not a valid git repository: %w", err)
	}
	if strings.TrimSpace(name) == "" {
		name = filepath.Base(abs)
	}
	defBranch := m.detectDefaultBranch(ctx, abs)
	ownerName, ownerAvatar := m.detectRepoOwner(ctx, "local", abs, abs)
	return m.store.CreateRepo(ctx, store.Repository{
		Name:           name,
		SourceType:     "local",
		SourceLocation: abs,
		CachePath:      abs,
		CloneMode:      CloneModeFull,
		DefaultBranch:  defBranch,
		OwnerName:      ownerName,
		OwnerAvatarURL: ownerAvatar,
	})
}

func normalizeCloneMode(mode string) string {
	if strings.TrimSpace(mode) == CloneModeCommitsOnly {
		return CloneModeCommitsOnly
	}
	return CloneModeFull
}

// ProbeRemote checks whether rawURL exists and is readable using git ls-remote without cloning.
func (m *Manager) ProbeRemote(ctx context.Context, rawURL string, token string) RemoteRepoPreview {
	sanitized := gitexec.SanitizeURL(rawURL)
	if sanitized == "" {
		return RemoteRepoPreview{Error: "repository URL is required"}
	}
	name := deriveNameFromURL(sanitized)
	ownerName, ownerAvatar := ParseRepoOwner(sanitized)

	probeCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	out, err := m.runner.Run(probeCtx, "", token, "ls-remote", "--symref", "--", sanitized)
	if err != nil {
		return RemoteRepoPreview{
			Reachable:      false,
			SanitizedURL:   sanitized,
			Name:           name,
			OwnerName:      ownerName,
			OwnerAvatarURL: ownerAvatar,
			Error:          err.Error(),
		}
	}

	var defaultBranch string
	branchCount := 0
	for _, line := range strings.Split(out, "\n") {
		fields := strings.Fields(strings.TrimSpace(line))
		if len(fields) < 2 {
			continue
		}
		if fields[0] == "ref:" && len(fields) >= 3 && fields[2] == "HEAD" {
			defaultBranch = strings.TrimPrefix(fields[1], "refs/heads/")
			continue
		}
		if strings.HasPrefix(fields[1], "refs/heads/") {
			branchCount++
		}
	}

	return RemoteRepoPreview{
		Reachable:      true,
		SanitizedURL:   sanitized,
		Name:           name,
		OwnerName:      ownerName,
		OwnerAvatarURL: ownerAvatar,
		DefaultBranch:  defaultBranch,
		BranchCount:    branchCount,
	}
}

// AddRemote registers a remote git repository URL in full clone mode and optionally stores its access token.
func (m *Manager) AddRemote(ctx context.Context, rawURL string, name string, token string) (store.Repository, error) {
	return m.AddRemoteWithMode(ctx, rawURL, name, token, CloneModeFull)
}

// AddRemoteWithMode registers a remote git repository URL with the specified cloneMode ("full" or "commits_only").
func (m *Manager) AddRemoteWithMode(ctx context.Context, rawURL string, name string, token string, cloneMode string) (store.Repository, error) {
	sanitized := gitexec.SanitizeURL(rawURL)
	if sanitized == "" {
		return store.Repository{}, errors.New("repository URL is required")
	}
	if strings.TrimSpace(name) == "" {
		name = deriveNameFromURL(sanitized)
	}
	if err := os.MkdirAll(m.cacheRoot, 0o755); err != nil {
		return store.Repository{}, err
	}
	sum := sha256.Sum256([]byte(sanitized))
	cachePath := filepath.Join(m.cacheRoot, hex.EncodeToString(sum[:8])+".git")
	ownerName, ownerAvatar := ParseRepoOwner(sanitized)
	mode := normalizeCloneMode(cloneMode)

	repo, err := m.store.CreateRepo(ctx, store.Repository{
		Name:           name,
		SourceType:     "remote",
		SourceLocation: sanitized,
		CachePath:      cachePath,
		CloneMode:      mode,
		OwnerName:      ownerName,
		OwnerAvatarURL: ownerAvatar,
		HasToken:       token != "",
	})
	if err != nil {
		return store.Repository{}, err
	}
	if token != "" {
		if err := m.tokens.Set(repo.ID, token); err != nil {
			_ = m.store.DeleteRepo(ctx, repo.ID)
			return store.Repository{}, fmt.Errorf("failed to store token in OS keyring: %w", err)
		}
	}
	return repo, nil
}

// UpdateRemoteToken sets or clears the stored PAT for a remote repository.
func (m *Manager) UpdateRemoteToken(ctx context.Context, repoID int64, token string) error {
	hasTok := token != ""
	if hasTok {
		if err := m.tokens.Set(repoID, token); err != nil {
			return err
		}
	} else {
		_ = m.tokens.Delete(repoID)
	}
	return m.store.UpdateRepoSyncState(ctx, repoID, "", nil, "", &hasTok)
}

// Remove cancels any active sync, deletes the repository metadata and token, and removes remote bare caches.
func (m *Manager) Remove(ctx context.Context, repoID int64) error {
	r, err := m.store.GetRepo(ctx, repoID)
	if err != nil {
		return err
	}
	if err := m.store.DeleteRepo(ctx, repoID); err != nil {
		return err
	}
	// Wait for any in-flight sync (and its git child process) to exit before deleting the cache directory.
	m.cancelAndWait(repoID)
	_ = m.tokens.Delete(repoID)
	// Strictly delete bare cache ONLY for remote repositories inside cacheRoot; never touch user's local folders.
	if r.SourceType == "remote" && r.CachePath != "" && isUnderDir(m.cacheRoot, r.CachePath) {
		_ = os.RemoveAll(r.CachePath)
	}
	return nil
}

// Cancel aborts an in-flight Sync for repoID if one is running.
func (m *Manager) Cancel(repoID int64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if h, ok := m.cancels[repoID]; ok {
		h.cancel()
	}
}

func (m *Manager) cancelAndWait(repoID int64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.cancelAndWaitLocked(repoID)
}

func (m *Manager) cancelAndWaitLocked(repoID int64) {
	for {
		prev, ok := m.cancels[repoID]
		if !ok {
			return
		}
		prev.cancel()
		done := prev.done
		m.mu.Unlock()
		<-done
		m.mu.Lock()
	}
}

// Sync clones/fetches remote updates (if remote) and incrementally indexes branch commits into SQLite.
func (m *Manager) Sync(parentCtx context.Context, repoID int64) error {
	ctx, cancel := context.WithCancel(parentCtx)
	select {
	case m.syncSem <- struct{}{}:
		defer func() { <-m.syncSem }()
	case <-ctx.Done():
		cancel()
		return ctx.Err()
	}
	handle := &syncHandle{
		cancel: cancel,
		done:   make(chan struct{}),
	}
	m.mu.Lock()
	m.cancelAndWaitLocked(repoID)
	m.cancels[repoID] = handle
	m.mu.Unlock()
	defer func() {
		m.mu.Lock()
		if m.cancels[repoID] == handle {
			delete(m.cancels, repoID)
		}
		m.mu.Unlock()
		cancel()
		close(handle.done)
	}()

	r, err := m.store.GetRepo(ctx, repoID)
	if err != nil {
		return err
	}

	var token string
	if r.SourceType == "remote" && r.HasToken {
		if t, err := m.tokens.Get(repoID); err == nil {
			token = t
		}
	}

	if r.SourceType == "remote" {
		headInfo, statErr := os.Stat(filepath.Join(r.CachePath, "HEAD"))
		if statErr != nil || headInfo.IsDir() {
			if isUnderDir(m.cacheRoot, r.CachePath) {
				_ = os.RemoveAll(r.CachePath)
			}
			cloneArgs := []string{"clone", "--bare"}
			cloneMsg := "Cloning bare repository..."
			if r.CloneMode == CloneModeCommitsOnly {
				if err := m.runner.RequireVersion(ctx, 2, 19, "partial clone (--filter=tree:0)"); err != nil {
					return m.failSync(parentCtx, repoID, ctx, err)
				}
				cloneArgs = append(cloneArgs, "--filter=tree:0")
				cloneMsg = "Cloning commits-only repository..."
			}
			cloneArgs = append(cloneArgs, "--progress", "--", r.SourceLocation, r.CachePath)
			m.emit(SyncProgress{RepoID: repoID, Stage: "cloning", Message: cloneMsg})
			progress := func(p gitexec.ProgressUpdate) {
				m.emit(SyncProgress{RepoID: repoID, Stage: "cloning", Message: cloneMsg, Percent: p.Percent, Bytes: p.Bytes})
			}
			if _, err := m.runner.RunWithProgress(ctx, "", token, progress, cloneArgs...); err != nil {
				if r.CloneMode == CloneModeCommitsOnly && isFilterUnsupported(err) {
					if isUnderDir(m.cacheRoot, r.CachePath) {
						_ = os.RemoveAll(r.CachePath)
					}
					m.emit(SyncProgress{RepoID: repoID, Stage: "cloning", Message: "Partial clone unsupported by server, cloning full repository..."})
					retryArgs := []string{"clone", "--bare", "--progress", "--", r.SourceLocation, r.CachePath}
					if _, retryErr := m.runner.RunWithProgress(ctx, "", token, progress, retryArgs...); retryErr != nil {
						if isUnderDir(m.cacheRoot, r.CachePath) {
							_ = os.RemoveAll(r.CachePath)
						}
						return m.failSync(parentCtx, repoID, ctx, retryErr)
					}
				} else {
					if isUnderDir(m.cacheRoot, r.CachePath) {
						_ = os.RemoveAll(r.CachePath)
					}
					return m.failSync(parentCtx, repoID, ctx, err)
				}
			}
		} else {
			const fetchMsg = "Fetching updates..."
			m.emit(SyncProgress{RepoID: repoID, Stage: "fetching", Message: fetchMsg})
			fetchProgress := func(p gitexec.ProgressUpdate) {
				m.emit(SyncProgress{RepoID: repoID, Stage: "fetching", Message: fetchMsg, Percent: p.Percent, Bytes: p.Bytes})
			}
			if _, err := m.runner.RunWithProgress(ctx, r.CachePath, token, fetchProgress, "fetch", "--prune", "--progress", "--", "origin", "+refs/heads/*:refs/heads/*"); err != nil {
				return m.failSync(parentCtx, repoID, ctx, err)
			}
		}
	}

	m.emit(SyncProgress{RepoID: repoID, Stage: "indexing", Message: "Reading branches..."})
	branches, err := m.listBranches(ctx, r.CachePath)
	if err != nil {
		return m.failSync(parentCtx, repoID, ctx, err)
	}
	defBranch := m.detectDefaultBranch(ctx, r.CachePath)
	if defBranch == "" {
		for name := range branches {
			defBranch = name
			break
		}
	}

	storedTips, err := m.store.GetBranchTips(ctx, repoID)
	if err != nil {
		return m.failSync(parentCtx, repoID, ctx, err)
	}

	activeSet := make(map[string]bool, len(branches))
	totalIndexed := 0
	const batchSize = 500

	for branchName, newSHA := range branches {
		activeSet[branchName] = true
		oldSHA, hadTip := storedTips[branchName]
		if hadTip && oldSHA == newSHA {
			continue
		}

		isFastForward := false
		if hadTip && oldSHA != "" {
			if _, err := m.runner.Run(ctx, r.CachePath, "", "merge-base", "--is-ancestor", "--", oldSHA, newSHA); err == nil {
				isFastForward = true
			}
		}

		revRange := newSHA
		if isFastForward {
			revRange = oldSHA + ".." + newSHA
		}

		batch := make([]gitlog.ParsedCommit, 0, batchSize)
		flushBatch := func() error {
			if len(batch) == 0 {
				return nil
			}
			if err := m.store.UpsertCommitsBatch(ctx, repoID, batch); err != nil {
				return err
			}
			totalIndexed += len(batch)
			batch = batch[:0]
			m.emit(SyncProgress{
				RepoID:           repoID,
				Stage:            "indexing",
				ProcessedCommits: totalIndexed,
				Message:          fmt.Sprintf("Indexing %s (%d commits)...", branchName, totalIndexed),
			})
			return nil
		}

		includeStats := r.CloneMode != CloneModeCommitsOnly || !m.isPartialClone(ctx, r.CachePath)
		shas := make([]string, 0, 64)
		err := gitlog.StreamRepoLogConfig(ctx, m.runner, r.CachePath, revRange, gitlog.LogStreamOptions{IncludeStats: includeStats, DetectRenames: m.renameDetectionEnabled()}, func(c gitlog.ParsedCommit) error {
			shas = append(shas, c.SHA)
			batch = append(batch, c)
			if len(batch) >= batchSize {
				return flushBatch()
			}
			return nil
		})
		if err != nil {
			return m.failSync(parentCtx, repoID, ctx, err)
		}
		if err := flushBatch(); err != nil {
			return m.failSync(parentCtx, repoID, ctx, err)
		}

		// Update branch commit reachability
		if isFastForward {
			if err := m.store.AppendBranchCommits(ctx, repoID, branchName, newSHA, shas); err != nil {
				return m.failSync(parentCtx, repoID, ctx, err)
			}
		} else {
			if err := m.store.ReplaceBranchCommits(ctx, repoID, branchName, newSHA, shas); err != nil {
				return m.failSync(parentCtx, repoID, ctx, err)
			}
		}
	}

	if err := m.store.DeleteMissingBranches(ctx, repoID, activeSet); err != nil {
		return m.failSync(parentCtx, repoID, ctx, err)
	}
	if err := m.store.PruneOrphanCommits(ctx, repoID); err != nil {
		return m.failSync(parentCtx, repoID, ctx, err)
	}

	if ownerName, ownerAvatar := m.detectRepoOwner(ctx, r.SourceType, r.SourceLocation, r.CachePath); ownerName != "" && (ownerName != r.OwnerName || ownerAvatar != r.OwnerAvatarURL) {
		_ = m.store.UpdateRepoOwner(parentCtx, repoID, ownerName, ownerAvatar)
	}

	now := time.Now().Unix()
	if err := m.store.UpdateRepoSyncState(ctx, repoID, defBranch, &now, "", nil); err != nil {
		return err
	}
	_ = m.store.Optimize(ctx)
	m.emit(SyncProgress{RepoID: repoID, Stage: "done", ProcessedCommits: totalIndexed, Message: "Sync complete"})
	return nil
}

// ReadMailmap returns the contents of .mailmap at HEAD, or an empty string if absent.
func (m *Manager) ReadMailmap(ctx context.Context, repoID int64) (string, error) {
	r, err := m.store.GetRepo(ctx, repoID)
	if err != nil {
		return "", err
	}
	out, err := m.runner.Run(ctx, r.CachePath, "", "show", "HEAD:.mailmap")
	if err != nil {
		return "", nil
	}
	return out, nil
}

func (m *Manager) isPartialClone(ctx context.Context, cachePath string) bool {
	out, err := m.runner.Run(ctx, cachePath, "", "rev-list", "--objects", "--missing=print", "HEAD", "--")
	if err != nil {
		return true
	}
	for _, line := range strings.Split(out, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "?") {
			return true
		}
	}
	return false
}

func isFilterUnsupported(err error) bool {
	if err == nil {
		return false
	}
	lower := strings.ToLower(err.Error())
	if !strings.Contains(lower, "filter") {
		return false
	}
	for _, marker := range []string{"not supported", "not recognized", "unsupported", "invalid filter-spec"} {
		if strings.Contains(lower, marker) {
			return true
		}
	}
	return false
}

func (m *Manager) failSync(parentCtx context.Context, repoID int64, syncCtx context.Context, err error) error {
	stage := "error"
	if errors.Is(syncCtx.Err(), context.Canceled) {
		stage = "cancelled"
	}
	_ = m.store.UpdateRepoSyncState(parentCtx, repoID, "", nil, err.Error(), nil)
	m.emit(SyncProgress{RepoID: repoID, Stage: stage, Message: err.Error()})
	return err
}

func (m *Manager) listBranches(ctx context.Context, repoPath string) (map[string]string, error) {
	out, err := m.runner.Run(ctx, repoPath, "", "for-each-ref", "--format=%(refname:short)\t%(objectname)", "refs/heads")
	if err != nil {
		return nil, err
	}
	branches := make(map[string]string)
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "\t", 2)
		if len(parts) == 2 {
			branches[parts[0]] = parts[1]
		}
	}
	// Handle detached HEAD when no branch matches or repo has only detached HEAD
	if len(branches) == 0 {
		if sha, err := m.runner.Run(ctx, repoPath, "", "rev-parse", "HEAD"); err == nil {
			s := strings.TrimSpace(sha)
			if len(s) >= 7 {
				branches["HEAD ("+s[:7]+")"] = s
			}
		}
	}
	return branches, nil
}

func (m *Manager) detectDefaultBranch(ctx context.Context, repoPath string) string {
	if out, err := m.runner.Run(ctx, repoPath, "", "symbolic-ref", "--short", "HEAD"); err == nil {
		if b := strings.TrimSpace(out); b != "" {
			return b
		}
	}
	for _, candidate := range []string{"main", "master"} {
		if _, err := m.runner.Run(ctx, repoPath, "", "rev-parse", "--verify", "refs/heads/"+candidate); err == nil {
			return candidate
		}
	}
	return ""
}

// BackfillMissingOwners inspects registered repos with empty OwnerName and fills owner metadata (read-only).
func (m *Manager) BackfillMissingOwners(ctx context.Context) {
	repos, err := m.store.ListRepos(ctx)
	if err != nil {
		return
	}
	for _, r := range repos {
		if r.OwnerName != "" {
			continue
		}
		if ownerName, ownerAvatar := m.detectRepoOwner(ctx, r.SourceType, r.SourceLocation, r.CachePath); ownerName != "" {
			_ = m.store.UpdateRepoOwner(ctx, r.ID, ownerName, ownerAvatar)
		}
	}
}

func (m *Manager) detectRepoOwner(ctx context.Context, sourceType, sourceLocation, cachePath string) (string, string) {
	if sourceType == "remote" {
		return ParseRepoOwner(sourceLocation)
	}
	out, err := m.runner.Run(ctx, cachePath, "", "remote", "get-url", "origin")
	if err != nil {
		return "", ""
	}
	return ParseRepoOwner(strings.TrimSpace(out))
}

// ParseRepoOwner extracts the organization/user owner and avatar URL from a Git remote URL.
func ParseRepoOwner(rawURL string) (owner string, avatarURL string) {
	s := strings.TrimSpace(rawURL)
	if s == "" {
		return "", ""
	}

	var host, pathPart string
	if strings.Contains(s, "://") {
		u, err := url.Parse(s)
		if err != nil || u.Host == "" {
			return "", ""
		}
		host = strings.ToLower(u.Hostname())
		pathPart = strings.Trim(u.Path, "/")
	} else if colon := strings.Index(s, ":"); colon != -1 && !strings.Contains(s[:colon], "/") && !strings.Contains(s[:colon], "\\") {
		// SCP-style SSH: git@github.com:owner/repo.git
		hostPart := s[:colon]
		if at := strings.LastIndex(hostPart, "@"); at != -1 {
			hostPart = hostPart[at+1:]
		}
		host = strings.ToLower(strings.TrimSpace(hostPart))
		pathPart = strings.Trim(s[colon+1:], "/")
	} else {
		return "", ""
	}

	pathPart = strings.TrimSuffix(pathPart, ".git")
	segments := strings.Split(pathPart, "/")
	if len(segments) < 2 {
		return "", ""
	}
	owner = strings.TrimSpace(segments[0])
	if owner == "" {
		return "", ""
	}
	if host == "github.com" {
		avatarURL = "https://github.com/" + url.PathEscape(owner) + ".png?size=64"
	}
	return owner, avatarURL
}

func deriveNameFromURL(u string) string {
	cleaned := strings.TrimSuffix(strings.TrimRight(u, "/\\"), ".git")
	if idx := strings.LastIndexAny(cleaned, "/\\:"); idx != -1 && idx < len(cleaned)-1 {
		return cleaned[idx+1:]
	}
	return cleaned
}

func isUnderDir(parent, child string) bool {
	rel, err := filepath.Rel(filepath.Clean(parent), filepath.Clean(child))
	if err != nil {
		return false
	}
	return rel != "." && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}
