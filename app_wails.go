package main

import (
	"sync/atomic"

	"github.com/wailsapp/wails/v3/pkg/application"
)

var appQuitting atomic.Bool

func isAppQuitting() bool {
	return appQuitting.Load()
}

func openExternalBrowser(url string) {
	if app := application.Get(); app != nil && url != "" {
		_ = app.Browser.OpenURL(url)
	}
}

func quitApplication() {
	appQuitting.Store(true)
	if app := application.Get(); app != nil {
		app.Quit()
	}
}
