package main

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/sync/singleflight"

	"github.com/krl76/GitCheckCommits/internal/analytics"
	"github.com/krl76/GitCheckCommits/internal/gitexec"
	"github.com/krl76/GitCheckCommits/internal/github"
	"github.com/krl76/GitCheckCommits/internal/gitlab"
	"github.com/krl76/GitCheckCommits/internal/identity"
	"github.com/krl76/GitCheckCommits/internal/keyring"
	"github.com/krl76/GitCheckCommits/internal/repo"
	"github.com/krl76/GitCheckCommits/internal/store"
	"github.com/krl76/GitCheckCommits/internal/updater"
	"github.com/krl76/GitCheckCommits/internal/windowstate"
	"github.com/wailsapp/wails/v3/pkg/application"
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
	autoSyncMu        sync.Mutex
	autoSyncCancel    context.CancelFunc
	lifecycleCancel   context.CancelFunc
	syncAllRunning    atomic.Bool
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

func (a *App) ServiceStartup(ctx context.Context, _ application.ServiceOptions) error {
	a.startup(ctx)
	return nil
}

func (a *App) ServiceShutdown() error {
	a.shutdown(a.ctx)
	return nil
}

func (a *App) startup(ctx context.Context) {
	if ctx == nil {
		ctx = context.Background()
	}
	lifecycleCtx, lifecycleCancel := context.WithCancel(ctx)
	a.autoSyncMu.Lock()
	a.ctx = lifecycleCtx
	a.lifecycleCancel = lifecycleCancel
	a.autoSyncMu.Unlock()
	installPath := ""
	if exe, exeErr := os.Executable(); exeErr == nil {
		installPath = updater.InstalledPath(exe)
		if rolledBack, err := updater.HandleUpdateStartup(installPath); err == nil && rolledBack {
			if runtime.GOOS == "darwin" {
				_ = exec.Command("open", "-n", installPath).Start()
			} else {
				_ = exec.Command(exe).Start()
			}
			quitApplication()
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
		if app := application.Get(); app != nil {
			app.Event.Emit(name, data)
		}
	}
	a.openDialog = func() (string, error) {
		app := application.Get()
		if app == nil {
			return "", fmt.Errorf("application is not initialized")
		}
		return app.Dialog.OpenFileWithOptions(&application.OpenFileDialogOptions{
			Title:                "Select Git Repository Folder",
			CanChooseDirectories: true,
			CanChooseFiles:       false,
		}).PromptForSingleSelection()
	}
	a.saveDialog = func(defaultName, pattern string) (string, error) {
		app := application.Get()
		if app == nil {
			return "", fmt.Errorf("application is not initialized")
		}
		return app.Dialog.SaveFileWithOptions(&application.SaveFileDialogOptions{
			Title:    "Export Report",
			Filename: defaultName,
			Filters:  []application.FileFilter{{DisplayName: pattern, Pattern: pattern}},
		}).PromptForSingleSelection()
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
	a.restartAutoSync()
}

func (a *App) saveWindowState(win application.Window) {
	if a.windowStatePath == "" || win == nil {
		return
	}
	width, height := win.Size()
	x, y := win.Position()
	if width > 0 && height > 0 {
		_ = windowstate.Save(a.windowStatePath, windowstate.State{Width: width, Height: height, X: x, Y: y})
	}
}

func (a *App) lifecycleCtx() context.Context {
	a.autoSyncMu.Lock()
	ctx := a.ctx
	a.autoSyncMu.Unlock()
	if ctx == nil {
		return context.Background()
	}
	return ctx
}

func (a *App) shutdown(ctx context.Context) {
	slog.Info("app shutdown")
	a.stopAutoSync()
	a.autoSyncMu.Lock()
	lifecycleCancel := a.lifecycleCancel
	a.lifecycleCancel = nil
	a.autoSyncMu.Unlock()
	if lifecycleCancel != nil {
		lifecycleCancel()
	}
	if a.store != nil {
		_ = a.store.Close()
	}
}

func (a *App) restartAutoSync() {
	a.stopAutoSync()
	if a.store == nil {
		return
	}
	raw, _ := a.store.GetSetting(a.ctx, "auto_sync_interval_min")
	minutes, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || minutes <= 0 {
		return
	}
	parent := a.ctx
	if parent == nil {
		parent = context.Background()
	}
	ctx, cancel := context.WithCancel(parent)
	a.autoSyncMu.Lock()
	a.autoSyncCancel = cancel
	a.autoSyncMu.Unlock()
	go func() {
		ticker := time.NewTicker(time.Duration(minutes) * time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				a.syncAllRepos(ctx)
			}
		}
	}()
}

func (a *App) stopAutoSync() {
	a.autoSyncMu.Lock()
	cancel := a.autoSyncCancel
	a.autoSyncCancel = nil
	a.autoSyncMu.Unlock()
	if cancel != nil {
		cancel()
	}
}

func (a *App) syncAllRepos(ctx context.Context) {
	if a.store == nil || a.repoMgr == nil {
		return
	}
	if !a.syncAllRunning.CompareAndSwap(false, true) {
		slog.Info("sync all already in progress, skipping")
		return
	}
	defer a.syncAllRunning.Store(false)
	repos, err := a.store.ListRepos(ctx)
	if err != nil {
		slog.Warn("auto sync list repos failed", "error", err)
		return
	}
	for _, repo := range repos {
		if ctx.Err() != nil {
			return
		}
		if err := a.repoMgr.Sync(ctx, repo.ID); err != nil {
			slog.Warn("auto sync repository failed", "repo", repo.ID, "error", err)
		}
	}
}
