package main

import (
	"encoding/json"
	"strings"

	"github.com/krl76/GitCheckCommits/internal/analytics"
	"github.com/krl76/GitCheckCommits/internal/filter"
	"github.com/krl76/GitCheckCommits/internal/identity"
	"github.com/krl76/GitCheckCommits/internal/store"
)

func (a *App) GetDashboard(q analytics.AnalyticsQuery) (analytics.DashboardResponse, error) {
	return a.analytics.GetDashboard(a.ctx, q)
}

func (a *App) GetTeamInsights(q analytics.AnalyticsQuery) (analytics.TeamInsights, error) {
	key, err := json.Marshal(q)
	if err != nil {
		return a.getTeamInsights(q)
	}
	v, err, _ := a.teamInsightsGroup.Do(string(key), func() (any, error) {
		return a.getTeamInsights(q)
	})
	if err != nil {
		return analytics.TeamInsights{}, err
	}
	return v.(analytics.TeamInsights), nil
}

func (a *App) getTeamInsights(q analytics.AnalyticsQuery) (analytics.TeamInsights, error) {
	commits, err := a.store.QueryCommitsWithFiles(a.ctx, q.RepoIDs, q.BranchMode, q.BranchName, q.ExcludeMerges, q.FromUnix, q.ToUnix, q.FirstParent)
	if err != nil {
		return analytics.TeamInsights{}, err
	}
	aliases, err := a.store.ListAliasGroups(a.ctx)
	if err != nil {
		return analytics.TeamInsights{}, err
	}
	var matcher *filter.Matcher
	if q.NoiseFilterEnabled {
		rules, err := a.store.ListNoiseRules(a.ctx)
		if err != nil {
			return analytics.TeamInsights{}, err
		}
		matcher = filter.NewMatcher(rules)
	}
	return analytics.ComputeTeamInsights(commits, aliases, matcher, q.HideNoiseOnlyCommits, q.TimezoneMode), nil
}

func (a *App) GetContributorDetail(q analytics.ContributorDetailQuery) (analytics.ContributorDetailResponse, error) {
	return a.analytics.GetContributorDetail(a.ctx, q)
}

func (a *App) ListAliases() (AliasState, error) {
	groups, err := a.store.ListAliasGroups(a.ctx)
	if err != nil {
		return AliasState{}, err
	}
	if groups == nil {
		groups = []store.AliasGroup{}
	}
	raw, err := a.store.ListRawAuthorIdentities(a.ctx)
	if err != nil {
		return AliasState{}, err
	}
	grouped := make(map[string]bool)
	for _, g := range groups {
		for _, m := range g.MemberEmails {
			grouped[m] = true
		}
	}
	ungrouped := make([]store.RawAuthorIdentity, 0)
	for _, r := range raw {
		if !grouped[r.EmailNorm] {
			ungrouped = append(ungrouped, r)
		}
	}
	suggestions := identity.SuggestDuplicates(raw, groups)
	if suggestions == nil {
		suggestions = []identity.DuplicateSuggestion{}
	}
	return AliasState{
		Groups:      groups,
		Ungrouped:   ungrouped,
		Suggestions: suggestions,
	}, nil
}

func (a *App) SaveAliasGroup(g store.AliasGroup) (store.AliasGroup, error) {
	saved, err := a.store.SaveAliasGroup(a.ctx, g, "manual")
	if err == nil {
		a.invalidateAnalyticsCache()
	}
	return saved, err
}

func (a *App) DeleteAliasGroup(groupID int64) error {
	err := a.store.DeleteAliasGroup(a.ctx, groupID)
	if err == nil {
		a.invalidateAnalyticsCache()
	}
	return err
}

func (a *App) ImportMailmap(repoID int64) (int, error) {
	content, err := a.repoMgr.ReadMailmap(a.ctx, repoID)
	if err != nil || strings.TrimSpace(content) == "" {
		return 0, err
	}
	entries := identity.ParseMailmap(content)
	byProper := make(map[string]*store.AliasGroup)
	for _, e := range entries {
		g, ok := byProper[e.ProperEmail]
		if !ok {
			g = &store.AliasGroup{
				CanonicalName:  e.ProperName,
				CanonicalEmail: e.ProperEmail,
				MemberEmails:   []string{e.ProperEmail},
			}
			byProper[e.ProperEmail] = g
		}
		g.MemberEmails = append(g.MemberEmails, e.CommitEmail)
	}
	count := 0
	for _, g := range byProper {
		if _, err := a.store.SaveAliasGroup(a.ctx, *g, "mailmap"); err != nil {
			return count, err
		}
		count++
	}
	a.invalidateAnalyticsCache()
	return count, nil
}

func (a *App) ListNoiseRules() ([]store.NoiseRule, error) {
	return a.store.ListNoiseRules(a.ctx)
}

func (a *App) SaveNoiseRules(rules []store.NoiseRule) error {
	err := a.store.SaveNoiseRules(a.ctx, rules)
	if err == nil {
		a.invalidateAnalyticsCache()
	}
	return err
}

func (a *App) ResetNoiseRulesToDefault() ([]store.NoiseRule, error) {
	rules, err := a.store.ResetNoiseRulesToDefault(a.ctx)
	if err == nil {
		a.invalidateAnalyticsCache()
	}
	return rules, err
}
