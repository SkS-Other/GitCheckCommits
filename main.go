package main

import (
	"embed"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"

	"github.com/krl76/GitCheckCommits/internal/logging"
	"github.com/krl76/GitCheckCommits/internal/windowstate"
)

const contentSecurityPolicy = "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data: https:; font-src 'self' data:; connect-src 'self'; object-src 'none'; base-uri 'self'; frame-ancestors 'none'"

func withCSP(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", contentSecurityPolicy)
		next.ServeHTTP(w, r)
	})
}

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	cfgDir, err := os.UserConfigDir()
	if err != nil {
		cfgDir = "."
	}
	if _, err := logging.Setup(filepath.Join(cfgDir, "GitCheckCommits", "logs")); err != nil {
		slog.Warn("failed to initialize file logging", "error", err)
	}
	slog.Info("starting GitCheckCommits")
	app := NewApp()

	windowWidth, windowHeight := 1360, 880
	if saved, ok := windowstate.Load(filepath.Join(cfgDir, "GitCheckCommits", "window-state.json")); ok {
		windowWidth, windowHeight = saved.Width, saved.Height
	}
	err = wails.Run(&options.App{
		Title:            "GitCheckCommits",
		Width:            windowWidth,
		Height:           windowHeight,
		MinWidth:         960,
		MinHeight:        640,
		BackgroundColour: &options.RGBA{R: 13, G: 17, B: 23, A: 1},
		AssetServer: &assetserver.Options{
			Assets:     assets,
			Middleware: withCSP,
		},
		OnStartup:     app.startup,
		OnDomReady:    app.domReady,
		OnBeforeClose: app.beforeClose,
		OnShutdown:    app.shutdown,
		Bind: []any{
			app,
		},
	})
	if err != nil {
		slog.Error("wails application exited with error", "error", err)
		os.Exit(1)
	}
}
