package repo

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"runtime"
)

// RevealLocation opens or highlights the repository's local folder or bare cache in the OS file manager.
func (m *Manager) RevealLocation(ctx context.Context, repoID int64) (string, error) {
	r, err := m.store.GetRepo(ctx, repoID)
	if err != nil {
		return "", err
	}
	if _, err := os.Stat(r.CachePath); err != nil {
		return "", fmt.Errorf("location not found on disk: %s", r.CachePath)
	}
	if err := revealInFileManager(r.CachePath); err != nil {
		return "", err
	}
	return r.CachePath, nil
}

func revealInFileManager(targetPath string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", "-R", targetPath)
	case "windows":
		cmd = exec.Command("explorer.exe", "/select,"+targetPath)
	default:
		cmd = exec.Command("xdg-open", targetPath)
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("failed to open file manager: %w", err)
	}
	go func() {
		_ = cmd.Wait()
	}()
	return nil
}
