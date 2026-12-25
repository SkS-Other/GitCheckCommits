package gitlab

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/krl76/GitCheckCommits/internal/github"

	"github.com/krl76/GitCheckCommits/internal/retryhttp"
)

const (
	DefaultBaseURL        = "https://gitlab.com"
	defaultTimeout        = 30 * time.Second
	defaultUserAgent      = "GitCheckCommits"
	maxLanguageProjects   = 25
	maxConcurrentRequests = 5
	maxEventPagesPerYear  = 20
	eventsPerPage         = 100
)

// Client fetches profile, project, and event data from the GitLab REST API v4.
type Client struct {
	BaseURL              string
	HTTPClient           *http.Client
	pollIntervalOverride time.Duration
}

// ParseProfileInput extracts a GitLab instance base URL and username from a handle or profile URL.
func ParseProfileInput(input string) (baseURL, username string, err error) {
	s := strings.TrimSpace(input)
	if s == "" {
		return "", "", fmt.Errorf("GitLab username cannot be empty")
	}
	s = strings.TrimPrefix(s, "@")
	if s == "" {
		return "", "", fmt.Errorf("GitLab username cannot be empty")
	}

	lower := strings.ToLower(s)
	switch {
	case strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://"):
		u, parseErr := url.Parse(s)
		if parseErr != nil {
			return "", "", fmt.Errorf("invalid GitLab profile URL %q: %w", input, parseErr)
		}
		if u.Host == "" {
			return "", "", fmt.Errorf("invalid GitLab profile URL %q: missing host", input)
		}
		baseURL = strings.ToLower(u.Scheme) + "://" + u.Host
		path := strings.Trim(u.Path, "/")
		if path == "" {
			return "", "", fmt.Errorf("GitLab profile URL %q is missing a username", input)
		}
		username = strings.SplitN(path, "/", 2)[0]

	case strings.HasPrefix(lower, "gitlab.com/"):
		u, parseErr := url.Parse("https://" + s)
		if parseErr != nil {
			return "", "", fmt.Errorf("invalid GitLab profile URL %q: %w", input, parseErr)
		}
		baseURL = DefaultBaseURL
		path := strings.Trim(u.Path, "/")
		if path == "" {
			return "", "", fmt.Errorf("GitLab profile URL %q is missing a username", input)
		}
		username = strings.SplitN(path, "/", 2)[0]

	default:
		baseURL = DefaultBaseURL
		username = s
	}

	username = strings.TrimSpace(strings.TrimPrefix(username, "@"))
	if username == "" {
		return "", "", fmt.Errorf("GitLab username cannot be empty")
	}
	if strings.ContainsAny(username, "/\\ \t\r\n") {
		return "", "", fmt.Errorf("invalid GitLab username %q", username)
	}
	return baseURL, username, nil
}

// FetchProfile loads a GitLab user's profile, projects, and recent events.
// When token is provided and belongs to username, private projects are included.
func (c *Client) FetchProfile(ctx context.Context, baseURL, username, token string) (github.ProfilePayload, error) {
	var out github.ProfilePayload
	base := c.resolveBaseURL(baseURL)
	tok := strings.TrimSpace(token)

	rawUser, isAuthedSelf, err := c.resolveUser(ctx, base, username, tok)
	if err != nil {
		return out, err
	}

	var projectsPath string
	if isAuthedSelf {
		projectsPath = "/api/v4/projects?membership=true&per_page=100&order_by=last_activity_at"
	} else {
		projectsPath = fmt.Sprintf("/api/v4/users/%d/projects?per_page=100&order_by=last_activity_at", rawUser.ID)
	}

	var rawProjects []glProject
	if _, err := c.getJSON(ctx, base, projectsPath, tok, &rawProjects); err != nil {
		return out, err
	}

	out.Repos = make([]github.RepoData, 0, len(rawProjects))
	for _, p := range rawProjects {
		out.Repos = append(out.Repos, github.RepoData{
			RepoName:    p.Path,
			FullName:    p.PathWithNamespace,
			Description: p.Description,
			Stars:       p.StarCount,
			Forks:       p.ForksCount,
			OpenIssues:  p.OpenIssuesCount,
			IsPrivate:   p.Visibility != "public",
			IsFork:      p.ForkedFromProject != nil,
			CloneURL:    p.HTTPURLToRepo,
			HTMLURL:     p.WebURL,
			PushedAt:    parseTimestamp(p.LastActivityAt),
		})
	}

	c.populatePrimaryLanguages(ctx, base, tok, rawProjects, out.Repos)

	out.Profile = github.ProfileData{
		Login:       rawUser.Username,
		DisplayName: rawUser.Name,
		AvatarURL:   rawUser.AvatarURL,
		Bio:         rawUser.Bio,
		Company:     rawUser.Organization,
		Location:    rawUser.Location,
		Blog:        rawUser.WebsiteURL,
		HTMLURL:     rawUser.WebURL,
		PublicRepos: len(out.Repos),
		Followers:   rawUser.Followers,
		Following:   rawUser.Following,
		CreatedAt:   parseTimestamp(rawUser.CreatedAt),
	}

	var rawEvents []glEvent
	for page := 1; page <= maxEventPagesPerYear; page++ {
		eventsPath := fmt.Sprintf("/api/v4/users/%d/events?per_page=%d&page=%d", rawUser.ID, eventsPerPage, page)
		var pageEvents []glEvent
		status, err := c.getJSON(ctx, base, eventsPath, tok, &pageEvents)
		if err != nil {
			if status == http.StatusForbidden || status == http.StatusNotFound {
				if page == 1 {
					out.Activity = []github.ActivityDay{}
					return out, nil
				}
				break
			}
			return out, err
		}
		rawEvents = append(rawEvents, pageEvents...)
		if len(pageEvents) < eventsPerPage {
			break
		}
	}

	// GitLab's own calendar is authoritative when the instance has it; the
	// event feed is the fallback for older instances and the source of the
	// merge request / issue counters either way.
	if cal, ok := c.fetchContributionCalendar(ctx, base, tok, rawUser.Username); ok {
		out.Activity = mergeCalendarActivity(cal, rawEvents)
		return out, nil
	}
	out.Activity, _, _ = aggregateEventsWithOffset(rawEvents, 0, 0)
	return out, nil
}

// FetchContributionsForYear aggregates a GitLab user's push events for a calendar year.
func (c *Client) FetchContributionsForYear(ctx context.Context, baseURL, username, token string, year int) (github.YearActivityPayload, error) {
	out := github.YearActivityPayload{
		Year:     year,
		Activity: []github.ActivityDay{},
		TopRepos: []github.YearRepoContribution{},
	}
	base := c.resolveBaseURL(baseURL)
	tok := strings.TrimSpace(token)

	rawUser, _, err := c.resolveUser(ctx, base, username, tok)
	if err != nil {
		return out, err
	}

	var allEvents []glEvent
	for page := 1; page <= maxEventPagesPerYear; page++ {
		eventsPath := fmt.Sprintf(
			"/api/v4/users/%d/events?after=%d-12-31&before=%d-01-01&per_page=%d&page=%d",
			rawUser.ID, year-1, year+1, eventsPerPage, page,
		)
		var pageEvents []glEvent
		status, err := c.getJSON(ctx, base, eventsPath, tok, &pageEvents)
		if err != nil {
			if status == http.StatusForbidden || status == http.StatusNotFound {
				if page == 1 {
					return out, nil
				}
				break
			}
			return out, err
		}
		allEvents = append(allEvents, pageEvents...)
		if len(pageEvents) < eventsPerPage {
			break
		}
	}

	// The calendar only covers the last twelve months, so a year view counts
	// the event feed with the same rule the calendar uses, bucketed in the
	// user's timezone (taken from the calendar, 0 when the instance has none).
	offset := 0
	if cal, ok := c.fetchContributionCalendar(ctx, base, tok, rawUser.Username); ok {
		offset = cal.UTCOffset
	}
	var projectCommits map[int64]int
	out.Activity, out.Total, projectCommits = aggregateEventsWithOffset(allEvents, year, offset)
	out.TopRepos = c.resolveTopRepos(ctx, base, tok, projectCommits)
	return out, nil
}

func (c *Client) resolveUser(ctx context.Context, base, username, token string) (glUser, bool, error) {
	if token != "" {
		var me glUser
		status, err := c.getJSON(ctx, base, "/api/v4/user", token, &me)
		if err != nil {
			if status == http.StatusUnauthorized {
				return glUser{}, false, err
			}
		} else if strings.EqualFold(me.Username, username) {
			return me, true, nil
		}
	}

	var users []glUser
	usersPath := "/api/v4/users?username=" + url.QueryEscape(username)
	status, err := c.getJSON(ctx, base, usersPath, token, &users)
	if err != nil {
		if status == http.StatusNotFound {
			return glUser{}, false, fmt.Errorf("GitLab user %q not found", username)
		}
		return glUser{}, false, err
	}
	if len(users) == 0 {
		return glUser{}, false, fmt.Errorf("GitLab user %q not found", username)
	}
	return users[0], false, nil
}

func (c *Client) populatePrimaryLanguages(ctx context.Context, base, token string, projects []glProject, repos []github.RepoData) {
	limit := len(projects)
	if limit > len(repos) {
		limit = len(repos)
	}
	if limit > maxLanguageProjects {
		limit = maxLanguageProjects
	}
	if limit == 0 {
		return
	}

	sem := make(chan struct{}, maxConcurrentRequests)
	var wg sync.WaitGroup
	for i := 0; i < limit; i++ {
		if projects[i].ID <= 0 {
			continue
		}
		wg.Add(1)
		go func(idx int, projectID int64) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			langPath := fmt.Sprintf("/api/v4/projects/%d/languages", projectID)
			var langs map[string]float64
			if _, err := c.getJSON(ctx, base, langPath, token, &langs); err != nil {
				return
			}
			repos[idx].Language = pickPrimaryLanguage(langs)
		}(i, projects[i].ID)
	}
	wg.Wait()
}

func pickPrimaryLanguage(langs map[string]float64) string {
	bestLang := ""
	bestPct := -1.0
	for lang, pct := range langs {
		if pct > bestPct || (pct == bestPct && (bestLang == "" || lang < bestLang)) {
			bestLang = lang
			bestPct = pct
		}
	}
	return bestLang
}

func (c *Client) resolveTopRepos(ctx context.Context, base, token string, projectCommits map[int64]int) []github.YearRepoContribution {
	if len(projectCommits) == 0 {
		return []github.YearRepoContribution{}
	}

	ids := make([]int64, 0, len(projectCommits))
	for id := range projectCommits {
		ids = append(ids, id)
	}

	resolved := make([]github.YearRepoContribution, len(ids))
	sem := make(chan struct{}, maxConcurrentRequests)
	var wg sync.WaitGroup
	for i, id := range ids {
		wg.Add(1)
		go func(idx int, projectID int64) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			entry := github.YearRepoContribution{
				FullName: fmt.Sprintf("project-%d", projectID),
				Commits:  projectCommits[projectID],
			}
			var proj glProject
			if _, err := c.getJSON(ctx, base, fmt.Sprintf("/api/v4/projects/%d", projectID), token, &proj); err == nil {
				if proj.PathWithNamespace != "" {
					entry.FullName = proj.PathWithNamespace
				}
				entry.IsPrivate = proj.Visibility != "public"
			}
			resolved[idx] = entry
		}(i, id)
	}
	wg.Wait()

	sort.Slice(resolved, func(i, j int) bool {
		if resolved[i].Commits != resolved[j].Commits {
			return resolved[i].Commits > resolved[j].Commits
		}
		return resolved[i].FullName < resolved[j].FullName
	})
	return resolved
}

func (c *Client) resolveBaseURL(override string) string {
	if s := strings.TrimSpace(override); s != "" {
		return strings.TrimRight(s, "/")
	}
	if c != nil && strings.TrimSpace(c.BaseURL) != "" {
		return strings.TrimRight(c.BaseURL, "/")
	}
	return DefaultBaseURL
}

func (c *Client) httpClient() *http.Client {
	if c != nil && c.HTTPClient != nil {
		return c.HTTPClient
	}
	return retryhttp.NewClient(defaultTimeout)
}

func (c *Client) getJSON(ctx context.Context, base, pathWithQuery, token string, dst any) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+pathWithQuery, nil)
	if err != nil {
		return 0, fmt.Errorf("build GitLab request for %s: %w", pathWithQuery, err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", defaultUserAgent)
	if tok := strings.TrimSpace(token); tok != "" {
		if strings.HasPrefix(tok, "glpat-") {
			req.Header.Set("PRIVATE-TOKEN", tok)
		} else {
			req.Header.Set("Authorization", "Bearer "+tok)
		}
	}

	resp, err := c.httpClient().Do(req)
	if err != nil {
		return 0, fmt.Errorf("GitLab API request failed for %s: %w", pathWithQuery, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		_, _ = io.Copy(io.Discard, resp.Body)
		switch resp.StatusCode {
		case http.StatusUnauthorized:
			return resp.StatusCode, fmt.Errorf("GitLab authentication failed: invalid or expired token")
		case http.StatusForbidden, http.StatusTooManyRequests:
			return resp.StatusCode, fmt.Errorf("GitLab API rate limit or forbidden error")
		case http.StatusNotFound:
			return resp.StatusCode, fmt.Errorf("GitLab resource not found for %s", pathWithQuery)
		default:
			return resp.StatusCode, fmt.Errorf("GitLab API error %d for %s", resp.StatusCode, pathWithQuery)
		}
	}

	if err := json.NewDecoder(resp.Body).Decode(dst); err != nil {
		return resp.StatusCode, fmt.Errorf("decode GitLab response for %s: %w", pathWithQuery, err)
	}
	return resp.StatusCode, nil
}

/*
 * GitLab's contribution calendar counts events, not commits. Checked against
 * the instance's own GraphQL contributionCalendar for 2026: 152 active days and
 * 602 contributions, which is exactly 508 "pushed to" + 53 "pushed new" +
 * 41 "deleted" events. "joined" and "created" are not contributions, and the
 * 3600-commit branch push is worth 1, not 3600. Days are bucketed in the
 * user's profile timezone (the calendar reports utcOffset 10800 for
 * Europe/Moscow), not in UTC.
 */
const contributionDeletedAction = "deleted"

type glContributionCalendar struct {
	TotalCount int    `json:"totalCount"`
	Timezone   string `json:"timezone"`
	UTCOffset  int    `json:"utcOffset"`
	Days       []struct {
		Date  string `json:"date"`
		Count int    `json:"count"`
	} `json:"days"`
}

// fetchContributionCalendar reads GitLab's own contribution calendar
// (user.contributionCalendar, GitLab 19.5+, marked experiment). It returns the
// numbers the profile heatmap shows, so the profile screen no longer
// approximates them; an instance without the field falls back to the events.
func (c *Client) fetchContributionCalendar(ctx context.Context, base, token, username string) (glContributionCalendar, bool) {
	var cal glContributionCalendar
	if strings.TrimSpace(username) == "" {
		return cal, false
	}
	body, err := json.Marshal(map[string]any{
		"query":     "query($username: String!) { user(username: $username) { contributionCalendar { totalCount timezone utcOffset days { count date } } } }",
		"variables": map[string]string{"username": username},
	})
	if err != nil {
		return cal, false
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/api/graphql", bytes.NewReader(body))
	if err != nil {
		return cal, false
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", defaultUserAgent)
	if tok := strings.TrimSpace(token); tok != "" {
		if strings.HasPrefix(tok, "glpat-") {
			req.Header.Set("PRIVATE-TOKEN", tok)
		} else {
			req.Header.Set("Authorization", "Bearer "+tok)
		}
	}
	resp, err := c.httpClient().Do(req)
	if err != nil {
		return cal, false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, resp.Body)
		return cal, false
	}
	var payload struct {
		Data struct {
			User *struct {
				ContributionCalendar *glContributionCalendar `json:"contributionCalendar"`
			} `json:"user"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return cal, false
	}
	if payload.Data.User == nil || payload.Data.User.ContributionCalendar == nil || len(payload.Data.User.ContributionCalendar.Days) == 0 {
		return cal, false
	}
	return *payload.Data.User.ContributionCalendar, true
}

// mergeCalendarActivity takes the per-day counts from GitLab's calendar and
// keeps the merge request / issue counters from the events feed.
func mergeCalendarActivity(cal glContributionCalendar, events []glEvent) []github.ActivityDay {
	fromEvents, _, _ := aggregateEventsWithOffset(events, 0, cal.UTCOffset)
	buckets := make(map[string]*github.ActivityDay)
	for _, d := range cal.Days {
		if d.Count <= 0 || strings.TrimSpace(d.Date) == "" {
			continue
		}
		ensureBucket(buckets, d.Date).Commits = d.Count
	}
	for _, d := range fromEvents {
		if d.PRs == 0 && d.Issues == 0 {
			continue
		}
		b := ensureBucket(buckets, d.DayBucket)
		b.PRs += d.PRs
		b.Issues += d.Issues
	}
	return sortedActivity(buckets)
}

// aggregateEventsWithOffset counts contributions the way GitLab's calendar
// does: one per push event ("pushed to" / "pushed new", tags included), one per
// branch or tag deletion, plus the merge request / issue counters kept apart.
// A commit is never counted on its own — a 3600-commit branch push is one
// contribution, which is what kills the spikes for good.
func aggregateEventsWithOffset(events []glEvent, filterYear, offsetSec int) ([]github.ActivityDay, int, map[int64]int) {
	buckets := make(map[string]*github.ActivityDay)
	projectCommits := make(map[int64]int)
	seen := make(map[int64]struct{}, len(events))
	total := 0

	for _, ev := range events {
		t, err := time.Parse(time.RFC3339, ev.CreatedAt)
		if err != nil {
			continue
		}
		if ev.ID > 0 {
			if _, dup := seen[ev.ID]; dup {
				continue
			}
			seen[ev.ID] = struct{}{}
		}
		local := t.UTC().Add(time.Duration(offsetSec) * time.Second)
		if filterYear > 0 && local.Year() != filterYear {
			continue
		}
		day := local.Format("2006-01-02")
		action := strings.ToLower(strings.TrimSpace(ev.ActionName))

		switch {
		case strings.HasPrefix(action, "pushed") || action == contributionDeletedAction || (ev.PushData != nil && ev.PushData.CommitCount > 0):
			// Tag pushes count too: GitLab's calendar had 7 of them in 2026
			// (5 "pushed new" + 2 "deleted") and its total is 602, not 595.
			ensureBucket(buckets, day).Commits++
			total++
			if ev.ProjectID > 0 {
				projectCommits[ev.ProjectID]++
			}
		case ev.TargetType == "MergeRequest":
			ensureBucket(buckets, day).PRs++
		case ev.TargetType == "Issue":
			ensureBucket(buckets, day).Issues++
		}
	}

	return sortedActivity(buckets), total, projectCommits
}

func aggregateEvents(events []glEvent) []github.ActivityDay {
	activity, _, _ := aggregateEventsWithOffset(events, 0, 0)
	return activity
}

func sortedActivity(buckets map[string]*github.ActivityDay) []github.ActivityDay {
	keys := make([]string, 0, len(buckets))
	for k := range buckets {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	out := make([]github.ActivityDay, 0, len(keys))
	for _, k := range keys {
		out = append(out, *buckets[k])
	}
	return out
}

func ensureBucket(buckets map[string]*github.ActivityDay, day string) *github.ActivityDay {
	b, ok := buckets[day]
	if !ok {
		b = &github.ActivityDay{DayBucket: day}
		buckets[day] = b
	}
	return b
}

func parseTimestamp(raw string) *int64 {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	t, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return nil
	}
	unix := t.Unix()
	return &unix
}

type glUser struct {
	ID           int64  `json:"id"`
	Username     string `json:"username"`
	Name         string `json:"name"`
	AvatarURL    string `json:"avatar_url"`
	Bio          string `json:"bio"`
	Organization string `json:"organization"`
	Location     string `json:"location"`
	WebsiteURL   string `json:"website_url"`
	WebURL       string `json:"web_url"`
	Followers    int    `json:"followers"`
	Following    int    `json:"following"`
	CreatedAt    string `json:"created_at"`
}

type glProject struct {
	ID                int64            `json:"id"`
	Path              string           `json:"path"`
	PathWithNamespace string           `json:"path_with_namespace"`
	Description       string           `json:"description"`
	StarCount         int              `json:"star_count"`
	ForksCount        int              `json:"forks_count"`
	OpenIssuesCount   int              `json:"open_issues_count"`
	Visibility        string           `json:"visibility"`
	ForkedFromProject *json.RawMessage `json:"forked_from_project"`
	HTTPURLToRepo     string           `json:"http_url_to_repo"`
	WebURL            string           `json:"web_url"`
	LastActivityAt    string           `json:"last_activity_at"`
}

type glEvent struct {
	ID         int64       `json:"id"`
	ActionName string      `json:"action_name"`
	TargetType string      `json:"target_type"`
	CreatedAt  string      `json:"created_at"`
	ProjectID  int64       `json:"project_id"`
	PushData   *glPushData `json:"push_data"`
}

type glPushData struct {
	CommitCount int    `json:"commit_count"`
	Action      string `json:"action"`
	RefType     string `json:"ref_type"`
}
