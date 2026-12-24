package main

import (
	"context"
	"testing"

	"github.com/krl76/GitCheckCommits/internal/gitexec"
	"github.com/krl76/GitCheckCommits/internal/keyring"
	"github.com/krl76/GitCheckCommits/internal/store"
)

func TestBackgroundAutoSyncLifecycle(t *testing.T) {
	st, err := store.Open("file:" + t.Name() + "?mode=memory&cache=shared")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	app := newAppWithDeps(st, gitexec.NewRunner(""), keyring.NewMemoryStore(), t.TempDir())
	app.ctx = context.Background()

	if err := st.SetSetting(app.ctx, "auto_sync_interval_min", "15"); err != nil {
		t.Fatalf("set setting: %v", err)
	}
	app.restartAutoSync()
	app.autoSyncMu.Lock()
	cancel := app.autoSyncCancel
	app.autoSyncMu.Unlock()
	if cancel == nil {
		t.Fatalf("expected auto sync timer to start")
	}

	app.syncAllRepos(app.ctx)
	app.stopAutoSync()
	app.autoSyncMu.Lock()
	afterStop := app.autoSyncCancel
	app.autoSyncMu.Unlock()
	if afterStop != nil {
		t.Fatalf("expected auto sync timer to stop")
	}

	if err := st.SetSetting(app.ctx, "auto_sync_interval_min", "0"); err != nil {
		t.Fatalf("reset setting: %v", err)
	}
	app.restartAutoSync()
	app.autoSyncMu.Lock()
	disabled := app.autoSyncCancel
	app.autoSyncMu.Unlock()
	if disabled != nil {
		t.Fatalf("expected disabled auto sync timer to stay nil")
	}
	app.shutdown(app.ctx)
}
