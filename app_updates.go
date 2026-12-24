package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/krl76/GitCheckCommits/internal/updater"
	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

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
