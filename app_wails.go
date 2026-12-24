package main

import "github.com/wailsapp/wails/v3/pkg/application"

func openExternalBrowser(url string) {
	if app := application.Get(); app != nil && url != "" {
		_ = app.Browser.OpenURL(url)
	}
}

func quitApplication() {
	if app := application.Get(); app != nil {
		app.Quit()
	}
}
