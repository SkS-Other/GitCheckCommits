package gitlab

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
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
	if payload.Activity[1].DayBucket != "2026-12-20" || payload.Activity[1].Commits != 4 || payload.Activity[1].PRs != 1 {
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
