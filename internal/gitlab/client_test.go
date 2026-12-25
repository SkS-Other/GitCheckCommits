package gitlab

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestParseProfileInput(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		wantBase string
		wantUser string
		wantErr  bool
	}{
		{name: "plain username", input: "alice", wantBase: DefaultBaseURL, wantUser: "alice"},
		{name: "at handle", input: "@bob", wantBase: DefaultBaseURL, wantUser: "bob"},
		{name: "gitlab.com shorthand", input: "gitlab.com/carol", wantBase: DefaultBaseURL, wantUser: "carol"},
		{name: "gitlab.com full url", input: "https://gitlab.com/dave/extra", wantBase: "https://gitlab.com", wantUser: "dave"},
		{name: "self-hosted https", input: "https://git.corp.example/eve", wantBase: "https://git.corp.example", wantUser: "eve"},
		{name: "self-hosted http with port", input: "http://localhost:8080/frank/project", wantBase: "http://localhost:8080", wantUser: "frank"},
		{name: "whitespace trimmed", input: "  @grace  ", wantBase: DefaultBaseURL, wantUser: "grace"},
		{name: "empty", input: "   ", wantErr: true},
		{name: "only at", input: "@", wantErr: true},
		{name: "missing username in url", input: "https://git.corp.example/", wantErr: true},
		{name: "slash in bare username", input: "foo/bar", wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			base, user, err := ParseProfileInput(tc.input)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("ParseProfileInput(%q) expected error, got (%q, %q)", tc.input, base, user)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseProfileInput(%q) unexpected error: %v", tc.input, err)
			}
			if base != tc.wantBase || user != tc.wantUser {
				t.Fatalf("ParseProfileInput(%q) = (%q, %q), want (%q, %q)", tc.input, base, user, tc.wantBase, tc.wantUser)
			}
		})
	}
}

func TestFetchProfilePublic(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("User-Agent"); got != "GitCheckCommits" {
			t.Errorf("User-Agent = %q, want GitCheckCommits", got)
		}
		if got := r.Header.Get("Accept"); got != "application/json" {
			t.Errorf("Accept = %q, want application/json", got)
		}
		if got := r.Header.Get("PRIVATE-TOKEN"); got != "" {
			t.Errorf("expected empty PRIVATE-TOKEN, got %q", got)
		}

		switch r.URL.Path {
		case "/api/v4/users":
			if r.URL.Query().Get("username") != "alice" {
				t.Errorf("unexpected username query: %q", r.URL.Query().Get("username"))
			}
			_ = json.NewEncoder(w).Encode([]map[string]any{
				{
					"id":           42,
					"username":     "alice",
					"name":         "Alice Dev",
					"avatar_url":   "https://example.com/alice.png",
					"bio":          "Go engineer",
					"organization": "Acme",
					"location":     "Berlin",
					"website_url":  "https://alice.dev",
					"web_url":      "https://gitlab.example/alice",
					"followers":    12,
					"following":    4,
					"created_at":   "2020-01-15T10:00:00Z",
				},
			})
		case "/api/v4/users/42/projects":
			_ = json.NewEncoder(w).Encode([]map[string]any{
				{
					"path":                "widget",
					"path_with_namespace": "alice/widget",
					"description":         "A widget",
					"star_count":          15,
					"forks_count":         3,
					"open_issues_count":   2,
					"visibility":          "public",
					"forked_from_project": nil,
					"http_url_to_repo":    "https://gitlab.example/alice/widget.git",
					"web_url":             "https://gitlab.example/alice/widget",
					"last_activity_at":    "2026-12-20T12:00:00Z",
				},
				{
					"path":                "forked-lib",
					"path_with_namespace": "alice/forked-lib",
					"visibility":          "public",
					"forked_from_project": map[string]any{"id": 99},
					"http_url_to_repo":    "https://gitlab.example/alice/forked-lib.git",
					"web_url":             "https://gitlab.example/alice/forked-lib",
				},
			})
		case "/api/v4/users/42/events":
			_ = json.NewEncoder(w).Encode([]map[string]any{
				{
					"action_name": "pushed to",
					"created_at":  "2026-12-20T09:00:00Z",
					"push_data":   map[string]any{"commit_count": 3},
				},
				{
					"action_name": "pushed",
					"created_at":  "2026-12-20T14:00:00Z",
					"push_data":   map[string]any{"commit_count": 0},
				},
				{
					"action_name": "opened",
					"target_type": "MergeRequest",
					"created_at":  "2026-12-20T15:00:00Z",
				},
				{
					"action_name": "opened",
					"target_type": "Issue",
					"created_at":  "2026-12-19T11:00:00Z",
				},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	client := &Client{HTTPClient: srv.Client()}
	payload, err := client.FetchProfile(context.Background(), srv.URL, "alice", "")
	if err != nil {
		t.Fatalf("FetchProfile public failed: %v", err)
	}

	if payload.Profile.Login != "alice" || payload.Profile.DisplayName != "Alice Dev" || payload.Profile.Company != "Acme" {
		t.Fatalf("unexpected profile: %+v", payload.Profile)
	}
	if payload.Profile.PublicRepos != 2 || payload.Profile.Followers != 12 || payload.Profile.Following != 4 {
		t.Fatalf("unexpected counts: %+v", payload.Profile)
	}
	if payload.Profile.CreatedAt == nil {
		t.Fatalf("expected CreatedAt to be parsed")
	}

	if len(payload.Repos) != 2 {
		t.Fatalf("expected 2 repos, got %d", len(payload.Repos))
	}
	if payload.Repos[0].RepoName != "widget" || payload.Repos[0].FullName != "alice/widget" ||
		payload.Repos[0].Stars != 15 || payload.Repos[0].Forks != 3 || payload.Repos[0].OpenIssues != 2 ||
		payload.Repos[0].IsPrivate || payload.Repos[0].IsFork {
		t.Fatalf("unexpected first repo: %+v", payload.Repos[0])
	}
	if !payload.Repos[1].IsFork {
		t.Fatalf("expected second repo to be marked as fork: %+v", payload.Repos[1])
	}

	if len(payload.Activity) != 2 {
		t.Fatalf("expected 2 activity days, got %+v", payload.Activity)
	}
	if payload.Activity[0].DayBucket != "2026-12-19" || payload.Activity[0].Issues != 1 {
		t.Fatalf("unexpected day 0 activity: %+v", payload.Activity[0])
	}
	if payload.Activity[1].DayBucket != "2026-12-20" || payload.Activity[1].Commits != 2 || payload.Activity[1].PRs != 1 {
		t.Fatalf("unexpected day 1 activity: %+v", payload.Activity[1])
	}
}

func TestFetchProfileAuthenticatedSelfIncludesPrivate(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("PRIVATE-TOKEN"); got != "glpat-secret" {
			t.Errorf("PRIVATE-TOKEN = %q, want glpat-secret", got)
		}

		switch r.URL.Path {
		case "/api/v4/user":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id":       7,
				"username": "Alice",
				"name":     "Alice Self",
				"web_url":  "https://gitlab.example/Alice",
			})
		case "/api/v4/projects":
			if r.URL.Query().Get("membership") != "true" {
				t.Errorf("expected membership=true, got %q", r.URL.RawQuery)
			}
			_ = json.NewEncoder(w).Encode([]map[string]any{
				{
					"path":                "secret-app",
					"path_with_namespace": "Alice/secret-app",
					"visibility":          "private",
					"http_url_to_repo":    "https://gitlab.example/Alice/secret-app.git",
					"web_url":             "https://gitlab.example/Alice/secret-app",
				},
			})
		case "/api/v4/users/7/events":
			// Non-fatal 403
			w.WriteHeader(http.StatusForbidden)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	client := &Client{HTTPClient: srv.Client()}
	payload, err := client.FetchProfile(context.Background(), srv.URL, "alice", "glpat-secret")
	if err != nil {
		t.Fatalf("FetchProfile authed self failed: %v", err)
	}
	if len(payload.Repos) != 1 || !payload.Repos[0].IsPrivate || payload.Repos[0].RepoName != "secret-app" {
		t.Fatalf("expected 1 private repo, got %+v", payload.Repos)
	}
	if len(payload.Activity) != 0 {
		t.Fatalf("expected empty activity on 403, got %+v", payload.Activity)
	}
}

func TestFetchProfileErrors(t *testing.T) {
	t.Run("401 unauthorized", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusUnauthorized)
		}))
		defer srv.Close()

		client := &Client{HTTPClient: srv.Client()}
		_, err := client.FetchProfile(context.Background(), srv.URL, "alice", "bad-token")
		if err == nil || !strings.Contains(err.Error(), "GitLab authentication failed: invalid or expired token") {
			t.Fatalf("expected auth error, got %v", err)
		}
	})

	t.Run("404 user not found via empty list", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_ = json.NewEncoder(w).Encode([]any{})
		}))
		defer srv.Close()

		client := &Client{HTTPClient: srv.Client()}
		_, err := client.FetchProfile(context.Background(), srv.URL, "ghost", "")
		if err == nil || !strings.Contains(err.Error(), `GitLab user "ghost" not found`) {
			t.Fatalf("expected not found error, got %v", err)
		}
	})

	t.Run("404 user not found via status", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNotFound)
		}))
		defer srv.Close()

		client := &Client{HTTPClient: srv.Client()}
		_, err := client.FetchProfile(context.Background(), srv.URL, "ghost", "")
		if err == nil || !strings.Contains(err.Error(), `GitLab user "ghost" not found`) {
			t.Fatalf("expected not found error, got %v", err)
		}
	})
}

func TestFetchProfilePrimaryLanguages(t *testing.T) {
	var langCalls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/api/v4/users":
			_ = json.NewEncoder(w).Encode([]map[string]any{
				{"id": 10, "username": "alice", "name": "Alice"},
			})
		case r.URL.Path == "/api/v4/users/10/projects":
			projects := make([]map[string]any, 0, 30)
			for i := 1; i <= 30; i++ {
				projects = append(projects, map[string]any{
					"id":                  i,
					"path":                fmt.Sprintf("repo-%d", i),
					"path_with_namespace": fmt.Sprintf("alice/repo-%d", i),
					"visibility":          "public",
				})
			}
			_ = json.NewEncoder(w).Encode(projects)
		case r.URL.Path == "/api/v4/users/10/events":
			_ = json.NewEncoder(w).Encode([]any{})
		case r.URL.Path == "/api/v4/projects/1/languages":
			langCalls.Add(1)
			_ = json.NewEncoder(w).Encode(map[string]float64{
				"TypeScript": 32.5,
				"Go":         67.5,
			})
		case r.URL.Path == "/api/v4/projects/2/languages":
			langCalls.Add(1)
			// Non-fatal error should leave Language empty.
			w.WriteHeader(http.StatusInternalServerError)
		case strings.HasPrefix(r.URL.Path, "/api/v4/projects/") && strings.HasSuffix(r.URL.Path, "/languages"):
			langCalls.Add(1)
			_ = json.NewEncoder(w).Encode(map[string]float64{"Rust": 100.0})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	client := &Client{HTTPClient: srv.Client()}
	payload, err := client.FetchProfile(context.Background(), srv.URL, "alice", "")
	if err != nil {
		t.Fatalf("FetchProfile failed: %v", err)
	}
	if len(payload.Repos) != 30 {
		t.Fatalf("expected 30 repos, got %d", len(payload.Repos))
	}
	if payload.Repos[0].Language != "Go" {
		t.Fatalf("repo 1 Language = %q, want Go", payload.Repos[0].Language)
	}
	if payload.Repos[1].Language != "" {
		t.Fatalf("repo 2 Language = %q, want empty on 500 error", payload.Repos[1].Language)
	}
	if payload.Repos[2].Language != "Rust" {
		t.Fatalf("repo 3 Language = %q, want Rust", payload.Repos[2].Language)
	}
	if payload.Repos[24].Language != "Rust" {
		t.Fatalf("repo 25 Language = %q, want Rust", payload.Repos[24].Language)
	}
	if payload.Repos[25].Language != "" {
		t.Fatalf("repo 26 Language = %q, want empty (capped at 25)", payload.Repos[25].Language)
	}
	if got := langCalls.Load(); got != 25 {
		t.Fatalf("expected 25 language API calls, got %d", got)
	}
}

func TestFetchContributionsForYear(t *testing.T) {
	var eventPages []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v4/user":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id":       42,
				"username": "alice",
			})
		case "/api/v4/users/42/events":
			q := r.URL.Query()
			if q.Get("after") != "2025-12-31" || q.Get("before") != "2027-01-01" || q.Get("per_page") != "100" {
				t.Errorf("unexpected events query: %s", r.URL.RawQuery)
			}
			page := q.Get("page")
			eventPages = append(eventPages, page)
			if page == "1" {
				events := make([]map[string]any, 0, 100)
				for i := 0; i < 100; i++ {
					events = append(events, map[string]any{
						"action_name": "pushed to",
						"project_id":  101,
						"created_at":  "2026-06-15T10:00:00Z",
						"push_data":   map[string]any{"commit_count": 1},
					})
				}
				_ = json.NewEncoder(w).Encode(events)
				return
			}
			if page == "2" {
				_ = json.NewEncoder(w).Encode([]map[string]any{
					{
						"action_name": "pushed",
						"project_id":  202,
						"created_at":  "2026-03-01T08:00:00Z",
						"push_data":   map[string]any{"commit_count": 0},
					},
					{
						"action_name": "pushed to",
						"project_id":  202,
						"created_at":  "2026-03-01T09:00:00Z",
						"push_data":   map[string]any{"commit_count": 4},
					},
					{
						"action_name": "opened",
						"target_type": "MergeRequest",
						"project_id":  202,
						"created_at":  "2026-03-01T12:00:00Z",
					},
					{
						// Outside target year should be ignored.
						"action_name": "pushed to",
						"project_id":  101,
						"created_at":  "2025-12-31T23:59:59Z",
						"push_data":   map[string]any{"commit_count": 9},
					},
				})
				return
			}
			t.Errorf("unexpected extra page request: %s", page)
			_ = json.NewEncoder(w).Encode([]any{})
		case "/api/v4/projects/101":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id":                  101,
				"path_with_namespace": "alice/core",
				"visibility":          "public",
			})
		case "/api/v4/projects/202":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id":                  202,
				"path_with_namespace": "corp/secret",
				"visibility":          "private",
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	client := &Client{HTTPClient: srv.Client()}
	res, err := client.FetchContributionsForYear(context.Background(), srv.URL, "alice", "glpat-tok", 2026)
	if err != nil {
		t.Fatalf("FetchContributionsForYear failed: %v", err)
	}

	if len(eventPages) != 2 || eventPages[0] != "1" || eventPages[1] != "2" {
		t.Fatalf("expected pages [1 2], got %v", eventPages)
	}
	if res.Year != 2026 {
		t.Fatalf("Year = %d, want 2026", res.Year)
	}
	if res.Total != 102 {
		t.Fatalf("Total = %d, want 102", res.Total)
	}
	if len(res.Activity) != 2 {
		t.Fatalf("expected 2 activity days, got %+v", res.Activity)
	}
	if res.Activity[0].DayBucket != "2026-03-01" || res.Activity[0].Commits != 2 || res.Activity[0].PRs != 1 {
		t.Fatalf("unexpected activity[0]: %+v", res.Activity[0])
	}
	if res.Activity[1].DayBucket != "2026-06-15" || res.Activity[1].Commits != 100 {
		t.Fatalf("unexpected activity[1]: %+v", res.Activity[1])
	}
	if len(res.TopRepos) != 2 {
		t.Fatalf("expected 2 top repos, got %+v", res.TopRepos)
	}
	if res.TopRepos[0].FullName != "alice/core" || res.TopRepos[0].Commits != 100 || res.TopRepos[0].IsPrivate {
		t.Fatalf("unexpected topRepos[0]: %+v", res.TopRepos[0])
	}
	if res.TopRepos[1].FullName != "corp/secret" || res.TopRepos[1].Commits != 2 || !res.TopRepos[1].IsPrivate {
		t.Fatalf("unexpected topRepos[1]: %+v", res.TopRepos[1])
	}
}

func TestAggregateEventsCountsEventsLikeGitLab(t *testing.T) {
	events := []glEvent{
		{ID: 1, ActionName: "pushed to", CreatedAt: "2026-05-10T10:00:00Z", ProjectID: 1, PushData: &glPushData{Action: "pushed", RefType: "branch", CommitCount: 3}},
		{ID: 2, ActionName: "pushed new", CreatedAt: "2026-05-10T11:00:00Z", ProjectID: 1, PushData: &glPushData{Action: "created", RefType: "tag", CommitCount: 10}}, // tags count in GitLab's calendar
		{ID: 3, ActionName: "deleted", CreatedAt: "2026-05-10T12:00:00Z", ProjectID: 1, PushData: &glPushData{Action: "removed", RefType: "branch", CommitCount: 5}},
		{ID: 4, ActionName: "pushed new", CreatedAt: "2026-05-10T13:00:00Z", ProjectID: 1, PushData: &glPushData{Action: "created", RefType: "branch", CommitCount: 36157}},
		{ID: 5, ActionName: "joined", CreatedAt: "2026-05-10T14:00:00Z", ProjectID: 1},
		{ID: 6, ActionName: "opened", TargetType: "MergeRequest", CreatedAt: "2026-05-10T15:00:00Z", ProjectID: 1},
		{ID: 7, ActionName: "opened", TargetType: "Issue", CreatedAt: "2026-05-11T09:00:00Z", ProjectID: 1},
	}

	activity, total, projCommits := aggregateEventsWithOffset(events, 2026, 0)
	if total != 4 {
		t.Fatalf("total = %d, want 4: pushed to + tag push + deleted + pushed new, and a 36157-commit branch still counts once", total)
	}
	if projCommits[1] != 4 {
		t.Fatalf("projCommits[1] = %d, want 4", projCommits[1])
	}
	if len(activity) != 2 {
		t.Fatalf("activity = %+v, want two days", activity)
	}
	if activity[0].DayBucket != "2026-05-10" || activity[0].Commits != 4 || activity[0].PRs != 1 {
		t.Fatalf("unexpected activity[0]: %+v", activity[0])
	}
	if activity[1].DayBucket != "2026-05-11" || activity[1].Issues != 1 {
		t.Fatalf("unexpected activity[1]: %+v", activity[1])
	}
}

func TestFetchProfilePaginatesEvents(t *testing.T) {
	var pages []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v4/users":
			_ = json.NewEncoder(w).Encode([]map[string]any{
				{"id": 55, "username": "alice", "name": "Alice"},
			})
		case "/api/v4/users/55/projects":
			_ = json.NewEncoder(w).Encode([]any{})
		case "/api/v4/users/55/events":
			page := r.URL.Query().Get("page")
			pages = append(pages, page)
			if page == "1" {
				events := make([]map[string]any, 0, 100)
				for i := 0; i < 100; i++ {
					events = append(events, map[string]any{
						"action_name": "pushed to",
						"created_at":  "2026-06-01T10:00:00Z",
						"push_data": map[string]any{
							"commit_count": 1,
							"commit_to":    fmt.Sprintf("sha-p1-%d", i),
						},
					})
				}
				_ = json.NewEncoder(w).Encode(events)
				return
			}
			if page == "2" {
				_ = json.NewEncoder(w).Encode([]map[string]any{
					{
						"action_name": "pushed to",
						"created_at":  "2026-05-01T10:00:00Z",
						"push_data": map[string]any{
							"commit_count": 2,
							"commit_to":    "sha-p2-0",
						},
					},
				})
				return
			}
			t.Errorf("unexpected extra page request: %s", page)
			_ = json.NewEncoder(w).Encode([]any{})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	client := &Client{HTTPClient: srv.Client()}
	payload, err := client.FetchProfile(context.Background(), srv.URL, "alice", "")
	if err != nil {
		t.Fatalf("FetchProfile failed: %v", err)
	}
	if len(pages) != 2 || pages[0] != "1" || pages[1] != "2" {
		t.Fatalf("expected event pages [1 2], got %v", pages)
	}
	if len(payload.Activity) != 2 {
		t.Fatalf("expected 2 activity days, got %+v", payload.Activity)
	}
	if payload.Activity[0].DayBucket != "2026-05-01" || payload.Activity[0].Commits != 1 {
		t.Fatalf("unexpected activity[0]: %+v", payload.Activity[0])
	}
	if payload.Activity[1].DayBucket != "2026-06-01" || payload.Activity[1].Commits != 100 {
		t.Fatalf("unexpected activity[1]: %+v", payload.Activity[1])
	}
}

func TestAggregateEventsBucketsInUserTimezone(t *testing.T) {
	events := []glEvent{
		{ID: 1, ActionName: "pushed to", CreatedAt: "2025-12-31T22:30:00Z", ProjectID: 7},
		{ID: 2, ActionName: "pushed to", CreatedAt: "2026-01-01T00:30:00Z", ProjectID: 7},
	}
	// Europe/Moscow is UTC+3: both pushes fall on 2026-01-01 locally.
	activity, total, projCommits := aggregateEventsWithOffset(events, 2026, 10800)
	if total != 2 || projCommits[7] != 2 {
		t.Fatalf("total = %d, projCommits[7] = %d, want 2 and 2", total, projCommits[7])
	}
	if len(activity) != 1 || activity[0].DayBucket != "2026-01-01" || activity[0].Commits != 2 {
		t.Fatalf("activity = %+v, want two contributions on 2026-01-01", activity)
	}
}

func TestAggregateEventsDedupesByEventID(t *testing.T) {
	events := []glEvent{
		{ID: 11, ActionName: "pushed to", CreatedAt: "2026-04-02T10:00:00Z", ProjectID: 3},
		{ID: 11, ActionName: "pushed to", CreatedAt: "2026-04-02T10:00:00Z", ProjectID: 3},
		{ID: 12, ActionName: "deleted", CreatedAt: "2026-04-02T11:00:00Z", ProjectID: 3},
	}
	activity, total, _ := aggregateEventsWithOffset(events, 2026, 0)
	if total != 2 || len(activity) != 1 || activity[0].Commits != 2 {
		t.Fatalf("activity = %+v total = %d, want 2 contributions (a push and a branch deletion)", activity, total)
	}
}

func TestFetchProfileUsesContributionCalendar(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v4/users":
			_ = json.NewEncoder(w).Encode([]map[string]any{{"id": 42, "username": "alice", "name": "Alice"}})
		case "/api/v4/users/42/projects":
			_ = json.NewEncoder(w).Encode([]any{})
		case "/api/v4/users/42/events":
			_ = json.NewEncoder(w).Encode([]map[string]any{
				{"id": 1, "action_name": "pushed to", "created_at": "2026-12-20T09:00:00Z", "push_data": map[string]any{"commit_count": 3}},
				{"id": 2, "action_name": "opened", "target_type": "MergeRequest", "created_at": "2026-12-20T15:00:00Z"},
			})
		case "/api/graphql":
			if r.Method != http.MethodPost {
				t.Errorf("graphql method = %s, want POST", r.Method)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{
					"user": map[string]any{
						"contributionCalendar": map[string]any{
							"totalCount": 11,
							"timezone":   "Europe/Moscow",
							"utcOffset":  10800,
							"days": []map[string]any{
								{"date": "2026-12-19", "count": 4},
								{"date": "2026-12-20", "count": 7},
								{"date": "2026-12-21", "count": 0},
							},
						},
					},
				},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	client := &Client{HTTPClient: srv.Client()}
	payload, err := client.FetchProfile(context.Background(), srv.URL, "alice", "")
	if err != nil {
		t.Fatalf("FetchProfile failed: %v", err)
	}
	if len(payload.Activity) != 2 {
		t.Fatalf("activity = %+v, want the two non-zero calendar days", payload.Activity)
	}
	if payload.Activity[0].DayBucket != "2026-12-19" || payload.Activity[0].Commits != 4 {
		t.Fatalf("unexpected activity[0]: %+v", payload.Activity[0])
	}
	if payload.Activity[1].DayBucket != "2026-12-20" || payload.Activity[1].Commits != 7 || payload.Activity[1].PRs != 1 {
		t.Fatalf("unexpected activity[1]: %+v", payload.Activity[1])
	}
}

func TestFetchProfileFallsBackToEventsWithoutCalendar(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v4/users":
			_ = json.NewEncoder(w).Encode([]map[string]any{{"id": 42, "username": "alice", "name": "Alice"}})
		case "/api/v4/users/42/projects":
			_ = json.NewEncoder(w).Encode([]any{})
		case "/api/v4/users/42/events":
			_ = json.NewEncoder(w).Encode([]map[string]any{
				{"id": 1, "action_name": "pushed to", "created_at": "2026-12-20T09:00:00Z", "push_data": map[string]any{"commit_count": 30}},
				{"id": 2, "action_name": "pushed new", "created_at": "2026-12-20T10:00:00Z", "push_data": map[string]any{"commit_count": 1, "ref_type": "branch"}},
			})
		default:
			http.NotFound(w, r) // an instance without /api/graphql
		}
	}))
	defer srv.Close()

	client := &Client{HTTPClient: srv.Client()}
	payload, err := client.FetchProfile(context.Background(), srv.URL, "alice", "")
	if err != nil {
		t.Fatalf("FetchProfile failed: %v", err)
	}
	if len(payload.Activity) != 1 || payload.Activity[0].Commits != 2 {
		t.Fatalf("activity = %+v, want one contribution per push event", payload.Activity)
	}
}
