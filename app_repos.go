package main

import (
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/krl76/GitCheckCommits/internal/gitexec"
	"github.com/krl76/GitCheckCommits/internal/repo"
	"github.com/krl76/GitCheckCommits/internal/store"
)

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
