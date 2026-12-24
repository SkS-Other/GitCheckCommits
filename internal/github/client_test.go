package github

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestActivityDayJSONTags(t *testing.T) {
	data, err := json.Marshal(ActivityDay{ProfileID: 7, DayBucket: "2026-01-02", Commits: 3, PRs: 1, Issues: 2})
	if err != nil {
		t.Fatal(err)
	}
	want := `{"profileId":7,"dayBucket":"2026-01-02","commits":3,"prs":1,"issues":2}`
	if string(data) != want {
		t.Fatalf("ActivityDay JSON = %s, want %s", data, want)
	}
}

func TestParseProfileLogin(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{name: "raw login", input: "krl76", want: "krl76"},
		{name: "trimmed whitespace", input: "  krl76  ", want: "krl76"},
		{name: "leading at sign", input: "@krl76", want: "krl76"},
		{name: "trimmed with at sign", input: "  @octocat\t", want: "octocat"},
		{name: "single char", input: "a", want: "a"},
		{name: "hyphenated", input: "my-org-123", want: "my-org-123"},
		{name: "max length 39", input: strings.Repeat("a", 39), want: strings.Repeat("a", 39)},
		{name: "https url", input: "https://github.com/krl76", want: "krl76"},
		{name: "https url with trailing slash", input: "https://github.com/krl76/", want: "krl76"},
		{name: "http url with repo", input: "http://github.com/krl76/repo", want: "krl76"},
		{name: "schemeless url", input: "github.com/krl76", want: "krl76"},
		{name: "www schemeless url", input: "www.github.com/krl76/some-repo", want: "krl76"},
		{name: "url with query string", input: "https://github.com/krl76?tab=repositories", want: "krl76"},
		{name: "empty", input: "", wantErr: true},
		{name: "whitespace only", input: "   ", wantErr: true},
		{name: "at only", input: "@", wantErr: true},
		{name: "leading hyphen", input: "-krl76", wantErr: true},
		{name: "trailing hyphen", input: "krl76-", wantErr: true},
		{name: "underscore invalid", input: "krl_76", wantErr: true},
		{name: "too long 40", input: strings.Repeat("a", 40), wantErr: true},
		{name: "non github host", input: "https://gitlab.com/krl76", wantErr: true},
		{name: "github root url", input: "https://github.com/", wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ParseProfileLogin(tc.input)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("ParseProfileLogin(%q) expected error, got %q", tc.input, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseProfileLogin(%q) unexpected error: %v", tc.input, err)
			}
			if got != tc.want {
				t.Fatalf("ParseProfileLogin(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}

func TestFetchProfileSuccess(t *testing.T) {
	createdAt := time.Date(2020, 5, 10, 12, 0, 0, 0, time.UTC)
	pushedAt := time.Date(2026, 12, 20, 8, 30, 0, 0, time.UTC)

	var gotPaths []string
	var gotAuths []string
	var gotAccepts []string
	var gotAgents []string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPaths = append(gotPaths, r.URL.RequestURI())
		gotAuths = append(gotAuths, r.Header.Get("Authorization"))
		gotAccepts = append(gotAccepts, r.Header.Get("Accept"))
		gotAgents = append(gotAgents, r.Header.Get("User-Agent"))

		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/users/krl76":
			_, _ = w.Write([]byte(`{
				"login": "krl76",
				"name": "Kirill",
				"avatar_url": "https://avatars.githubusercontent.com/u/1",
				"bio": "Go developer",
				"company": "Acme",
				"location": "Earth",
				"blog": "https://example.com",
				"html_url": "https://github.com/krl76",
				"public_repos": 42,
				"followers": 10,
				"following": 5,
				"created_at": "2020-05-10T12:00:00Z"
			}`))
		case "/users/krl76/repos":
			if r.URL.Query().Get("per_page") != "100" || r.URL.Query().Get("sort") != "updated" {
				t.Errorf("unexpected repos query: %s", r.URL.RawQuery)
			}
			_, _ = w.Write([]byte(`[
				{
					"name": "GitCheckCommits",
					"full_name": "krl76/GitCheckCommits",
					"description": "Commit analytics",
					"language": "Go",
					"stargazers_count": 7,
					"forks_count": 2,
					"open_issues_count": 1,
					"private": false,
					"fork": true,
					"clone_url": "https://github.com/krl76/GitCheckCommits.git",
					"html_url": "https://github.com/krl76/GitCheckCommits",
					"pushed_at": "2026-12-20T08:30:00Z"
				}
			]`))
		case "/users/krl76/events/public":
			if r.URL.Query().Get("per_page") != "100" {
				t.Errorf("unexpected events query: %s", r.URL.RawQuery)
			}
			_, _ = w.Write([]byte(`[
				{
					"type": "PushEvent",
					"created_at": "2026-12-21T10:00:00Z",
					"payload": {
						"size": 5,
						"commits": [{"sha": "1"}, {"sha": "2"}, {"sha": "3"}]
					}
				},
				{
					"type": "PushEvent",
					"created_at": "2026-12-20T09:00:00Z",
					"payload": {
						"size": 2,
						"commits": []
					}
				},
				{
					"type": "PullRequestEvent",
					"created_at": "2026-12-20T11:00:00Z",
					"payload": {}
				},
				{
					"type": "IssuesEvent",
					"created_at": "2026-12-21T12:00:00Z",
					"payload": {}
				},
				{
					"type": "WatchEvent",
					"created_at": "2026-12-19T12:00:00Z",
					"payload": {}
				}
			]`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	client := &Client{BaseURL: srv.URL}
	payload, err := client.FetchProfile(context.Background(), "krl76", "test-token")
	if err != nil {
		t.Fatalf("FetchProfile returned error: %v", err)
	}

	if len(gotPaths) != 5 {
		t.Fatalf("expected 5 HTTP calls (including /user and /graphql fallback), got %d: %v", len(gotPaths), gotPaths)
	}
	if gotPaths[0] != "/user" {
		t.Errorf("expected first request to /user, got %q", gotPaths[0])
	}
	for i := range gotPaths {
		if gotAccepts[i] != "application/vnd.github+json" {
			t.Errorf("request %d Accept = %q", i, gotAccepts[i])
		}
		if gotAgents[i] != "GitCheckCommits" {
			t.Errorf("request %d User-Agent = %q", i, gotAgents[i])
		}
		if gotAuths[i] != "Bearer test-token" {
			t.Errorf("request %d Authorization = %q", i, gotAuths[i])
		}
	}

	if payload.Profile.Login != "krl76" || payload.Profile.DisplayName != "Kirill" {
		t.Fatalf("unexpected profile: %+v", payload.Profile)
	}
	if payload.Profile.PublicRepos != 42 || payload.Profile.Followers != 10 || payload.Profile.Following != 5 {
		t.Fatalf("unexpected profile counts: %+v", payload.Profile)
	}
	if payload.Profile.CreatedAt == nil || *payload.Profile.CreatedAt != createdAt.Unix() {
		t.Fatalf("unexpected createdAt: %v", payload.Profile.CreatedAt)
	}

	if len(payload.Repos) != 1 {
		t.Fatalf("expected 1 repo, got %d", len(payload.Repos))
	}
	repo := payload.Repos[0]
	if repo.RepoName != "GitCheckCommits" || repo.FullName != "krl76/GitCheckCommits" || repo.Stars != 7 || repo.Forks != 2 || repo.OpenIssues != 1 || !repo.IsFork || repo.IsPrivate {
		t.Fatalf("unexpected repo: %+v", repo)
	}
	if repo.PushedAt == nil || *repo.PushedAt != pushedAt.Unix() {
		t.Fatalf("unexpected repo PushedAt: %v", repo.PushedAt)
	}

	if len(payload.Activity) != 2 {
		t.Fatalf("expected 2 activity days, got %d: %+v", len(payload.Activity), payload.Activity)
	}
	if payload.Activity[0] != (ActivityDay{DayBucket: "2026-12-20", Commits: 2, PRs: 1, Issues: 0}) {
		t.Fatalf("unexpected activity[0]: %+v", payload.Activity[0])
	}
	if payload.Activity[1] != (ActivityDay{DayBucket: "2026-12-21", Commits: 3, PRs: 0, Issues: 1}) {
		t.Fatalf("unexpected activity[1]: %+v", payload.Activity[1])
	}
}

func TestFetchProfileAuthenticatedSelfIncludesPrivateReposAndEvents(t *testing.T) {
	var gotPaths []string
	var gotAuths []string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPaths = append(gotPaths, r.URL.RequestURI())
		gotAuths = append(gotAuths, r.Header.Get("Authorization"))

		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/user":
			_, _ = w.Write([]byte(`{
				"login": "KRL76",
				"name": "Kirill",
				"public_repos": 10,
				"followers": 3,
				"following": 2
			}`))
		case "/user/repos":
			q := r.URL.Query()
			if q.Get("per_page") != "100" || q.Get("sort") != "updated" || q.Get("affiliation") != "owner,collaborator,organization_member" {
				t.Errorf("unexpected /user/repos query: %s", r.URL.RawQuery)
			}
			_, _ = w.Write([]byte(`[
				{
					"name": "private-app",
					"full_name": "KRL76/private-app",
					"description": "Secret project",
					"language": "Go",
					"stargazers_count": 1,
					"private": true,
					"fork": false,
					"clone_url": "https://github.com/KRL76/private-app.git",
					"html_url": "https://github.com/KRL76/private-app"
				}
			]`))
		case "/graphql":
			http.Error(w, "unavailable", http.StatusInternalServerError)
		case "/users/krl76/events":
			if r.URL.Query().Get("per_page") != "100" {
				t.Errorf("unexpected events query: %s", r.URL.RawQuery)
			}
			_, _ = w.Write([]byte(`[
				{
					"type": "PushEvent",
					"created_at": "2026-12-22T12:00:00Z",
					"payload": {
						"size": 0,
						"distinct_size": 4,
						"commits": []
					}
				}
			]`))
		default:
			t.Errorf("unexpected request path: %s", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	client := &Client{BaseURL: srv.URL}
	payload, err := client.FetchProfile(context.Background(), "krl76", "ghp_secret")
	if err != nil {
		t.Fatalf("FetchProfile returned error: %v", err)
	}

	if len(gotPaths) != 4 {
		t.Fatalf("expected 4 HTTP calls (including /graphql fallback), got %d: %v", len(gotPaths), gotPaths)
	}
	if gotPaths[0] != "/user" || gotPaths[2] != "/graphql" {
		t.Fatalf("unexpected request paths: %v", gotPaths)
	}
	reposURL, err := url.Parse(gotPaths[1])
	if err != nil || reposURL.Path != "/user/repos" || reposURL.Query().Get("per_page") != "100" || reposURL.Query().Get("sort") != "updated" || reposURL.Query().Get("affiliation") != "owner,collaborator,organization_member" {
		t.Fatalf("unexpected repos request: %s", gotPaths[1])
	}
	eventsURL, err := url.Parse(gotPaths[3])
	if err != nil || eventsURL.Path != "/users/krl76/events" || eventsURL.Query().Get("per_page") != "100" {
		t.Fatalf("unexpected events request: %s", gotPaths[3])
	}
	for i, auth := range gotAuths {
		if auth != "Bearer ghp_secret" {
			t.Errorf("request %d Authorization = %q, want Bearer ghp_secret", i, auth)
		}
	}

	if payload.Profile.Login != "KRL76" || payload.Profile.DisplayName != "Kirill" {
		t.Fatalf("unexpected profile: %+v", payload.Profile)
	}
	if len(payload.Repos) != 1 || !payload.Repos[0].IsPrivate || payload.Repos[0].RepoName != "private-app" {
		t.Fatalf("expected 1 private repo, got: %+v", payload.Repos)
	}
	if len(payload.Activity) != 1 || payload.Activity[0] != (ActivityDay{DayBucket: "2026-12-22", Commits: 4}) {
		t.Fatalf("expected distinct_size commits=4, got: %+v", payload.Activity)
	}
}

func TestFetchProfileNoTokenOmitsAuthAndHandlesEvents404(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if auth := r.Header.Get("Authorization"); auth != "" {
			t.Errorf("expected empty Authorization header, got %q", auth)
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/users/krl76":
			_, _ = w.Write([]byte(`{"login": "krl76"}`))
		case "/users/krl76/repos":
			_, _ = w.Write([]byte(`[]`))
		case "/users/krl76/events/public":
			w.WriteHeader(http.StatusNotFound)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	client := &Client{BaseURL: srv.URL}
	payload, err := client.FetchProfile(context.Background(), "krl76", "")
	if err != nil {
		t.Fatalf("FetchProfile returned error: %v", err)
	}
	if payload.Profile.Login != "krl76" {
		t.Fatalf("unexpected login: %q", payload.Profile.Login)
	}
	if len(payload.Activity) != 0 {
		t.Fatalf("expected empty activity, got %+v", payload.Activity)
	}
}

func TestFetchProfileUsesGraphQLContributionsWhenTokenPresent(t *testing.T) {
	graphqlCalled := false
	eventsCalled := false

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/user":
			_, _ = w.Write([]byte(`{"login": "krl76", "name": "Kirill"}`))
		case "/user/repos":
			_, _ = w.Write([]byte(`[]`))
		case "/graphql":
			graphqlCalled = true
			if r.Method != http.MethodPost {
				t.Errorf("expected POST /graphql, got %s", r.Method)
			}
			if got := r.Header.Get("Authorization"); got != "Bearer ghp_valid" {
				t.Errorf("Authorization = %q, want Bearer ghp_valid", got)
			}
			if got := r.Header.Get("Accept"); got != "application/vnd.github+json" {
				t.Errorf("Accept = %q, want application/vnd.github+json", got)
			}
			if got := r.Header.Get("User-Agent"); got != "GitCheckCommits" {
				t.Errorf("User-Agent = %q, want GitCheckCommits", got)
			}
			var reqBody struct {
				Query     string            `json:"query"`
				Variables map[string]string `json:"variables"`
			}
			if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
				t.Fatalf("decode GraphQL request body: %v", err)
			}
			if !strings.Contains(reqBody.Query, "contributionsCollection") {
				t.Errorf("expected contributionsCollection query, got %q", reqBody.Query)
			}
			if reqBody.Variables["login"] != "krl76" {
				t.Errorf("variables.login = %q, want krl76", reqBody.Variables["login"])
			}
			_, _ = w.Write([]byte(`{
				"data": {
					"user": {
						"contributionsCollection": {
							"contributionCalendar": {
								"weeks": [
									{
										"contributionDays": [
											{"date": "2026-01-02", "contributionCount": 5},
											{"date": "2025-12-23", "contributionCount": 2}
										]
									},
									{
										"contributionDays": [
											{"date": "2026-12-22", "contributionCount": 9}
										]
									}
								]
							}
						}
					}
				}
			}`))
		case "/users/krl76/events":
			eventsCalled = true
			http.Error(w, "should not be called when GraphQL succeeds", http.StatusInternalServerError)
		default:
			t.Errorf("unexpected request path: %s", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	client := &Client{BaseURL: srv.URL}
	payload, err := client.FetchProfile(context.Background(), "krl76", "ghp_valid")
	if err != nil {
		t.Fatalf("FetchProfile returned error: %v", err)
	}
	if !graphqlCalled {
		t.Fatalf("expected /graphql to be called")
	}
	if eventsCalled {
		t.Fatalf("expected REST events endpoint to be skipped when GraphQL succeeds")
	}
	if len(payload.Activity) != 3 {
		t.Fatalf("expected 3 activity days, got %d: %+v", len(payload.Activity), payload.Activity)
	}
	if payload.Activity[0] != (ActivityDay{DayBucket: "2025-12-23", Commits: 2}) {
		t.Fatalf("unexpected activity[0]: %+v", payload.Activity[0])
	}
	if payload.Activity[1] != (ActivityDay{DayBucket: "2026-01-02", Commits: 5}) {
		t.Fatalf("unexpected activity[1]: %+v", payload.Activity[1])
	}
	if payload.Activity[2] != (ActivityDay{DayBucket: "2026-12-22", Commits: 9}) {
		t.Fatalf("unexpected activity[2]: %+v", payload.Activity[2])
	}
}

func TestFetchProfileFallsBackToRESTWhenGraphQLFails(t *testing.T) {
	tests := []struct {
		name           string
		graphqlHandler func(w http.ResponseWriter)
	}{
		{
			name: "http 500",
			graphqlHandler: func(w http.ResponseWriter) {
				http.Error(w, "internal error", http.StatusInternalServerError)
			},
		},
		{
			name: "graphql errors",
			graphqlHandler: func(w http.ResponseWriter) {
				_, _ = w.Write([]byte(`{"errors": [{"message": "Bad credentials"}]}`))
			},
		},
		{
			name: "null user",
			graphqlHandler: func(w http.ResponseWriter) {
				_, _ = w.Write([]byte(`{"data": {"user": null}}`))
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			eventsCalled := false
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				switch r.URL.Path {
				case "/user":
					_, _ = w.Write([]byte(`{"login": "krl76"}`))
				case "/user/repos":
					_, _ = w.Write([]byte(`[]`))
				case "/graphql":
					tc.graphqlHandler(w)
				case "/users/krl76/events":
					eventsCalled = true
					_, _ = w.Write([]byte(`[
						{
							"type": "PushEvent",
							"created_at": "2026-12-22T12:00:00Z",
							"payload": {"size": 3, "commits": []}
						}
					]`))
				default:
					http.NotFound(w, r)
				}
			}))
			defer srv.Close()

			client := &Client{BaseURL: srv.URL}
			payload, err := client.FetchProfile(context.Background(), "krl76", "ghp_valid")
			if err != nil {
				t.Fatalf("FetchProfile returned error: %v", err)
			}
			if !eventsCalled {
				t.Fatalf("expected fallback to REST events endpoint")
			}
			if len(payload.Activity) != 1 || payload.Activity[0] != (ActivityDay{DayBucket: "2026-12-22", Commits: 3}) {
				t.Fatalf("unexpected fallback activity: %+v", payload.Activity)
			}
		})
	}
}

func TestFetchProfileErrors(t *testing.T) {
	tests := []struct {
		name       string
		status     int
		wantSubstr string
	}{
		{name: "not found", status: http.StatusNotFound, wantSubstr: `GitHub user "missing" not found`},
		{name: "unauthorized", status: http.StatusUnauthorized, wantSubstr: "GitHub authentication failed: invalid or expired token"},
		{name: "forbidden rate limit", status: http.StatusForbidden, wantSubstr: "GitHub API rate limit exceeded (add a Personal Access Token for higher limits)"},
		{name: "too many requests", status: http.StatusTooManyRequests, wantSubstr: "GitHub API rate limit exceeded (add a Personal Access Token for higher limits)"},
		{name: "server error", status: http.StatusInternalServerError, wantSubstr: "GitHub API error 500 for /users/missing"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.status)
			}))
			defer srv.Close()

			client := &Client{BaseURL: srv.URL}
			_, err := client.FetchProfile(context.Background(), "missing", "")
			if err == nil {
				t.Fatalf("expected error containing %q, got nil", tc.wantSubstr)
			}
			if !strings.Contains(err.Error(), tc.wantSubstr) {
				t.Fatalf("error = %q, want substring %q", err.Error(), tc.wantSubstr)
			}
		})
	}
}

func TestFetchContributionsForYear(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/graphql" {
			t.Errorf("unexpected path %q", r.URL.Path)
			http.NotFound(w, r)
			return
		}
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer ghp_year" {
			t.Errorf("Authorization = %q, want Bearer ghp_year", got)
		}
		var reqBody struct {
			Query     string            `json:"query"`
			Variables map[string]string `json:"variables"`
		}
		if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		if reqBody.Variables["login"] != "krl76" {
			t.Errorf("login = %q, want krl76", reqBody.Variables["login"])
		}
		if reqBody.Variables["from"] != "2024-01-01T00:00:00Z" || reqBody.Variables["to"] != "2024-12-31T23:59:59Z" {
			t.Errorf("unexpected date bounds: from=%q to=%q", reqBody.Variables["from"], reqBody.Variables["to"])
		}
		if !strings.Contains(reqBody.Query, "commitContributionsByRepository(maxRepositories: 100)") {
			t.Errorf("query missing commitContributionsByRepository(maxRepositories: 100): %q", reqBody.Query)
		}
		if !strings.Contains(reqBody.Query, "primaryLanguage") {
			t.Errorf("query missing primaryLanguage: %q", reqBody.Query)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"data": {
				"user": {
					"contributionsCollection": {
						"contributionCalendar": {
							"totalContributions": 15,
							"weeks": [
								{
									"contributionDays": [
										{"date": "2024-06-02", "contributionCount": 10},
										{"date": "2024-01-05", "contributionCount": 5}
									]
								}
							]
						},
						"commitContributionsByRepository": [
							{
								"repository": {"nameWithOwner": "krl76/alpha", "isPrivate": false, "primaryLanguage": {"name": "Go"}},
								"contributions": {"totalCount": 3}
							},
							{
								"repository": {"nameWithOwner": "krl76/secret", "isPrivate": true, "primaryLanguage": {"name": "TypeScript"}},
								"contributions": {"totalCount": 12}
							}
						]
					}
				}
			}
		}`))
	}))
	defer srv.Close()

	client := &Client{BaseURL: srv.URL}
	got, err := client.FetchContributionsForYear(context.Background(), "krl76", "ghp_year", 2024)
	if err != nil {
		t.Fatalf("FetchContributionsForYear failed: %v", err)
	}
	if got.Year != 2024 || got.Total != 15 {
		t.Fatalf("unexpected header: year=%d total=%d", got.Year, got.Total)
	}
	if len(got.Activity) != 2 || got.Activity[0].DayBucket != "2024-01-05" || got.Activity[1].DayBucket != "2024-06-02" {
		t.Fatalf("expected ascending activity days, got %+v", got.Activity)
	}
	if len(got.TopRepos) != 2 || got.TopRepos[0].FullName != "krl76/secret" || !got.TopRepos[0].IsPrivate || got.TopRepos[0].Commits != 12 || got.TopRepos[0].Language != "TypeScript" {
		t.Fatalf("expected descending topRepos, got %+v", got.TopRepos)
	}
	if got.TopRepos[1].Language != "Go" {
		t.Fatalf("expected second topRepo language Go, got %q", got.TopRepos[1].Language)
	}

	t.Run("errors", func(t *testing.T) {
		cases := []struct {
			name    string
			handler func(w http.ResponseWriter)
			want    string
		}{
			{
				name:    "http 500",
				handler: func(w http.ResponseWriter) { http.Error(w, "boom", http.StatusInternalServerError) },
				want:    "GitHub GraphQL error 500",
			},
			{
				name:    "graphql error",
				handler: func(w http.ResponseWriter) { _, _ = w.Write([]byte(`{"errors":[{"message":"Forbidden"}]}`)) },
				want:    "Forbidden",
			},
			{
				name:    "nil user",
				handler: func(w http.ResponseWriter) { _, _ = w.Write([]byte(`{"data":{"user":null}}`)) },
				want:    "not found",
			},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				es := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					tc.handler(w)
				}))
				defer es.Close()
				ec := &Client{BaseURL: es.URL}
				_, err := ec.FetchContributionsForYear(context.Background(), "ghost", "tok", 2024)
				if err == nil || !strings.Contains(err.Error(), tc.want) {
					t.Fatalf("got err=%v, want substring %q", err, tc.want)
				}
			})
		}
	})
}

func TestFetchContributionsForRange(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/graphql" {
			t.Errorf("unexpected path %q", r.URL.Path)
			http.NotFound(w, r)
			return
		}
		var reqBody struct {
			Query     string            `json:"query"`
			Variables map[string]string `json:"variables"`
		}
		if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		if reqBody.Variables["login"] != "krl76" {
			t.Errorf("login = %q, want krl76", reqBody.Variables["login"])
		}
		if reqBody.Variables["from"] != "2026-03-01T00:00:00Z" || reqBody.Variables["to"] != "2026-05-31T23:59:59Z" {
			t.Errorf("unexpected date bounds: from=%q to=%q", reqBody.Variables["from"], reqBody.Variables["to"])
		}
		if !strings.Contains(reqBody.Query, "commitContributionsByRepository(maxRepositories: 100)") {
			t.Errorf("query missing commitContributionsByRepository(maxRepositories: 100): %q", reqBody.Query)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"data": {
				"user": {
					"contributionsCollection": {
						"contributionCalendar": {
							"totalContributions": 9,
							"weeks": [
								{
									"contributionDays": [
										{"date": "2026-05-10", "contributionCount": 6},
										{"date": "2026-03-15", "contributionCount": 3}
									]
								}
							]
						},
						"commitContributionsByRepository": [
							{
								"repository": {"nameWithOwner": "krl76/repo-a", "isPrivate": false, "primaryLanguage": {"name": "Go"}},
								"contributions": {"totalCount": 6}
							},
							{
								"repository": {"nameWithOwner": "krl76/repo-b", "isPrivate": true, "primaryLanguage": {"name": "TypeScript"}},
								"contributions": {"totalCount": 3}
							}
						]
					}
				}
			}
		}`))
	}))
	defer srv.Close()

	client := &Client{BaseURL: srv.URL}
	got, err := client.FetchContributionsForRange(context.Background(), "krl76", "ghp_range", "2026-03-01", "2026-05-31")
	if err != nil {
		t.Fatalf("FetchContributionsForRange failed: %v", err)
	}
	if got.Year != 2026 || got.Total != 9 {
		t.Fatalf("unexpected header: year=%d total=%d", got.Year, got.Total)
	}
	if len(got.Activity) != 2 || got.Activity[0].DayBucket != "2026-03-15" || got.Activity[1].DayBucket != "2026-05-10" {
		t.Fatalf("unexpected activity: %+v", got.Activity)
	}
	if len(got.TopRepos) != 2 || got.TopRepos[0].FullName != "krl76/repo-a" || got.TopRepos[0].Commits != 6 {
		t.Fatalf("unexpected topRepos: %+v", got.TopRepos)
	}

	t.Run("validation errors", func(t *testing.T) {
		invalid := []struct {
			name     string
			from, to string
			want     string
		}{
			{name: "bad from", from: "2026/03/01", to: "2026-05-31", want: "invalid fromDate"},
			{name: "bad to", from: "2026-03-01", to: "not-a-date", want: "invalid toDate"},
			{name: "from after to", from: "2026-06-01", to: "2026-05-31", want: "must not be after"},
		}
		for _, tc := range invalid {
			t.Run(tc.name, func(t *testing.T) {
				_, err := client.FetchContributionsForRange(context.Background(), "krl76", "ghp_range", tc.from, tc.to)
				if err == nil || !strings.Contains(err.Error(), tc.want) {
					t.Fatalf("got err=%v, want substring %q", err, tc.want)
				}
			})
		}
	})
}
