package main

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/krl76/GitCheckCommits/internal/github"
	"github.com/krl76/GitCheckCommits/internal/gitlab"
	"github.com/krl76/GitCheckCommits/internal/keyring"
	"github.com/krl76/GitCheckCommits/internal/store"
	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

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
