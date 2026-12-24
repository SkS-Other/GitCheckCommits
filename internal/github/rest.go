package github

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	gh "github.com/google/go-github/v94/github"
)

func (c *Client) newRESTClient(token string) (*gh.Client, error) {
	base := c.baseURL()
	httpClient := c.httpClient()
	opts := []gh.ClientOptionsFunc{
		gh.WithURLs(&base, nil),
		gh.WithUserAgent(defaultUserAgent),
		gh.WithTimeout(defaultTimeout),
	}
	transport := http.DefaultTransport
	if httpClient != nil && httpClient.Transport != nil {
		transport = httpClient.Transport
	}
	opts = append(opts, gh.WithTransport(&acceptTransport{base: transport}))
	if strings.TrimSpace(token) != "" {
		opts = append(opts, gh.WithAuthToken(strings.TrimSpace(token)))
	}
	return gh.NewClient(opts...)
}

type acceptTransport struct {
	base http.RoundTripper
}

func (t *acceptTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	clone := req.Clone(req.Context())
	clone.Header.Set("Accept", acceptHeader)
	return t.base.RoundTrip(clone)
}

func restError(status int, path string, err error) (int, error) {
	if status == 0 {
		var errResp *gh.ErrorResponse
		var rateErr *gh.RateLimitError
		var abuseErr *gh.AbuseRateLimitError
		switch {
		case errors.As(err, &errResp) && errResp.Response != nil:
			status = errResp.Response.StatusCode
		case errors.As(err, &rateErr) && rateErr.Response != nil:
			status = rateErr.Response.StatusCode
		case errors.As(err, &abuseErr) && abuseErr.Response != nil:
			status = abuseErr.Response.StatusCode
		}
	}
	if status == 0 {
		return 0, fmt.Errorf("GitHub API request failed for %s: %w", path, err)
	}
	switch status {
	case http.StatusUnauthorized:
		return status, fmt.Errorf("GitHub authentication failed: invalid or expired token")
	case http.StatusForbidden, http.StatusTooManyRequests:
		return status, fmt.Errorf("GitHub API rate limit exceeded (add a Personal Access Token for higher limits)")
	default:
		return status, fmt.Errorf("GitHub API error %d for %s", status, path)
	}
}

func (c *Client) restProfile(ctx context.Context, login, token string) (ProfileData, bool, error) {
	client, err := c.newRESTClient(token)
	if err != nil {
		return ProfileData{}, false, err
	}
	isAuthedSelf := false
	var user *gh.User
	if strings.TrimSpace(token) != "" {
		authed, _, err := client.Users.Get(ctx, "")
		if err == nil && authed != nil && strings.EqualFold(authed.GetLogin(), login) {
			user = authed
			isAuthedSelf = true
		}
	}
	if user == nil {
		got, _, err := client.Users.Get(ctx, login)
		if err != nil {
			status, mapped := restError(0, "/users/"+login, err)
			if status == http.StatusNotFound {
				return ProfileData{}, false, fmt.Errorf("GitHub user %q not found", login)
			}
			return ProfileData{}, false, mapped
		}
		user = got
	}
	var createdAt *int64
	if ts := user.GetCreatedAt(); !ts.IsZero() {
		unix := ts.Time.UTC().Unix()
		createdAt = &unix
	}
	return ProfileData{
		Login:       user.GetLogin(),
		DisplayName: user.GetName(),
		AvatarURL:   user.GetAvatarURL(),
		Bio:         user.GetBio(),
		Company:     user.GetCompany(),
		Location:    user.GetLocation(),
		Blog:        user.GetBlog(),
		HTMLURL:     user.GetHTMLURL(),
		PublicRepos: user.GetPublicRepos(),
		Followers:   user.GetFollowers(),
		Following:   user.GetFollowing(),
		CreatedAt:   createdAt,
	}, isAuthedSelf, nil
}

func (c *Client) restRepos(ctx context.Context, login, token string, isAuthedSelf bool) ([]RepoData, error) {
	client, err := c.newRESTClient(token)
	if err != nil {
		return nil, err
	}
	var out []RepoData
	for page := 1; page <= 100; page++ {
		var repos []*gh.Repository
		var resp *gh.Response
		path := "/users/" + login + "/repos"
		if isAuthedSelf {
			path = "/user/repos"
			repos, resp, err = client.Repositories.ListByAuthenticatedUser(ctx, &gh.RepositoryListByAuthenticatedUserOptions{
				Affiliation: "owner,collaborator,organization_member",
				Sort:        "updated",
				ListOptions: gh.ListOptions{PerPage: 100, Page: page},
			})
		} else {
			repos, resp, err = client.Repositories.ListByUser(ctx, login, &gh.RepositoryListByUserOptions{
				Sort:        "updated",
				ListOptions: gh.ListOptions{PerPage: 100, Page: page},
			})
		}
		if err != nil {
			return nil, restErrorErr(err, path)
		}
		for _, r := range repos {
			var pushedAt *int64
			if ts := r.GetPushedAt(); !ts.IsZero() {
				unix := ts.Time.UTC().Unix()
				pushedAt = &unix
			}
			out = append(out, RepoData{
				RepoName:    r.GetName(),
				FullName:    r.GetFullName(),
				Description: r.GetDescription(),
				Language:    r.GetLanguage(),
				Stars:       r.GetStargazersCount(),
				Forks:       r.GetForksCount(),
				OpenIssues:  r.GetOpenIssuesCount(),
				IsPrivate:   r.GetPrivate(),
				IsFork:      r.GetFork(),
				CloneURL:    r.GetCloneURL(),
				HTMLURL:     r.GetHTMLURL(),
				PushedAt:    pushedAt,
			})
		}
		if resp == nil || resp.NextPage == 0 {
			break
		}
	}
	return out, nil
}

func restErrorErr(err error, path string) error {
	_, mapped := restError(0, path, err)
	return mapped
}

func (c *Client) restEvents(ctx context.Context, login, token string, isAuthedSelf bool) ([]ActivityDay, int, error) {
	client, err := c.newRESTClient(token)
	if err != nil {
		return nil, 0, err
	}
	var all []ghEvent
	for page := 1; page <= 100; page++ {
		events, resp, err := client.Activity.ListEventsPerformedByUser(ctx, login, !isAuthedSelf, &gh.ListOptions{PerPage: 100, Page: page})
		if err != nil {
			path := "/users/" + login + "/events/public"
			if isAuthedSelf {
				path = "/users/" + login + "/events"
			}
			status, mapped := restError(0, path, err)
			return nil, status, mapped
		}
		for _, ev := range events {
			var payload ghEventPayload
			if raw := ev.GetRawPayload(); len(raw) > 0 {
				_ = json.Unmarshal(raw, &payload)
			}
			created := ""
			if ts := ev.GetCreatedAt(); !ts.IsZero() {
				created = ts.Time.UTC().Format(time.RFC3339)
			}
			all = append(all, ghEvent{
				Type:      ev.GetType(),
				CreatedAt: created,
				Payload:   payload,
			})
		}
		if resp == nil || resp.NextPage == 0 {
			break
		}
	}
	return aggregateEvents(all), http.StatusOK, nil
}
