package gitlab

import (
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
	defaultTimeout        = 15 * time.Second
	defaultUserAgent      = "GitCheckCommits"
	maxLanguageProjects   = 25
	maxConcurrentRequests = 5
	maxEventPagesPerYear  = 5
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

	out.Activity = aggregateEvents(rawEvents)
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

	var projectCommits map[int64]int
	out.Activity, out.Total, projectCommits = aggregateEventsWithOptions(allEvents, year)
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

const maxCreatedBranchCommits = 50

func aggregateEvents(events []glEvent) []github.ActivityDay {
	activity, _, _ := aggregateEventsWithOptions(events, 0)
	return activity
}

// aggregateEventsWithOptions aggregates GitLab events into daily activity buckets.
// When filterYear > 0, only events whose UTC year matches filterYear are included.
// Push events are filtered to skip tag pushes, branch/tag removals, duplicate commit_to SHAs,
// and newly created branches that report existing repository history (> maxCreatedBranchCommits).
func aggregateEventsWithOptions(events []glEvent, filterYear int) ([]github.ActivityDay, int, map[int64]int) {
	buckets := make(map[string]*github.ActivityDay)
	projectCommits := make(map[int64]int)
	seenCommits := make(map[string]struct{})
	totalCommits := 0

	for _, ev := range events {
		t, err := time.Parse(time.RFC3339, ev.CreatedAt)
		if err != nil {
			continue
		}
		utc := t.UTC()
		if filterYear > 0 && utc.Year() != filterYear {
			continue
		}
		day := utc.Format("2006-01-02")
		action := strings.ToLower(strings.TrimSpace(ev.ActionName))

		switch {
		case strings.HasPrefix(action, "pushed") || (ev.PushData != nil && ev.PushData.CommitCount > 0):
			commits := 0
			if ev.PushData != nil {
				pushAction := strings.ToLower(strings.TrimSpace(ev.PushData.Action))
				refType := strings.ToLower(strings.TrimSpace(ev.PushData.RefType))
				if pushAction == "removed" || refType == "tag" {
					continue
				}
				commitTo := strings.TrimSpace(ev.PushData.CommitTo)
				if commitTo != "" {
					if _, dup := seenCommits[commitTo]; dup {
						continue
					}
					seenCommits[commitTo] = struct{}{}
				}
				if pushAction == "created" && ev.PushData.CommitCount > maxCreatedBranchCommits {
					continue
				}
				commits = ev.PushData.CommitCount
			}
			if commits == 0 {
				commits = 1
			}
			ensureBucket(buckets, day).Commits += commits
			totalCommits += commits
			if ev.ProjectID > 0 {
				projectCommits[ev.ProjectID] += commits
			}
		case ev.TargetType == "MergeRequest":
			ensureBucket(buckets, day).PRs++
		case ev.TargetType == "Issue":
			ensureBucket(buckets, day).Issues++
		}
	}

	keys := make([]string, 0, len(buckets))
	for k := range buckets {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	out := make([]github.ActivityDay, 0, len(keys))
	for _, k := range keys {
		out = append(out, *buckets[k])
	}
	return out, totalCommits, projectCommits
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
	CommitTo    string `json:"commit_to"`
}
