package github

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/shurcooL/githubv4"
)

type graphqlStatusError struct{ Code int }

func (e *graphqlStatusError) Error() string { return fmt.Sprintf("GitHub GraphQL error %d", e.Code) }

type graphqlAPIError struct{ Message string }

func (e *graphqlAPIError) Error() string { return fmt.Sprintf("GitHub GraphQL error: %s", e.Message) }

type githubGraphQLTransport struct {
	base  http.RoundTripper
	token string
}

func (t *githubGraphQLTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	clone := req.Clone(req.Context())
	clone.Header.Set("Content-Type", "application/json")
	clone.Header.Set("Accept", acceptHeader)
	clone.Header.Set("User-Agent", defaultUserAgent)
	if tok := strings.TrimSpace(t.token); tok != "" {
		clone.Header.Set("Authorization", "Bearer "+tok)
	}
	base := t.base
	if base == nil {
		base = http.DefaultTransport
	}
	resp, err := base.RoundTrip(clone)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
		return nil, &graphqlStatusError{Code: resp.StatusCode}
	}
	body, err := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if err != nil {
		return nil, err
	}
	var envelope struct {
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return nil, fmt.Errorf("decode GitHub GraphQL response: %w", err)
	}
	if len(envelope.Errors) > 0 {
		return nil, &graphqlAPIError{Message: envelope.Errors[0].Message}
	}
	resp.Body = io.NopCloser(bytes.NewReader(body))
	resp.ContentLength = int64(len(body))
	return resp, nil
}

func (c *Client) graphqlClient(token string) *githubv4.Client {
	httpClient := c.httpClient()
	transport := &githubGraphQLTransport{token: token}
	if httpClient != nil && httpClient.Transport != nil {
		transport.base = httpClient.Transport
	}
	client := &http.Client{Timeout: defaultTimeout, Transport: transport}
	return githubv4.NewEnterpriseClient(c.baseURL()+"/graphql", client)
}

func mapGraphQLError(err error, login string) error {
	var statusErr *graphqlStatusError
	if errors.As(err, &statusErr) {
		return statusErr
	}
	var apiErr *graphqlAPIError
	if errors.As(err, &apiErr) {
		return apiErr
	}
	return fmt.Errorf("GitHub GraphQL request failed: %w", err)
}

func (c *Client) fetchContributionsGraphQL(ctx context.Context, login, token string) ([]ActivityDay, error) {
	var q struct {
		User *struct {
			ContributionsCollection struct {
				ContributionCalendar struct {
					Weeks []struct {
						ContributionDays []struct {
							Date              string
							ContributionCount int
						}
					}
				}
			}
		} `graphql:"user(login: $login)"`
	}
	vars := map[string]interface{}{"login": githubv4.String(login)}
	if err := c.graphqlClient(token).Query(ctx, &q, vars); err != nil {
		return nil, mapGraphQLError(err, login)
	}
	if q.User == nil {
		return nil, fmt.Errorf("GitHub GraphQL user %q not found", login)
	}
	var days []ActivityDay
	for _, week := range q.User.ContributionsCollection.ContributionCalendar.Weeks {
		for _, d := range week.ContributionDays {
			if strings.TrimSpace(d.Date) == "" {
				continue
			}
			days = append(days, ActivityDay{DayBucket: d.Date, Commits: d.ContributionCount})
		}
	}
	sortActivityDays(days)
	return days, nil
}

func sortActivityDays(days []ActivityDay) {
	for i := 1; i < len(days); i++ {
		for j := i; j > 0 && days[j].DayBucket < days[j-1].DayBucket; j-- {
			days[j], days[j-1] = days[j-1], days[j]
		}
	}
}

func (c *Client) FetchContributionsForYear(ctx context.Context, login, token string, year int) (YearActivityPayload, error) {
	from := fmt.Sprintf("%04d-01-01T00:00:00Z", year)
	to := fmt.Sprintf("%04d-12-31T23:59:59Z", year)
	return c.fetchContributionsRangeGraphQL(ctx, login, token, from, to, year)
}

func (c *Client) FetchContributionsForRange(ctx context.Context, login, token, fromDate, toDate string) (YearActivityPayload, error) {
	fromClean := strings.TrimSpace(fromDate)
	toClean := strings.TrimSpace(toDate)
	fromTime, err := time.Parse("2006-01-02", fromClean)
	if err != nil {
		return YearActivityPayload{Activity: make([]ActivityDay, 0), TopRepos: make([]YearRepoContribution, 0)}, fmt.Errorf("invalid fromDate %q (expected YYYY-MM-DD): %w", fromDate, err)
	}
	toTime, err := time.Parse("2006-01-02", toClean)
	if err != nil {
		return YearActivityPayload{Activity: make([]ActivityDay, 0), TopRepos: make([]YearRepoContribution, 0)}, fmt.Errorf("invalid toDate %q (expected YYYY-MM-DD): %w", toDate, err)
	}
	if fromTime.After(toTime) {
		return YearActivityPayload{Activity: make([]ActivityDay, 0), TopRepos: make([]YearRepoContribution, 0)}, fmt.Errorf("fromDate %q must not be after toDate %q", fromClean, toClean)
	}
	return c.fetchContributionsRangeGraphQL(ctx, login, token, fromClean+"T00:00:00Z", toClean+"T23:59:59Z", fromTime.Year())
}

func (c *Client) fetchContributionsRangeGraphQL(ctx context.Context, login, token, from, to string, year int) (YearActivityPayload, error) {
	out := YearActivityPayload{
		Year:     year,
		Activity: make([]ActivityDay, 0),
		TopRepos: make([]YearRepoContribution, 0),
	}
	fromTime, err := time.Parse(time.RFC3339, from)
	if err != nil {
		return out, fmt.Errorf("parse from time %q: %w", from, err)
	}
	toTime, err := time.Parse(time.RFC3339, to)
	if err != nil {
		return out, fmt.Errorf("parse to time %q: %w", to, err)
	}
	var q struct {
		User *struct {
			ContributionsCollection struct {
				ContributionCalendar struct {
					TotalContributions int
					Weeks              []struct {
						ContributionDays []struct {
							Date              string
							ContributionCount int
						}
					}
				}
				CommitContributionsByRepository []struct {
					Repository struct {
						NameWithOwner   string
						IsPrivate       bool
						PrimaryLanguage *struct {
							Name string
						}
					}
					Contributions struct {
						TotalCount int
					}
				} `graphql:"commitContributionsByRepository(maxRepositories: 100)"`
			} `graphql:"contributionsCollection(from: $from, to: $to)"`
		} `graphql:"user(login: $login)"`
	}
	vars := map[string]interface{}{
		"login": githubv4.String(login),
		"from":  githubv4.DateTime{Time: fromTime},
		"to":    githubv4.DateTime{Time: toTime},
	}
	if err := c.graphqlClient(token).Query(ctx, &q, vars); err != nil {
		return out, mapGraphQLError(err, login)
	}
	if q.User == nil {
		return out, fmt.Errorf("GitHub GraphQL user %q not found", login)
	}
	cc := q.User.ContributionsCollection
	out.Total = cc.ContributionCalendar.TotalContributions
	for _, week := range cc.ContributionCalendar.Weeks {
		for _, d := range week.ContributionDays {
			if strings.TrimSpace(d.Date) == "" {
				continue
			}
			out.Activity = append(out.Activity, ActivityDay{DayBucket: d.Date, Commits: d.ContributionCount})
		}
	}
	sortActivityDays(out.Activity)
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
	for i := 1; i < len(out.TopRepos); i++ {
		for j := i; j > 0; j-- {
			a, b := out.TopRepos[j-1], out.TopRepos[j]
			if a.Commits > b.Commits || (a.Commits == b.Commits && a.FullName <= b.FullName) {
				break
			}
			out.TopRepos[j-1], out.TopRepos[j] = b, a
		}
	}
	return out, nil
}
