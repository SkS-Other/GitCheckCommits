package main

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/sync/singleflight"

	"github.com/krl76/GitCheckCommits/internal/analytics"
	"github.com/krl76/GitCheckCommits/internal/exporter"
	"github.com/krl76/GitCheckCommits/internal/filter"
	"github.com/krl76/GitCheckCommits/internal/gitexec"
	"github.com/krl76/GitCheckCommits/internal/github"
	"github.com/krl76/GitCheckCommits/internal/gitlab"
	"github.com/krl76/GitCheckCommits/internal/identity"
	"github.com/krl76/GitCheckCommits/internal/keyring"
	"github.com/krl76/GitCheckCommits/internal/repo"
	"github.com/krl76/GitCheckCommits/internal/store"
	"github.com/krl76/GitCheckCommits/internal/updater"
	"github.com/krl76/GitCheckCommits/internal/windowstate"
	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

type AddRemoteRepoRequest struct {
	URL       string `json:"url"`
	Name      string `json:"name"`
	Token     string `json:"token"`
	CloneMode string `json:"cloneMode"`
}

type ProbeRemoteRequest struct {
	URL   string `json:"url"`
	Token string `json:"token"`
}

type AliasState struct {
	Groups      []store.AliasGroup             `json:"groups"`
	Ungrouped   []store.RawAuthorIdentity      `json:"ungrouped"`
	Suggestions []identity.DuplicateSuggestion `json:"suggestions"`
}

type AppSettings struct {
	Theme                string `json:"theme"`
	AvatarsOnlineEnabled bool   `json:"avatarsOnlineEnabled"`
	GitBinaryPath        string `json:"gitBinaryPath"`
	AutoCheckUpdates     bool   `json:"autoCheckUpdates"`
	Language             string `json:"language"`
	CustomTheme          string `json:"customTheme"`
	AutoSyncIntervalMin  int    `json:"autoSyncIntervalMin"`
	DetectRenames        bool   `json:"detectRenames"`
	TimezoneMode         string `json:"timezoneMode"`
	LastSeenVersion      string `json:"lastSeenVersion,omitempty"`
}

type App struct {
	ctx               context.Context
	store             *store.Store
	runner            *gitexec.Runner
	tokens            keyring.TokenStore
	repoMgr           *repo.Manager
	analytics         *analytics.Engine
	githubClient      *github.Client
	gitlabClient      *gitlab.Client
	deviceFlowMu      sync.Mutex
	deviceFlowCancel  context.CancelFunc
	deviceFlowSeq     uint64
	teamInsightsGroup singleflight.Group
	imageCacheMu      sync.Mutex
	imageCache        map[string]string
	imageCacheOrder   []string
	imageHTTPClient   *http.Client
	imageLookupIP     func(ctx context.Context, host string) ([]net.IPAddr, error)
	dataDir           string
	windowStatePath   string
	savedWindowState  windowstate.State
	openDialog        func() (string, error)
	saveDialog        func(defaultName, pattern string) (string, error)
	emitEvent         func(name string, data any)
}

func NewApp() *App {
	return &App{}
}

func newAppWithDeps(st *store.Store, runner *gitexec.Runner, tokens keyring.TokenStore, cacheRoot string) *App {
	a := &App{
		store:     st,
		runner:    runner,
		tokens:    tokens,
		analytics: analytics.NewEngine(st),
	}
	a.repoMgr = repo.NewManager(st, runner, tokens, cacheRoot, func(p repo.SyncProgress) {
		if a.emitEvent != nil {
			a.emitEvent("sync:progress", p)
		}
	})
	return a
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	installPath := ""
	if exe, exeErr := os.Executable(); exeErr == nil {
		installPath = updater.InstalledPath(exe)
		if rolledBack, err := updater.HandleUpdateStartup(installPath); err == nil && rolledBack {
			if runtime.GOOS == "darwin" {
				_ = exec.Command("open", "-n", installPath).Start()
			} else {
				_ = exec.Command(exe).Start()
			}
			if ctx != nil {
				wailsruntime.Quit(ctx)
			}
			return
		}
	}
	go updater.CleanupOldWindowsBinary()
	cfgDir, err := os.UserConfigDir()
	if err != nil {
		cfgDir = "."
	}
	appDir := filepath.Join(cfgDir, "GitCheckCommits")
	_ = os.MkdirAll(appDir, 0o755)
	a.dataDir = appDir
	a.windowStatePath = filepath.Join(appDir, "window-state.json")
	if saved, ok := windowstate.Load(a.windowStatePath); ok {
		a.savedWindowState = saved
	}
	slog.Info("app startup", "dataDir", appDir)

	st, err := store.Open(filepath.Join(appDir, "cache.db"))
	if err != nil {
		panic(fmt.Errorf("failed to open sqlite cache: %w", err))
	}
	gitBin, _ := st.GetSetting(ctx, "git_binary_path")
	runner := gitexec.NewRunner(gitBin)
	tokens := keyring.NewOSStore()

	a.store = st
	a.runner = runner
	a.tokens = tokens
	a.analytics = analytics.NewEngine(st)
	a.emitEvent = func(name string, data any) {
		wailsruntime.EventsEmit(a.ctx, name, data)
	}
	a.openDialog = func() (string, error) {
		return wailsruntime.OpenDirectoryDialog(a.ctx, wailsruntime.OpenDialogOptions{Title: "Select Git Repository Folder"})
	}
	a.saveDialog = func(defaultName, pattern string) (string, error) {
		return wailsruntime.SaveFileDialog(a.ctx, wailsruntime.SaveDialogOptions{
			Title:           "Export Report",
			DefaultFilename: defaultName,
			Filters:         []wailsruntime.FileFilter{{DisplayName: pattern, Pattern: pattern}},
		})
	}
	a.repoMgr = repo.NewManager(st, runner, tokens, filepath.Join(appDir, "repos"), func(p repo.SyncProgress) {
		if a.emitEvent != nil {
			a.emitEvent("sync:progress", p)
		}
	})
	if v, _ := st.GetSetting(ctx, "detect_renames"); v == "false" {
		a.repoMgr.SetRenameDetection(false)
	}
	a.repoMgr.BackfillMissingOwners(ctx)
	if installPath != "" {
		_ = updater.ConfirmUpdateStartup(installPath)
	}
}

func (a *App) domReady(ctx context.Context) {
	if !a.savedWindowState.Valid() {
		return
	}
	wailsruntime.WindowSetSize(ctx, a.savedWindowState.Width, a.savedWindowState.Height)
	wailsruntime.WindowSetPosition(ctx, a.savedWindowState.X, a.savedWindowState.Y)
}

func (a *App) beforeClose(ctx context.Context) bool {
	if a.windowStatePath == "" {
		return false
	}
	width, height := wailsruntime.WindowGetSize(ctx)
	x, y := wailsruntime.WindowGetPosition(ctx)
	if width > 0 && height > 0 {
		_ = windowstate.Save(a.windowStatePath, windowstate.State{Width: width, Height: height, X: x, Y: y})
	}
	return false
}

func (a *App) shutdown(ctx context.Context) {
	slog.Info("app shutdown")
	if a.store != nil {
		_ = a.store.Close()
	}
}

func (a *App) CheckGitAvailable() gitexec.GitStatus {
	return a.runner.CheckGit(a.ctx)
}

func (a *App) PickLocalDirectory() (string, error) {
	return a.openDialog()
}

func friendlyRepoError(err error) error {
	if err == nil {
		return nil
	}
	if strings.Contains(err.Error(), "UNIQUE constraint failed: repositories.source_location") {
		return fmt.Errorf("this repository is already added")
	}
	return err
}

func (a *App) AddLocalRepo(path string, name string) (store.Repository, error) {
	r, err := a.repoMgr.AddLocal(a.ctx, path, name)
	return r, friendlyRepoError(err)
}

func (a *App) ProbeRemoteRepo(req ProbeRemoteRequest) repo.RemoteRepoPreview {
	return a.repoMgr.ProbeRemote(a.ctx, req.URL, req.Token)
}

func (a *App) AddRemoteRepo(req AddRemoteRepoRequest) (store.Repository, error) {
	r, err := a.repoMgr.AddRemoteWithMode(a.ctx, req.URL, req.Name, req.Token, req.CloneMode)
	return r, friendlyRepoError(err)
}

func (a *App) OpenRepoLocation(repoID int64) (string, error) {
	return a.repoMgr.RevealLocation(a.ctx, repoID)
}

func (a *App) UpdateRemoteToken(repoID int64, token string) error {
	return a.repoMgr.UpdateRemoteToken(a.ctx, repoID, token)
}

func (a *App) invalidateAnalyticsCache() {
	if a.analytics != nil {
		a.analytics.InvalidateCache()
	}
}

func (a *App) RemoveRepo(repoID int64) error {
	err := a.repoMgr.Remove(a.ctx, repoID)
	a.invalidateAnalyticsCache()
	return err
}

func (a *App) ListRepos() ([]store.Repository, error) {
	return a.store.ListRepos(a.ctx)
}

func (a *App) SyncRepo(repoID int64) error {
	err := a.repoMgr.Sync(a.ctx, repoID)
	a.invalidateAnalyticsCache()
	return err
}

func (a *App) SyncRepos(repoIDs []int64) error {
	var wg sync.WaitGroup
	errs := make([]error, len(repoIDs))
	for i, id := range repoIDs {
		wg.Add(1)
		go func(idx int, rid int64) {
			defer wg.Done()
			if err := a.repoMgr.Sync(a.ctx, rid); err != nil {
				errs[idx] = fmt.Errorf("repo %d: %w", rid, err)
			}
		}(i, id)
	}
	wg.Wait()
	a.invalidateAnalyticsCache()
	return errors.Join(errs...)
}

func (a *App) CancelSync(repoID int64) {
	a.repoMgr.Cancel(repoID)
}

func (a *App) ListBranches(repoIDs []int64) ([]string, error) {
	return a.store.ListBranchNames(a.ctx, repoIDs)
}

func (a *App) ListWorkspaces() ([]store.Workspace, error) {
	return a.store.ListWorkspaces(a.ctx)
}

func (a *App) SaveWorkspace(ws store.Workspace) (store.Workspace, error) {
	return a.store.SaveWorkspace(a.ctx, ws)
}

func (a *App) DeleteWorkspace(id int64) error {
	return a.store.DeleteWorkspace(a.ctx, id)
}

func (a *App) ListRepoGroups() ([]store.RepoGroup, error) {
	return a.store.ListRepoGroups(a.ctx)
}

func (a *App) CreateRepoGroup(name string, color string) (store.RepoGroup, error) {
	return a.store.CreateRepoGroup(a.ctx, name, color)
}

func (a *App) UpdateRepoGroup(id int64, name string, color string, collapsed bool) error {
	return a.store.UpdateRepoGroup(a.ctx, id, name, color, collapsed)
}

func (a *App) DeleteRepoGroup(id int64) error {
	return a.store.DeleteRepoGroup(a.ctx, id)
}

func (a *App) ReorderRepoGroups(groupIDs []int64) error {
	return a.store.ReorderRepoGroups(a.ctx, groupIDs)
}

func (a *App) MoveRepos(groupID *int64, orderedRepoIDs []int64) error {
	return a.store.MoveRepos(a.ctx, groupID, orderedRepoIDs)
}

func (a *App) AutoGroupReposByOwner() (int, error) {
	return a.store.AutoGroupReposByOwner(a.ctx)
}

func githubProfileKey(profileID int64) string {
	return fmt.Sprintf("github-profile:%d", profileID)
}

func (a *App) ghClient() *github.Client {
	if a.githubClient != nil {
		return a.githubClient
	}
	return &github.Client{}
}

func (a *App) glClient() *gitlab.Client {
	if a.gitlabClient != nil {
		return a.gitlabClient
	}
	return &gitlab.Client{}
}

func (a *App) setGitHubProfileToken(profileID int64, token string) error {
	if ks, ok := a.tokens.(keyring.KeyTokenStore); ok {
		return ks.SetKey(githubProfileKey(profileID), token)
	}
	return nil
}

func (a *App) getGitHubProfileToken(profileID int64) string {
	if ks, ok := a.tokens.(keyring.KeyTokenStore); ok {
		tok, err := ks.GetKey(githubProfileKey(profileID))
		if err == nil {
			return tok
		}
	}
	return ""
}

func (a *App) deleteGitHubProfileToken(profileID int64) {
	if ks, ok := a.tokens.(keyring.KeyTokenStore); ok {
		_ = ks.DeleteKey(githubProfileKey(profileID))
	}
}

func (a *App) ListGitHubProfiles() ([]store.GitHubProfile, error) {
	return a.store.ListGitHubProfiles(a.ctx)
}

func (a *App) AddGitHubProfile(loginOrURL string, token string, isSelf bool) (store.GitHubProfile, error) {
	login, err := github.ParseProfileLogin(loginOrURL)
	if err != nil {
		return store.GitHubProfile{}, err
	}
	tok := strings.TrimSpace(token)
	p, err := a.store.UpsertGitHubProfile(a.ctx, store.GitHubProfile{
		Login:    login,
		IsSelf:   isSelf,
		HasToken: tok != "",
	})
	if err != nil {
		return store.GitHubProfile{}, err
	}
	if tok != "" {
		if err := a.setGitHubProfileToken(p.ID, tok); err != nil {
			return store.GitHubProfile{}, fmt.Errorf("failed to store GitHub token in OS keyring: %w", err)
		}
	}
	_, _ = a.syncGitHubProfileInternal(p.ID)
	updated, err := a.store.GetGitHubProfile(a.ctx, p.ID)
	if err != nil {
		return p, nil
	}
	return updated, nil
}

func (a *App) AddGitLabProfile(usernameOrURL string, token string, isSelf bool) (store.GitHubProfile, error) {
	baseURL, username, err := gitlab.ParseProfileInput(usernameOrURL)
	if err != nil {
		return store.GitHubProfile{}, err
	}
	tok := strings.TrimSpace(token)
	p, err := a.store.UpsertGitHubProfile(a.ctx, store.GitHubProfile{
		Provider: "gitlab",
		BaseURL:  baseURL,
		Login:    username,
		IsSelf:   isSelf,
		HasToken: tok != "",
	})
	if err != nil {
		return store.GitHubProfile{}, err
	}
	if tok != "" {
		if err := a.setGitHubProfileToken(p.ID, tok); err != nil {
			return store.GitHubProfile{}, fmt.Errorf("failed to store GitLab token in OS keyring: %w", err)
		}
	}
	_, _ = a.syncGitHubProfileInternal(p.ID)
	updated, err := a.store.GetGitHubProfile(a.ctx, p.ID)
	if err != nil {
		return p, nil
	}
	return updated, nil
}

func (a *App) SyncGitHubProfile(profileID int64) (store.GitHubProfileDetail, error) {
	return a.syncGitHubProfileInternal(profileID)
}

func (a *App) syncGitHubProfileInternal(profileID int64) (store.GitHubProfileDetail, error) {
	prof, err := a.store.GetGitHubProfile(a.ctx, profileID)
	if err != nil {
		return store.GitHubProfileDetail{}, err
	}
	token := a.getGitHubProfileToken(profileID)
	var payload github.ProfilePayload
	if prof.Provider == "gitlab" {
		payload, err = a.glClient().FetchProfile(a.ctx, prof.BaseURL, prof.Login, token)
	} else {
		payload, err = a.ghClient().FetchProfile(a.ctx, prof.Login, token)
	}
	if err != nil {
		_ = a.store.UpdateGitHubProfileError(a.ctx, profileID, err.Error())
		return store.GitHubProfileDetail{}, err
	}

	now := time.Now().Unix()
	updatedProfile := store.GitHubProfile{
		Login:           payload.Profile.Login,
		DisplayName:     payload.Profile.DisplayName,
		AvatarURL:       payload.Profile.AvatarURL,
		Bio:             payload.Profile.Bio,
		Company:         payload.Profile.Company,
		Location:        payload.Profile.Location,
		Blog:            payload.Profile.Blog,
		HTMLURL:         payload.Profile.HTMLURL,
		PublicRepos:     payload.Profile.PublicRepos,
		Followers:       payload.Profile.Followers,
		Following:       payload.Profile.Following,
		GitHubCreatedAt: payload.Profile.CreatedAt,
		HasToken:        token != "" || prof.HasToken,
		LastSyncedAt:    &now,
	}

	repos := make([]store.GitHubProfileRepo, 0, len(payload.Repos))
	for _, r := range payload.Repos {
		repos = append(repos, store.GitHubProfileRepo{
			ProfileID:   profileID,
			RepoName:    r.RepoName,
			FullName:    r.FullName,
			Description: r.Description,
			Language:    r.Language,
			Stars:       r.Stars,
			Forks:       r.Forks,
			OpenIssues:  r.OpenIssues,
			IsPrivate:   r.IsPrivate,
			IsFork:      r.IsFork,
			CloneURL:    r.CloneURL,
			HTMLURL:     r.HTMLURL,
			PushedAt:    r.PushedAt,
		})
	}

	activity := make([]store.GitHubProfileActivity, 0, len(payload.Activity))
	for _, act := range payload.Activity {
		activity = append(activity, store.GitHubProfileActivity{
			ProfileID: profileID,
			DayBucket: act.DayBucket,
			Commits:   act.Commits,
			PRs:       act.PRs,
			Issues:    act.Issues,
		})
	}

	if err := a.store.ReplaceGitHubProfileData(a.ctx, profileID, updatedProfile, repos, activity); err != nil {
		return store.GitHubProfileDetail{}, err
	}
	return a.store.GetGitHubProfileDetail(a.ctx, profileID)
}

func (a *App) GetGitHubProfileDetail(profileID int64) (store.GitHubProfileDetail, error) {
	return a.store.GetGitHubProfileDetail(a.ctx, profileID)
}

func (a *App) FetchGitHubYearActivity(profileID int64, year int) (github.YearActivityPayload, error) {
	prof, err := a.store.GetGitHubProfile(a.ctx, profileID)
	if err != nil {
		return github.YearActivityPayload{}, err
	}
	token := a.getGitHubProfileToken(profileID)
	if prof.Provider == "gitlab" {
		payload, err := a.glClient().FetchContributionsForYear(a.ctx, prof.BaseURL, prof.Login, token, year)
		if err != nil {
			return github.YearActivityPayload{}, err
		}
		return stampActivityProfileID(payload, profileID), nil
	}
	payload, err := a.ghClient().FetchContributionsForYear(a.ctx, prof.Login, token, year)
	if err != nil {
		return github.YearActivityPayload{}, err
	}
	return stampActivityProfileID(payload, profileID), nil
}

func stampActivityProfileID(payload github.YearActivityPayload, profileID int64) github.YearActivityPayload {
	for i := range payload.Activity {
		payload.Activity[i].ProfileID = profileID
	}
	return payload
}

func (a *App) FetchGitHubRangeActivity(profileID int64, fromDate, toDate string) (github.YearActivityPayload, error) {
	prof, err := a.store.GetGitHubProfile(a.ctx, profileID)
	if err != nil {
		return github.YearActivityPayload{}, err
	}
	token := a.getGitHubProfileToken(profileID)
	if prof.Provider == "gitlab" {
		fromClean := strings.TrimSpace(fromDate)
		toClean := strings.TrimSpace(toDate)
		fromTime, err := time.Parse("2006-01-02", fromClean)
		if err != nil {
			return github.YearActivityPayload{}, fmt.Errorf("invalid fromDate %q (expected YYYY-MM-DD): %w", fromDate, err)
		}
		toTime, err := time.Parse("2006-01-02", toClean)
		if err != nil {
			return github.YearActivityPayload{}, fmt.Errorf("invalid toDate %q (expected YYYY-MM-DD): %w", toDate, err)
		}
		if fromTime.After(toTime) {
			return github.YearActivityPayload{}, fmt.Errorf("fromDate %q must not be after toDate %q", fromClean, toClean)
		}

		out := github.YearActivityPayload{
			Year:     fromTime.Year(),
			Activity: make([]github.ActivityDay, 0),
			TopRepos: make([]github.YearRepoContribution, 0),
		}
		repoMap := make(map[string]*github.YearRepoContribution)
		for y := fromTime.Year(); y <= toTime.Year(); y++ {
			yearData, err := a.glClient().FetchContributionsForYear(a.ctx, prof.BaseURL, prof.Login, token, y)
			if err != nil {
				return github.YearActivityPayload{}, err
			}
			for _, d := range yearData.Activity {
				if d.DayBucket >= fromClean && d.DayBucket <= toClean {
					out.Activity = append(out.Activity, d)
					out.Total += d.Commits
				}
			}
			for _, r := range yearData.TopRepos {
				if existing, ok := repoMap[r.FullName]; ok {
					existing.Commits += r.Commits
					if existing.Language == "" {
						existing.Language = r.Language
					}
				} else {
					cp := r
					repoMap[r.FullName] = &cp
				}
			}
		}
		sort.Slice(out.Activity, func(i, j int) bool {
			return out.Activity[i].DayBucket < out.Activity[j].DayBucket
		})
		for _, r := range repoMap {
			out.TopRepos = append(out.TopRepos, *r)
		}
		sort.Slice(out.TopRepos, func(i, j int) bool {
			if out.TopRepos[i].Commits != out.TopRepos[j].Commits {
				return out.TopRepos[i].Commits > out.TopRepos[j].Commits
			}
			return out.TopRepos[i].FullName < out.TopRepos[j].FullName
		})
		return stampActivityProfileID(out, profileID), nil
	}
	payload, err := a.ghClient().FetchContributionsForRange(a.ctx, prof.Login, token, fromDate, toDate)
	if err != nil {
		return github.YearActivityPayload{}, err
	}
	return stampActivityProfileID(payload, profileID), nil
}

func (a *App) SetSelfGitHubProfile(profileID int64) error {
	return a.store.SetSelfGitHubProfile(a.ctx, profileID)
}

func (a *App) UpdateGitHubProfileToken(profileID int64, token string) (store.GitHubProfileDetail, error) {
	tok := strings.TrimSpace(token)
	if tok == "" {
		a.deleteGitHubProfileToken(profileID)
		if err := a.store.UpdateGitHubProfileHasToken(a.ctx, profileID, false); err != nil {
			return store.GitHubProfileDetail{}, err
		}
	} else {
		if err := a.setGitHubProfileToken(profileID, tok); err != nil {
			return store.GitHubProfileDetail{}, fmt.Errorf("failed to store GitHub token in OS keyring: %w", err)
		}
		if err := a.store.UpdateGitHubProfileHasToken(a.ctx, profileID, true); err != nil {
			return store.GitHubProfileDetail{}, err
		}
	}
	return a.SyncGitHubProfile(profileID)
}

func (a *App) TrackGitHubProfileRepo(profileID int64, cloneURL, repoName, cloneMode string) (store.Repository, error) {
	prof, _ := a.store.GetGitHubProfile(a.ctx, profileID)
	token := a.getGitHubProfileToken(profileID)
	if prof.Provider == "gitlab" && token != "" && !strings.Contains(token, ":") {
		token = "oauth2:" + token
	}
	r, err := a.repoMgr.AddRemoteWithMode(a.ctx, cloneURL, repoName, token, cloneMode)
	return r, friendlyRepoError(err)
}

func (a *App) RemoveGitHubProfile(profileID int64) error {
	if err := a.store.DeleteGitHubProfile(a.ctx, profileID); err != nil {
		return err
	}
	a.deleteGitHubProfileToken(profileID)
	return nil
}

func (a *App) ListUnifiedProfiles() ([]store.UnifiedProfile, error) {
	return a.store.ListUnifiedProfiles(a.ctx)
}

func (a *App) CreateUnifiedProfile(displayName string, memberIDs []int64) (store.UnifiedProfile, error) {
	avatarURL := ""
	for _, id := range memberIDs {
		p, err := a.store.GetGitHubProfile(a.ctx, id)
		if err == nil && strings.TrimSpace(p.AvatarURL) != "" {
			avatarURL = p.AvatarURL
			break
		}
	}
	return a.store.CreateUnifiedProfile(a.ctx, displayName, avatarURL, memberIDs)
}

func (a *App) DeleteUnifiedProfile(id int64) error {
	return a.store.DeleteUnifiedProfile(a.ctx, id)
}

func (a *App) StartGitHubDeviceFlow() (github.DeviceCodeResponse, error) {
	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	resp, err := a.ghClient().StartDeviceFlow(ctx, github.DefaultOAuthClientID)
	if err != nil {
		return github.DeviceCodeResponse{}, err
	}
	if a.ctx != nil && resp.VerificationURI != "" {
		wailsruntime.BrowserOpenURL(a.ctx, resp.VerificationURI)
	}
	return resp, nil
}

func (a *App) CompleteGitHubDeviceFlow(deviceCode string, intervalSec int) (store.GitHubProfile, error) {
	parentCtx := a.ctx
	if parentCtx == nil {
		parentCtx = context.Background()
	}
	ctx, cancel := context.WithTimeout(parentCtx, 15*time.Minute)

	a.deviceFlowMu.Lock()
	if a.deviceFlowCancel != nil {
		a.deviceFlowCancel()
	}
	a.deviceFlowSeq++
	seq := a.deviceFlowSeq
	a.deviceFlowCancel = cancel
	a.deviceFlowMu.Unlock()

	defer func() {
		cancel()
		a.deviceFlowMu.Lock()
		if a.deviceFlowSeq == seq {
			a.deviceFlowCancel = nil
		}
		a.deviceFlowMu.Unlock()
	}()

	token, err := a.ghClient().PollDeviceToken(ctx, github.DefaultOAuthClientID, deviceCode, intervalSec)
	if err != nil {
		return store.GitHubProfile{}, err
	}
	login, err := a.ghClient().FetchAuthenticatedUserLogin(ctx, token)
	if err != nil {
		return store.GitHubProfile{}, err
	}
	return a.AddGitHubProfile(login, token, true)
}

func (a *App) CancelGitHubDeviceFlow() {
	a.deviceFlowMu.Lock()
	cancel := a.deviceFlowCancel
	a.deviceFlowCancel = nil
	a.deviceFlowMu.Unlock()
	if cancel != nil {
		cancel()
	}
}

func (a *App) StartGitLabDeviceFlow() (github.DeviceCodeResponse, error) {
	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	resp, err := a.glClient().StartDeviceFlow(ctx, gitlab.DefaultBaseURL, gitlab.DefaultOAuthClientID)
	if err != nil {
		return github.DeviceCodeResponse{}, err
	}
	if a.ctx != nil && resp.VerificationURI != "" {
		wailsruntime.BrowserOpenURL(a.ctx, resp.VerificationURI)
	}
	return resp, nil
}

func (a *App) CompleteGitLabDeviceFlow(deviceCode string, intervalSec int) (store.GitHubProfile, error) {
	parentCtx := a.ctx
	if parentCtx == nil {
		parentCtx = context.Background()
	}
	ctx, cancel := context.WithTimeout(parentCtx, 15*time.Minute)

	a.deviceFlowMu.Lock()
	if a.deviceFlowCancel != nil {
		a.deviceFlowCancel()
	}
	a.deviceFlowSeq++
	seq := a.deviceFlowSeq
	a.deviceFlowCancel = cancel
	a.deviceFlowMu.Unlock()

	defer func() {
		cancel()
		a.deviceFlowMu.Lock()
		if a.deviceFlowSeq == seq {
			a.deviceFlowCancel = nil
		}
		a.deviceFlowMu.Unlock()
	}()

	token, err := a.glClient().PollDeviceToken(ctx, gitlab.DefaultBaseURL, gitlab.DefaultOAuthClientID, deviceCode, intervalSec)
	if err != nil {
		return store.GitHubProfile{}, err
	}
	username, err := a.glClient().FetchAuthenticatedUsername(ctx, gitlab.DefaultBaseURL, token)
	if err != nil {
		return store.GitHubProfile{}, err
	}
	return a.AddGitLabProfile("https://gitlab.com/"+username, token, true)
}

func (a *App) GetDashboard(q analytics.AnalyticsQuery) (analytics.DashboardResponse, error) {
	return a.analytics.GetDashboard(a.ctx, q)
}

func (a *App) GetTeamInsights(q analytics.AnalyticsQuery) (analytics.TeamInsights, error) {
	key, err := json.Marshal(q)
	if err != nil {
		return a.getTeamInsights(q)
	}
	v, err, _ := a.teamInsightsGroup.Do(string(key), func() (any, error) {
		return a.getTeamInsights(q)
	})
	if err != nil {
		return analytics.TeamInsights{}, err
	}
	return v.(analytics.TeamInsights), nil
}

func (a *App) getTeamInsights(q analytics.AnalyticsQuery) (analytics.TeamInsights, error) {
	commits, err := a.store.QueryCommitsWithFiles(a.ctx, q.RepoIDs, q.BranchMode, q.BranchName, q.ExcludeMerges, q.FromUnix, q.ToUnix, q.FirstParent)
	if err != nil {
		return analytics.TeamInsights{}, err
	}
	aliases, err := a.store.ListAliasGroups(a.ctx)
	if err != nil {
		return analytics.TeamInsights{}, err
	}
	var matcher *filter.Matcher
	if q.NoiseFilterEnabled {
		rules, err := a.store.ListNoiseRules(a.ctx)
		if err != nil {
			return analytics.TeamInsights{}, err
		}
		matcher = filter.NewMatcher(rules)
	}
	return analytics.ComputeTeamInsights(commits, aliases, matcher, q.HideNoiseOnlyCommits, q.TimezoneMode), nil
}

func (a *App) GetContributorDetail(q analytics.ContributorDetailQuery) (analytics.ContributorDetailResponse, error) {
	return a.analytics.GetContributorDetail(a.ctx, q)
}

func (a *App) ListAliases() (AliasState, error) {
	groups, err := a.store.ListAliasGroups(a.ctx)
	if err != nil {
		return AliasState{}, err
	}
	if groups == nil {
		groups = []store.AliasGroup{}
	}
	raw, err := a.store.ListRawAuthorIdentities(a.ctx)
	if err != nil {
		return AliasState{}, err
	}
	grouped := make(map[string]bool)
	for _, g := range groups {
		for _, m := range g.MemberEmails {
			grouped[m] = true
		}
	}
	ungrouped := make([]store.RawAuthorIdentity, 0)
	for _, r := range raw {
		if !grouped[r.EmailNorm] {
			ungrouped = append(ungrouped, r)
		}
	}
	suggestions := identity.SuggestDuplicates(raw, groups)
	if suggestions == nil {
		suggestions = []identity.DuplicateSuggestion{}
	}
	return AliasState{
		Groups:      groups,
		Ungrouped:   ungrouped,
		Suggestions: suggestions,
	}, nil
}

func (a *App) SaveAliasGroup(g store.AliasGroup) (store.AliasGroup, error) {
	saved, err := a.store.SaveAliasGroup(a.ctx, g, "manual")
	if err == nil {
		a.invalidateAnalyticsCache()
	}
	return saved, err
}

func (a *App) DeleteAliasGroup(groupID int64) error {
	err := a.store.DeleteAliasGroup(a.ctx, groupID)
	if err == nil {
		a.invalidateAnalyticsCache()
	}
	return err
}

func (a *App) ImportMailmap(repoID int64) (int, error) {
	content, err := a.repoMgr.ReadMailmap(a.ctx, repoID)
	if err != nil || strings.TrimSpace(content) == "" {
		return 0, err
	}
	entries := identity.ParseMailmap(content)
	byProper := make(map[string]*store.AliasGroup)
	for _, e := range entries {
		g, ok := byProper[e.ProperEmail]
		if !ok {
			g = &store.AliasGroup{
				CanonicalName:  e.ProperName,
				CanonicalEmail: e.ProperEmail,
				MemberEmails:   []string{e.ProperEmail},
			}
			byProper[e.ProperEmail] = g
		}
		g.MemberEmails = append(g.MemberEmails, e.CommitEmail)
	}
	count := 0
	for _, g := range byProper {
		if _, err := a.store.SaveAliasGroup(a.ctx, *g, "mailmap"); err != nil {
			return count, err
		}
		count++
	}
	a.invalidateAnalyticsCache()
	return count, nil
}

func (a *App) ListNoiseRules() ([]store.NoiseRule, error) {
	return a.store.ListNoiseRules(a.ctx)
}

func (a *App) SaveNoiseRules(rules []store.NoiseRule) error {
	err := a.store.SaveNoiseRules(a.ctx, rules)
	if err == nil {
		a.invalidateAnalyticsCache()
	}
	return err
}

func (a *App) ResetNoiseRulesToDefault() ([]store.NoiseRule, error) {
	rules, err := a.store.ResetNoiseRulesToDefault(a.ctx)
	if err == nil {
		a.invalidateAnalyticsCache()
	}
	return rules, err
}

type UISession struct {
	ViewMode               string  `json:"viewMode"`
	SelectedRepoIDs        []int64 `json:"selectedRepoIds"`
	SelectedProfileIDs     []int64 `json:"selectedProfileIds"`
	ActiveUnifiedProfileID int64   `json:"activeUnifiedProfileId"`
}

func (a *App) GetUISession() (UISession, error) {
	session := UISession{ViewMode: "dashboard", SelectedRepoIDs: []int64{}, SelectedProfileIDs: []int64{}}
	raw, err := a.store.GetSetting(a.ctx, "ui_session")
	if err != nil || strings.TrimSpace(raw) == "" {
		return session, nil
	}
	if err := json.Unmarshal([]byte(raw), &session); err != nil {
		return UISession{ViewMode: "dashboard", SelectedRepoIDs: []int64{}, SelectedProfileIDs: []int64{}}, nil
	}
	switch session.ViewMode {
	case "dashboard", "profile", "compare-profiles", "unified-profile":
	default:
		session.ViewMode = "dashboard"
	}
	if session.SelectedRepoIDs == nil {
		session.SelectedRepoIDs = []int64{}
	}
	if session.SelectedProfileIDs == nil {
		session.SelectedProfileIDs = []int64{}
	}
	return session, nil
}

func (a *App) SaveUISession(session UISession) error {
	if session.SelectedRepoIDs == nil {
		session.SelectedRepoIDs = []int64{}
	}
	if session.SelectedProfileIDs == nil {
		session.SelectedProfileIDs = []int64{}
	}
	data, err := json.Marshal(session)
	if err != nil {
		return err
	}
	return a.store.SetSetting(a.ctx, "ui_session", string(data))
}

func (a *App) GetSettings() (AppSettings, error) {
	theme, _ := a.store.GetSetting(a.ctx, "theme")
	if theme == "" {
		theme = "dark"
	}
	avatars, _ := a.store.GetSetting(a.ctx, "avatars_online_enabled")
	gitBin, _ := a.store.GetSetting(a.ctx, "git_binary_path")
	autoCheck, _ := a.store.GetSetting(a.ctx, "auto_check_updates")
	lang, _ := a.store.GetSetting(a.ctx, "language")
	if lang == "" {
		lang = "en"
	}
	customTheme, _ := a.store.GetSetting(a.ctx, "custom_theme")
	lastSeenVersion, _ := a.store.GetSetting(a.ctx, "last_seen_version")
	autoSyncStr, _ := a.store.GetSetting(a.ctx, "auto_sync_interval_min")
	autoSyncIntervalMin, err := strconv.Atoi(strings.TrimSpace(autoSyncStr))
	if err != nil || autoSyncIntervalMin < 0 {
		autoSyncIntervalMin = 0
	}
	detectRenamesSetting, _ := a.store.GetSetting(a.ctx, "detect_renames")
	timezoneMode, _ := a.store.GetSetting(a.ctx, "timezone_mode")
	if timezoneMode != "author" {
		timezoneMode = "utc"
	}
	return AppSettings{
		Theme:                theme,
		AvatarsOnlineEnabled: avatars != "false",
		GitBinaryPath:        gitBin,
		AutoCheckUpdates:     autoCheck != "false",
		Language:             lang,
		CustomTheme:          customTheme,
		AutoSyncIntervalMin:  autoSyncIntervalMin,
		DetectRenames:        detectRenamesSetting != "false",
		TimezoneMode:         timezoneMode,
		LastSeenVersion:      lastSeenVersion,
	}, nil
}

func (a *App) SaveSettings(s AppSettings) error {
	if err := a.store.SetSetting(a.ctx, "theme", s.Theme); err != nil {
		return err
	}
	av := "false"
	if s.AvatarsOnlineEnabled {
		av = "true"
	}
	if err := a.store.SetSetting(a.ctx, "avatars_online_enabled", av); err != nil {
		return err
	}
	if err := a.store.SetSetting(a.ctx, "git_binary_path", s.GitBinaryPath); err != nil {
		return err
	}
	ac := "false"
	if s.AutoCheckUpdates {
		ac = "true"
	}
	if err := a.store.SetSetting(a.ctx, "auto_check_updates", ac); err != nil {
		return err
	}
	lang := s.Language
	if lang == "" {
		lang = "en"
	}
	if err := a.store.SetSetting(a.ctx, "language", lang); err != nil {
		return err
	}
	if err := a.store.SetSetting(a.ctx, "custom_theme", s.CustomTheme); err != nil {
		return err
	}
	autoSyncInterval := s.AutoSyncIntervalMin
	if autoSyncInterval < 0 {
		autoSyncInterval = 0
	}
	if err := a.store.SetSetting(a.ctx, "auto_sync_interval_min", strconv.Itoa(autoSyncInterval)); err != nil {
		return err
	}
	detectRenames := "false"
	if s.DetectRenames {
		detectRenames = "true"
	}
	if err := a.store.SetSetting(a.ctx, "detect_renames", detectRenames); err != nil {
		return err
	}
	tzMode := s.TimezoneMode
	if tzMode != "author" {
		tzMode = "utc"
	}
	if err := a.store.SetSetting(a.ctx, "timezone_mode", tzMode); err != nil {
		return err
	}
	if a.repoMgr != nil {
		a.repoMgr.SetRenameDetection(s.DetectRenames)
	}
	if v := strings.TrimSpace(s.LastSeenVersion); v != "" {
		if err := a.store.SetSetting(a.ctx, "last_seen_version", v); err != nil {
			return err
		}
	}
	a.runner.SetBinary(s.GitBinaryPath)
	return nil
}

func (a *App) GetAppVersion() string {
	return updater.AppVersion
}

func (a *App) CheckForUpdate() (updater.UpdateInfo, error) {
	client := &updater.Client{}
	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	if a.store != nil {
		if profiles, err := a.store.ListGitHubProfiles(ctx); err == nil {
			for _, p := range profiles {
				if p.Provider == "" || p.Provider == "github" {
					if tok := strings.TrimSpace(a.getGitHubProfileToken(p.ID)); tok != "" {
						client.Token = tok
						break
					}
				}
			}
		}
	}
	return client.CheckForUpdate(ctx, updater.AppVersion)
}

func (a *App) InstallUpdate(info updater.UpdateInfo) error {
	if info.AssetURL == "" {
		if a.ctx != nil && info.ReleaseURL != "" {
			wailsruntime.BrowserOpenURL(a.ctx, info.ReleaseURL)
		}
		return nil
	}

	emitProgress := func(p updater.UpdateProgress) {
		if a.ctx != nil {
			wailsruntime.EventsEmit(a.ctx, "update:progress", p)
		}
	}
	fail := func(err error) error {
		emitProgress(updater.UpdateProgress{
			Stage:   "error",
			Message: err.Error(),
		})
		return err
	}

	currentExe, exeErr := os.Executable()
	var tmpDir string
	var err error
	if exeErr == nil {
		switch runtime.GOOS {
		case "darwin":
			// Prefer staging next to the enclosing .app bundle for atomic same-volume rename.
			appDir := filepath.Dir(currentExe)
			for {
				if strings.HasSuffix(strings.ToLower(filepath.Base(appDir)), ".app") {
					tmpDir, err = os.MkdirTemp(filepath.Dir(appDir), "gitcheckcommits-update-*")
					break
				}
				parent := filepath.Dir(appDir)
				if parent == appDir {
					break
				}
				appDir = parent
			}
			if tmpDir == "" && err == nil {
				tmpDir, err = os.MkdirTemp("", "gitcheckcommits-update-*")
			}
		case "windows":
			tmpDir, err = os.MkdirTemp(filepath.Dir(currentExe), "gcc-update-*")
		case "linux":
			tmpDir, err = os.MkdirTemp(filepath.Dir(currentExe), "gitcheckcommits-update-*")
		default:
			tmpDir, err = os.MkdirTemp("", "gitcheckcommits-update-*")
		}
		if err != nil {
			tmpDir, err = os.MkdirTemp("", "gitcheckcommits-update-*")
		}
	} else {
		tmpDir, err = os.MkdirTemp("", "gitcheckcommits-update-*")
	}
	if err != nil {
		return fail(fmt.Errorf("failed to create temp directory: %w", err))
	}
	defer os.RemoveAll(tmpDir)

	assetName := info.AssetName
	if assetName == "" {
		assetName = updater.ExpectedAssetName(runtime.GOOS, runtime.GOARCH)
	}
	if assetName == "" {
		assetName = "update-asset"
	}
	tmpPath := filepath.Join(tmpDir, assetName)

	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	client := &updater.Client{}
	if err := client.DownloadAndVerifyWithProgress(ctx, info.AssetURL, info.ChecksumsURL, assetName, tmpPath, emitProgress); err != nil {
		return fail(err)
	}

	if currentExe == "" {
		currentExe, exeErr = os.Executable()
		if exeErr != nil {
			return fail(fmt.Errorf("failed to resolve current executable: %w", exeErr))
		}
	}

	emitProgress(updater.UpdateProgress{
		Stage:   "installing",
		Percent: 100,
		Message: "Installing update...",
	})

	switch runtime.GOOS {
	case "windows":
		if err := updater.ApplyWindowsUpdate(currentExe, tmpPath); err != nil {
			return fail(err)
		}
		installPath := updater.InstalledPath(currentExe)
		if err := updater.BeginUpdateTrial(installPath); err != nil {
			_ = updater.RollbackUpdate(installPath)
			return fail(err)
		}
		emitProgress(updater.UpdateProgress{
			Stage:   "done",
			Percent: 100,
			Message: "Restarting...",
		})
		if err := exec.Command(currentExe).Start(); err != nil {
			_ = updater.RollbackUpdate(installPath)
			return fail(fmt.Errorf("failed to relaunch updated application: %w", err))
		}
		if a.ctx != nil {
			wailsruntime.Quit(a.ctx)
		}
		return nil

	case "darwin":
		appPath, err := updater.ApplyMacOSUpdate(currentExe, tmpPath, tmpDir)
		if err != nil {
			return fail(err)
		}
		installPath := updater.InstalledPath(appPath)
		if err := updater.BeginUpdateTrial(installPath); err != nil {
			_ = updater.RollbackUpdate(installPath)
			return fail(err)
		}
		emitProgress(updater.UpdateProgress{
			Stage:   "done",
			Percent: 100,
			Message: "Restarting...",
		})
		if err := exec.Command("open", "-n", appPath).Start(); err != nil {
			_ = updater.RollbackUpdate(installPath)
			return fail(fmt.Errorf("failed to relaunch updated application: %w", err))
		}
		if a.ctx != nil {
			wailsruntime.Quit(a.ctx)
		}
		return nil

	case "linux":
		if err := updater.ApplyLinuxUpdate(currentExe, tmpPath, tmpDir); err != nil {
			return fail(err)
		}
		installPath := updater.InstalledPath(currentExe)
		if err := updater.BeginUpdateTrial(installPath); err != nil {
			_ = updater.RollbackUpdate(installPath)
			return fail(err)
		}
		emitProgress(updater.UpdateProgress{
			Stage:   "done",
			Percent: 100,
			Message: "Restarting...",
		})
		if err := exec.Command(currentExe).Start(); err != nil {
			_ = updater.RollbackUpdate(installPath)
			return fail(fmt.Errorf("failed to relaunch updated application: %w", err))
		}
		if a.ctx != nil {
			wailsruntime.Quit(a.ctx)
		}
		return nil
	}

	if a.ctx != nil && info.ReleaseURL != "" {
		wailsruntime.BrowserOpenURL(a.ctx, info.ReleaseURL)
	}
	return nil
}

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
	outPath, err := a.saveDialog("contributors-report.json", "*.json")
	if err != nil || outPath == "" {
		return "", err
	}
	dash, err := a.analytics.GetDashboard(a.ctx, q)
	if err != nil {
		return "", err
	}
	f, err := os.Create(outPath)
	if err != nil {
		return "", err
	}
	defer f.Close()
	if err := exporter.WriteReportJSON(f, q, dash); err != nil {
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

const (
	maxFetchedImageBytes = 2 << 20
	maxImageCacheEntries = 64
)

var imageHostAllowlist = map[string]struct{}{
	"github.com":                    {},
	"avatars.githubusercontent.com": {},
	"www.gravatar.com":              {},
}

func parseAllowedImageURL(raw string) (*url.URL, error) {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return nil, fmt.Errorf("invalid image URL: only http and https URLs are allowed")
	}
	if parsed.User != nil {
		return nil, fmt.Errorf("invalid image URL: credentials are not allowed")
	}
	host := strings.ToLower(strings.TrimSuffix(parsed.Hostname(), "."))
	if _, ok := imageHostAllowlist[host]; !ok {
		return nil, fmt.Errorf("image host is not allowed: %s", host)
	}
	if p := parsed.Port(); p != "" && !((parsed.Scheme == "https" && p == "443") || (parsed.Scheme == "http" && p == "80")) {
		return nil, fmt.Errorf("image URL port is not allowed: %s", p)
	}
	return parsed, nil
}

func isBlockedImageIP(ip net.IP) bool {
	if ip == nil {
		return true
	}
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsUnspecified() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsMulticast() {
		return true
	}
	if ip4 := ip.To4(); ip4 != nil && ip4[0] == 100 && ip4[1] >= 64 && ip4[1] <= 127 {
		return true
	}
	return false
}

func (a *App) lookupImageIPs(ctx context.Context, host string) ([]net.IPAddr, error) {
	if a.imageLookupIP != nil {
		return a.imageLookupIP(ctx, host)
	}
	return net.DefaultResolver.LookupIPAddr(ctx, host)
}

func (a *App) validateImageHost(ctx context.Context, host string) error {
	ips, err := a.lookupImageIPs(ctx, host)
	if err != nil {
		return fmt.Errorf("failed to resolve image host %s: %w", host, err)
	}
	if len(ips) == 0 {
		return fmt.Errorf("image host %s resolved to no addresses", host)
	}
	for _, item := range ips {
		if isBlockedImageIP(item.IP) {
			return fmt.Errorf("image host %s resolves to a blocked address", host)
		}
	}
	return nil
}

func validateImageURLWithLookup(ctx context.Context, rawURL string, lookup imageIPLookup) (*url.URL, error) {
	parsed, err := parseAllowedImageURL(rawURL)
	if err != nil {
		return nil, err
	}
	ips, err := lookup(ctx, strings.ToLower(strings.TrimSuffix(parsed.Hostname(), ".")))
	if err != nil {
		return nil, fmt.Errorf("failed to resolve image host: %w", err)
	}
	if len(ips) == 0 {
		return nil, fmt.Errorf("image host resolved to no addresses")
	}
	for _, item := range ips {
		if isBlockedImageIP(item.IP) {
			return nil, fmt.Errorf("image host resolves to a blocked address")
		}
	}
	return parsed, nil
}

type imageIPLookup func(ctx context.Context, host string) ([]net.IPAddr, error)

func (a *App) imageClient() *http.Client {
	lookup := imageIPLookup(func(ctx context.Context, host string) ([]net.IPAddr, error) {
		return a.lookupImageIPs(ctx, host)
	})
	checkRedirect := func(req *http.Request, via []*http.Request) error {
		if len(via) >= 5 {
			return fmt.Errorf("too many image redirects")
		}
		_, err := validateImageURLWithLookup(req.Context(), req.URL.String(), lookup)
		return err
	}
	if a.imageHTTPClient != nil {
		client := *a.imageHTTPClient
		prev := client.CheckRedirect
		client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
			if err := checkRedirect(req, via); err != nil {
				return err
			}
			if prev != nil {
				return prev(req, via)
			}
			return nil
		}
		if client.Timeout == 0 {
			client.Timeout = 10 * time.Second
		}
		return &client
	}
	dialer := &net.Dialer{Timeout: 5 * time.Second}
	transport := &http.Transport{
		Proxy:               nil,
		TLSHandshakeTimeout: 10 * time.Second,
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			host, port, err := net.SplitHostPort(addr)
			if err != nil {
				return nil, err
			}
			ips, err := lookup(ctx, host)
			if err != nil {
				return nil, err
			}
			var lastErr error
			for _, item := range ips {
				if isBlockedImageIP(item.IP) {
					continue
				}
				conn, err := dialer.DialContext(ctx, network, net.JoinHostPort(item.IP.String(), port))
				if err == nil {
					return conn, nil
				}
				lastErr = err
			}
			if lastErr != nil {
				return nil, lastErr
			}
			return nil, fmt.Errorf("no allowed address for image host %s", host)
		},
	}
	return &http.Client{Timeout: 10 * time.Second, Transport: transport, CheckRedirect: checkRedirect}
}

func (a *App) imageCacheGet(key string) (string, bool) {
	a.imageCacheMu.Lock()
	defer a.imageCacheMu.Unlock()
	cached, ok := a.imageCache[key]
	if !ok {
		return "", false
	}
	for i, k := range a.imageCacheOrder {
		if k == key {
			a.imageCacheOrder = append(a.imageCacheOrder[:i], a.imageCacheOrder[i+1:]...)
			break
		}
	}
	a.imageCacheOrder = append(a.imageCacheOrder, key)
	return cached, true
}

func (a *App) imageCachePut(key, value string) {
	a.imageCacheMu.Lock()
	defer a.imageCacheMu.Unlock()
	if a.imageCache == nil {
		a.imageCache = make(map[string]string)
	}
	if _, exists := a.imageCache[key]; exists {
		for i, k := range a.imageCacheOrder {
			if k == key {
				a.imageCacheOrder = append(a.imageCacheOrder[:i], a.imageCacheOrder[i+1:]...)
				break
			}
		}
	} else if len(a.imageCache) >= maxImageCacheEntries && len(a.imageCacheOrder) > 0 {
		oldest := a.imageCacheOrder[0]
		a.imageCacheOrder = a.imageCacheOrder[1:]
		delete(a.imageCache, oldest)
	}
	a.imageCache[key] = value
	a.imageCacheOrder = append(a.imageCacheOrder, key)
}

func (a *App) FetchImageDataURL(imageURL string) (string, error) {
	rawURL := strings.TrimSpace(imageURL)
	parsed, err := parseAllowedImageURL(rawURL)
	if err != nil {
		return "", err
	}
	if cached, ok := a.imageCacheGet(rawURL); ok {
		return cached, nil
	}

	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	if err := a.validateImageHost(ctx, strings.ToLower(strings.TrimSuffix(parsed.Hostname(), "."))); err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return "", fmt.Errorf("failed to build image request: %w", err)
	}
	req.Header.Set("User-Agent", "GitCheckCommits")

	client := a.imageClient()
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to fetch image: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("image request returned HTTP %d", resp.StatusCode)
	}

	data, err := io.ReadAll(io.LimitReader(resp.Body, maxFetchedImageBytes+1))
	if err != nil {
		return "", fmt.Errorf("failed to read image body: %w", err)
	}
	if len(data) == 0 {
		return "", fmt.Errorf("image body is empty")
	}
	if len(data) > maxFetchedImageBytes {
		return "", fmt.Errorf("image exceeds maximum size of 2 MB")
	}

	mimeType := strings.TrimSpace(resp.Header.Get("Content-Type"))
	if idx := strings.Index(mimeType, ";"); idx != -1 {
		mimeType = strings.TrimSpace(mimeType[:idx])
	}
	mimeType = strings.ToLower(mimeType)
	if mimeType == "" {
		mimeType = http.DetectContentType(data)
		if idx := strings.Index(mimeType, ";"); idx != -1 {
			mimeType = strings.TrimSpace(mimeType[:idx])
		}
		mimeType = strings.ToLower(mimeType)
	}
	if !strings.HasPrefix(mimeType, "image/") {
		return "", fmt.Errorf("unsupported content type: %s", mimeType)
	}

	dataURL := "data:" + mimeType + ";base64," + base64.StdEncoding.EncodeToString(data)

	a.imageCachePut(rawURL, dataURL)

	return dataURL, nil
}

func (a *App) SavePNGFile(defaultName string, dataURL string) (string, error) {
	outPath, err := a.saveDialog(defaultName, "*.png")
	if err != nil || outPath == "" {
		return "", err
	}
	b64 := dataURL
	if idx := strings.Index(b64, ","); idx != -1 {
		b64 = b64[idx+1:]
	}
	raw, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(outPath, raw, 0o644); err != nil {
		return "", err
	}
	return outPath, nil
}

type NamedPNG struct {
	FileName string `json:"fileName"`
	DataURL  string `json:"dataUrl"`
}

func (a *App) SavePNGsToFolder(files []NamedPNG) (string, error) {
	dir, err := wailsruntime.OpenDirectoryDialog(a.ctx, wailsruntime.OpenDialogOptions{
		Title: "Choose folder for PNG export",
	})
	if err != nil || dir == "" {
		return "", err
	}
	for _, f := range files {
		b64 := strings.TrimPrefix(f.DataURL, "data:image/png;base64,")
		if idx := strings.Index(b64, ","); idx != -1 && strings.HasPrefix(b64, "data:") {
			b64 = b64[idx+1:]
		}
		raw, err := base64.StdEncoding.DecodeString(b64)
		if err != nil {
			return "", fmt.Errorf("failed to decode %s: %w", f.FileName, err)
		}
		name := filepath.Base(f.FileName)
		if name == "." || name == "" || name == string(filepath.Separator) {
			continue
		}
		if err := os.WriteFile(filepath.Join(dir, name), raw, 0o644); err != nil {
			return "", fmt.Errorf("failed to write %s: %w", name, err)
		}
	}
	return dir, nil
}
