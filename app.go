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
	"sync"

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
