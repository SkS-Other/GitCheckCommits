package github

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/krl76/GitCheckCommits/internal/retryhttp"
)

const (
	defaultBaseURL   = "https://api.github.com"
	defaultTimeout   = 15 * time.Second
	defaultUserAgent = "GitCheckCommits"
	acceptHeader     = "application/vnd.github+json"
)

var loginRegex = regexp.MustCompile(`^[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,37}[a-zA-Z0-9])?$`)

// Client fetches profile, repository, and public activity data from the GitHub REST API.
type Client struct {
	BaseURL              string
	AuthBaseURL          string
	HTTPClient           *http.Client
	pollIntervalOverride time.Duration
}

// ProfileData holds normalized GitHub user profile metadata.
type ProfileData struct {
	Login       string
	DisplayName string
	AvatarURL   string
	Bio         string
	Company     string
	Location    string
	Blog        string
	HTMLURL     string
	PublicRepos int
	Followers   int
	Following   int
	CreatedAt   *int64
}

// RepoData holds normalized GitHub repository metadata.
type RepoData struct {
	RepoName    string
	FullName    string
	Description string
	Language    string
	Stars       int
	Forks       int
	OpenIssues  int
	IsPrivate   bool
	IsFork      bool
	CloneURL    string
	HTMLURL     string
	PushedAt    *int64
}

// ActivityDay aggregates public GitHub activity counts for a UTC calendar day.
type ActivityDay struct {
	ProfileID int64  `json:"profileId"`
	DayBucket string `json:"dayBucket"`
	Commits   int    `json:"commits"`
	PRs       int    `json:"prs"`
	Issues    int    `json:"issues"`
}

// YearRepoContribution holds per-repository commit totals for a calendar year.
type YearRepoContribution struct {
	FullName  string `json:"fullName"`
	Commits   int    `json:"commits"`
	IsPrivate bool   `json:"isPrivate"`
	Language  string `json:"language"`
}

// YearActivityPayload holds full-year GitHub contribution calendar and top repos.
type YearActivityPayload struct {
	Year     int                    `json:"year"`
	Activity []ActivityDay          `json:"activity"`
	TopRepos []YearRepoContribution `json:"topRepos"`
	Total    int                    `json:"total"`
}

// ProfilePayload bundles a user's profile, repositories, and aggregated activity.
type ProfilePayload struct {
	Profile  ProfileData
	Repos    []RepoData
	Activity []ActivityDay
}

// ParseProfileLogin extracts and validates a GitHub login from a username, @handle, or profile URL.
func ParseProfileLogin(input string) (string, error) {
	s := strings.TrimSpace(input)
	if s == "" {
		return "", fmt.Errorf("GitHub username cannot be empty")
	}
	s = strings.TrimPrefix(s, "@")
	if s == "" {
		return "", fmt.Errorf("GitHub username cannot be empty")
	}

	candidate := s
	lower := strings.ToLower(s)
	if strings.HasPrefix(lower, "http://") ||
		strings.HasPrefix(lower, "https://") ||
		strings.HasPrefix(lower, "github.com/") ||
		strings.HasPrefix(lower, "www.github.com/") {
		rawURL := s
		if !strings.HasPrefix(lower, "http://") && !strings.HasPrefix(lower, "https://") {
			rawURL = "https://" + s
		}
		u, err := url.Parse(rawURL)
		if err != nil {
			return "", fmt.Errorf("invalid GitHub profile URL %q: %w", input, err)
		}
		host := strings.ToLower(strings.TrimPrefix(u.Hostname(), "www."))
		if host != "github.com" {
			return "", fmt.Errorf("URL host %q is not github.com", u.Hostname())
		}
		path := strings.Trim(u.Path, "/")
		if path == "" {
			return "", fmt.Errorf("GitHub profile URL %q is missing a username", input)
		}
		parts := strings.Split(path, "/")
		candidate = parts[0]
	}

	if !loginRegex.MatchString(candidate) {
		return "", fmt.Errorf("invalid GitHub username %q", candidate)
	}
	return candidate, nil
}

// FetchProfile loads a GitHub user's profile, repositories, and activity.
// When token is provided and belongs to login, private repositories and events are included.
func (c *Client) FetchProfile(ctx context.Context, login, token string) (ProfilePayload, error) {
	var out ProfilePayload

	userPath := "/users/" + url.PathEscape(login)
	var rawUser ghUser
	isAuthedSelf := false

	if strings.TrimSpace(token) != "" {
		var authedUser ghUser
		if _, err := c.getJSON(ctx, "/user", token, &authedUser); err == nil && strings.EqualFold(authedUser.Login, login) {
			rawUser = authedUser
			isAuthedSelf = true
		}
	}

	if !isAuthedSelf {
		if status, err := c.getJSON(ctx, userPath, token, &rawUser); err != nil {
			if status == http.StatusNotFound {
				return out, fmt.Errorf("GitHub user %q not found", login)
			}
			return out, err
		}
	}

	out.Profile = ProfileData{
		Login:       rawUser.Login,
		DisplayName: rawUser.Name,
		AvatarURL:   rawUser.AvatarURL,
		Bio:         rawUser.Bio,
		Company:     rawUser.Company,
		Location:    rawUser.Location,
		Blog:        rawUser.Blog,
		HTMLURL:     rawUser.HTMLURL,
		PublicRepos: rawUser.PublicRepos,
		Followers:   rawUser.Followers,
		Following:   rawUser.Following,
		CreatedAt:   parseTimestamp(rawUser.CreatedAt),
	}

	reposPath := userPath + "/repos?per_page=100&sort=updated"
	eventsPath := userPath + "/events/public?per_page=100"
	if isAuthedSelf {
		reposPath = "/user/repos?per_page=100&sort=updated&affiliation=owner,collaborator,organization_member"
		eventsPath = userPath + "/events?per_page=100"
	}

	var rawRepos []ghRepo
	if _, err := c.getJSON(ctx, reposPath, token, &rawRepos); err != nil {
		return out, err
	}

	out.Repos = make([]RepoData, 0, len(rawRepos))
	for _, r := range rawRepos {
		out.Repos = append(out.Repos, RepoData{
			RepoName:    r.Name,
			FullName:    r.FullName,
			Description: r.Description,
			Language:    r.Language,
			Stars:       r.StargazersCount,
			Forks:       r.ForksCount,
			OpenIssues:  r.OpenIssuesCount,
			IsPrivate:   r.Private,
			IsFork:      r.Fork,
			CloneURL:    r.CloneURL,
			HTMLURL:     r.HTMLURL,
			PushedAt:    parseTimestamp(r.PushedAt),
		})
	}

	if strings.TrimSpace(token) != "" {
		if days, err := c.fetchContributionsGraphQL(ctx, out.Profile.Login, token); err == nil && len(days) > 0 {
			out.Activity = days
			return out, nil
		}
	}

	var rawEvents []ghEvent
	status, err := c.getJSON(ctx, eventsPath, token, &rawEvents)
	if err != nil {
		if status == http.StatusNotFound {
			out.Activity = []ActivityDay{}
			return out, nil
		}
		return out, err
	}

	out.Activity = aggregateEvents(rawEvents)
	return out, nil
}

func (c *Client) baseURL() string {
	if c != nil && strings.TrimSpace(c.BaseURL) != "" {
		return strings.TrimRight(c.BaseURL, "/")
	}
	return defaultBaseURL
}

func (c *Client) httpClient() *http.Client {
	if c != nil && c.HTTPClient != nil {
		return c.HTTPClient
	}
	return retryhttp.NewClient(defaultTimeout)
}

func (c *Client) getJSON(ctx context.Context, pathWithQuery, token string, dst any) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL()+pathWithQuery, nil)
	if err != nil {
		return 0, fmt.Errorf("build GitHub request for %s: %w", pathWithQuery, err)
	}
	req.Header.Set("Accept", acceptHeader)
	req.Header.Set("User-Agent", defaultUserAgent)
	if tok := strings.TrimSpace(token); tok != "" {
		req.Header.Set("Authorization", "Bearer "+tok)
	}

	resp, err := c.httpClient().Do(req)
	if err != nil {
		return 0, fmt.Errorf("GitHub API request failed for %s: %w", pathWithQuery, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		_, _ = io.Copy(io.Discard, resp.Body)
		switch resp.StatusCode {
		case http.StatusUnauthorized:
			return resp.StatusCode, fmt.Errorf("GitHub authentication failed: invalid or expired token")
		case http.StatusForbidden, http.StatusTooManyRequests:
			return resp.StatusCode, fmt.Errorf("GitHub API rate limit exceeded (add a Personal Access Token for higher limits)")
		default:
			return resp.StatusCode, fmt.Errorf("GitHub API error %d for %s", resp.StatusCode, pathWithQuery)
		}
	}

	if err := json.NewDecoder(resp.Body).Decode(dst); err != nil {
		return resp.StatusCode, fmt.Errorf("decode GitHub response for %s: %w", pathWithQuery, err)
	}
	return resp.StatusCode, nil
}

const contributionsGraphQLQuery = `query($login: String!) {
  user(login: $login) {
    contributionsCollection {
      contributionCalendar {
        weeks {
          contributionDays {
            date
            contributionCount
          }
        }
      }
    }
  }
}`

func (c *Client) fetchContributionsGraphQL(ctx context.Context, login, token string) ([]ActivityDay, error) {
	payload, err := json.Marshal(struct {
		Query     string            `json:"query"`
		Variables map[string]string `json:"variables"`
	}{
		Query:     contributionsGraphQLQuery,
		Variables: map[string]string{"login": login},
	})
	if err != nil {
		return nil, fmt.Errorf("encode GitHub GraphQL request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL()+"/graphql", bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("build GitHub GraphQL request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", acceptHeader)
	req.Header.Set("User-Agent", defaultUserAgent)
	req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(token))

	resp, err := c.httpClient().Do(req)
	if err != nil {
		return nil, fmt.Errorf("GitHub GraphQL request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		_, _ = io.Copy(io.Discard, resp.Body)
		return nil, fmt.Errorf("GitHub GraphQL error %d", resp.StatusCode)
	}

	var gqlResp struct {
		Data struct {
			User *struct {
				ContributionsCollection struct {
					ContributionCalendar struct {
						Weeks []struct {
							ContributionDays []struct {
								Date              string `json:"date"`
								ContributionCount int    `json:"contributionCount"`
							} `json:"contributionDays"`
						} `json:"weeks"`
					} `json:"contributionCalendar"`
				} `json:"contributionsCollection"`
			} `json:"user"`
		} `json:"data"`
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&gqlResp); err != nil {
		return nil, fmt.Errorf("decode GitHub GraphQL response: %w", err)
	}
	if len(gqlResp.Errors) > 0 {
		return nil, fmt.Errorf("GitHub GraphQL error: %s", gqlResp.Errors[0].Message)
	}
	if gqlResp.Data.User == nil {
		return nil, fmt.Errorf("GitHub GraphQL user %q not found", login)
	}

	var days []ActivityDay
	for _, week := range gqlResp.Data.User.ContributionsCollection.ContributionCalendar.Weeks {
		for _, d := range week.ContributionDays {
			if strings.TrimSpace(d.Date) == "" {
				continue
			}
			days = append(days, ActivityDay{
				DayBucket: d.Date,
				Commits:   d.ContributionCount,
			})
		}
	}

	sort.Slice(days, func(i, j int) bool {
		return days[i].DayBucket < days[j].DayBucket
	})
	return days, nil
}

const yearContributionsGraphQLQuery = `query($login: String!, $from: DateTime!, $to: DateTime!) {
  user(login: $login) {
    contributionsCollection(from: $from, to: $to) {
      contributionCalendar {
        totalContributions
        weeks {
          contributionDays {
            date
            contributionCount
          }
        }
      }
      commitContributionsByRepository(maxRepositories: 100) {
        repository {
          nameWithOwner
          isPrivate
          primaryLanguage {
            name
          }
        }
        contributions {
          totalCount
        }
      }
    }
  }
}`

// FetchContributionsForYear loads a full calendar year of contribution data via GitHub GraphQL.
func (c *Client) FetchContributionsForYear(ctx context.Context, login, token string, year int) (YearActivityPayload, error) {
	from := fmt.Sprintf("%04d-01-01T00:00:00Z", year)
	to := fmt.Sprintf("%04d-12-31T23:59:59Z", year)
	return c.fetchContributionsRangeGraphQL(ctx, login, token, from, to, year)
}

// FetchContributionsForRange loads contribution data for an inclusive YYYY-MM-DD date range via GitHub GraphQL.
func (c *Client) FetchContributionsForRange(ctx context.Context, login, token, fromDate, toDate string) (YearActivityPayload, error) {
	fromClean := strings.TrimSpace(fromDate)
	toClean := strings.TrimSpace(toDate)

	fromTime, err := time.Parse("2006-01-02", fromClean)
	if err != nil {
		return YearActivityPayload{
			Activity: make([]ActivityDay, 0),
			TopRepos: make([]YearRepoContribution, 0),
		}, fmt.Errorf("invalid fromDate %q (expected YYYY-MM-DD): %w", fromDate, err)
	}
	toTime, err := time.Parse("2006-01-02", toClean)
	if err != nil {
		return YearActivityPayload{
			Activity: make([]ActivityDay, 0),
			TopRepos: make([]YearRepoContribution, 0),
		}, fmt.Errorf("invalid toDate %q (expected YYYY-MM-DD): %w", toDate, err)
	}
	if fromTime.After(toTime) {
		return YearActivityPayload{
			Activity: make([]ActivityDay, 0),
			TopRepos: make([]YearRepoContribution, 0),
		}, fmt.Errorf("fromDate %q must not be after toDate %q", fromClean, toClean)
	}

	return c.fetchContributionsRangeGraphQL(ctx, login, token, fromClean+"T00:00:00Z", toClean+"T23:59:59Z", fromTime.Year())
}

func (c *Client) fetchContributionsRangeGraphQL(ctx context.Context, login, token, from, to string, year int) (YearActivityPayload, error) {
	out := YearActivityPayload{
		Year:     year,
		Activity: make([]ActivityDay, 0),
		TopRepos: make([]YearRepoContribution, 0),
	}

	payload, err := json.Marshal(struct {
		Query     string            `json:"query"`
		Variables map[string]string `json:"variables"`
	}{
		Query: yearContributionsGraphQLQuery,
		Variables: map[string]string{
			"login": login,
			"from":  from,
			"to":    to,
		},
	})
	if err != nil {
		return out, fmt.Errorf("encode GitHub GraphQL request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL()+"/graphql", bytes.NewReader(payload))
	if err != nil {
		return out, fmt.Errorf("build GitHub GraphQL request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", acceptHeader)
	req.Header.Set("User-Agent", defaultUserAgent)
	if tok := strings.TrimSpace(token); tok != "" {
		req.Header.Set("Authorization", "Bearer "+tok)
	}

	resp, err := c.httpClient().Do(req)
	if err != nil {
		return out, fmt.Errorf("GitHub GraphQL request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		_, _ = io.Copy(io.Discard, resp.Body)
		return out, fmt.Errorf("GitHub GraphQL error %d", resp.StatusCode)
	}

	var gqlResp struct {
		Data struct {
			User *struct {
				ContributionsCollection struct {
					ContributionCalendar struct {
						TotalContributions int `json:"totalContributions"`
						Weeks              []struct {
							ContributionDays []struct {
								Date              string `json:"date"`
								ContributionCount int    `json:"contributionCount"`
							} `json:"contributionDays"`
						} `json:"weeks"`
					} `json:"contributionCalendar"`
					CommitContributionsByRepository []struct {
						Repository struct {
							NameWithOwner   string `json:"nameWithOwner"`
							IsPrivate       bool   `json:"isPrivate"`
							PrimaryLanguage *struct {
								Name string `json:"name"`
							} `json:"primaryLanguage"`
						} `json:"repository"`
						Contributions struct {
							TotalCount int `json:"totalCount"`
						} `json:"contributions"`
					} `json:"commitContributionsByRepository"`
				} `json:"contributionsCollection"`
			} `json:"user"`
		} `json:"data"`
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&gqlResp); err != nil {
		return out, fmt.Errorf("decode GitHub GraphQL response: %w", err)
	}
	if len(gqlResp.Errors) > 0 {
		return out, fmt.Errorf("GitHub GraphQL error: %s", gqlResp.Errors[0].Message)
	}
	if gqlResp.Data.User == nil {
		return out, fmt.Errorf("GitHub GraphQL user %q not found", login)
	}

	cc := gqlResp.Data.User.ContributionsCollection
	out.Total = cc.ContributionCalendar.TotalContributions

	for _, week := range cc.ContributionCalendar.Weeks {
		for _, d := range week.ContributionDays {
			if strings.TrimSpace(d.Date) == "" {
				continue
			}
			out.Activity = append(out.Activity, ActivityDay{
				DayBucket: d.Date,
				Commits:   d.ContributionCount,
			})
		}
	}
	sort.Slice(out.Activity, func(i, j int) bool {
		return out.Activity[i].DayBucket < out.Activity[j].DayBucket
	})

	for _, r := range cc.CommitContributionsByRepository {
		if strings.TrimSpace(r.Repository.NameWithOwner) == "" {
			continue
		}
		lang := ""
		if r.Repository.PrimaryLanguage != nil {
			lang = r.Repository.PrimaryLanguage.Name
		}
		out.TopRepos = append(out.TopRepos, YearRepoContribution{
			FullName:  r.Repository.NameWithOwner,
			Commits:   r.Contributions.TotalCount,
			IsPrivate: r.Repository.IsPrivate,
			Language:  lang,
		})
	}
	sort.Slice(out.TopRepos, func(i, j int) bool {
		if out.TopRepos[i].Commits != out.TopRepos[j].Commits {
			return out.TopRepos[i].Commits > out.TopRepos[j].Commits
		}
		return out.TopRepos[i].FullName < out.TopRepos[j].FullName
	})

	return out, nil
}

func aggregateEvents(events []ghEvent) []ActivityDay {
	buckets := make(map[string]*ActivityDay)
	for _, ev := range events {
		t, err := time.Parse(time.RFC3339, ev.CreatedAt)
		if err != nil {
			continue
		}
		day := t.UTC().Format("2006-01-02")

		switch ev.Type {
		case "PushEvent":
			commits := len(ev.Payload.Commits)
			if commits == 0 && ev.Payload.Size > 0 {
				commits = ev.Payload.Size
			}
			if commits == 0 && ev.Payload.DistinctSize > 0 {
				commits = ev.Payload.DistinctSize
			}
			b := ensureBucket(buckets, day)
			b.Commits += commits
		case "PullRequestEvent":
			b := ensureBucket(buckets, day)
			b.PRs++
		case "IssuesEvent":
			b := ensureBucket(buckets, day)
			b.Issues++
		}
	}

	keys := make([]string, 0, len(buckets))
	for k := range buckets {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	out := make([]ActivityDay, 0, len(keys))
	for _, k := range keys {
		out = append(out, *buckets[k])
	}
	return out
}

func ensureBucket(buckets map[string]*ActivityDay, day string) *ActivityDay {
	b, ok := buckets[day]
	if !ok {
		b = &ActivityDay{DayBucket: day}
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

type ghUser struct {
	Login       string `json:"login"`
	Name        string `json:"name"`
	AvatarURL   string `json:"avatar_url"`
	Bio         string `json:"bio"`
	Company     string `json:"company"`
	Location    string `json:"location"`
	Blog        string `json:"blog"`
	HTMLURL     string `json:"html_url"`
	PublicRepos int    `json:"public_repos"`
	Followers   int    `json:"followers"`
	Following   int    `json:"following"`
	CreatedAt   string `json:"created_at"`
}

type ghRepo struct {
	Name            string `json:"name"`
	FullName        string `json:"full_name"`
	Description     string `json:"description"`
	Language        string `json:"language"`
	StargazersCount int    `json:"stargazers_count"`
	ForksCount      int    `json:"forks_count"`
	OpenIssuesCount int    `json:"open_issues_count"`
	Private         bool   `json:"private"`
	Fork            bool   `json:"fork"`
	CloneURL        string `json:"clone_url"`
	HTMLURL         string `json:"html_url"`
	PushedAt        string `json:"pushed_at"`
}

type ghEvent struct {
	Type      string         `json:"type"`
	CreatedAt string         `json:"created_at"`
	Payload   ghEventPayload `json:"payload"`
}

type ghEventPayload struct {
	Size         int               `json:"size"`
	DistinctSize int               `json:"distinct_size"`
	Commits      []json.RawMessage `json:"commits"`
}
