package github

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRESTReposPaginates(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-RateLimit-Limit", "5000")
		w.Header().Set("X-RateLimit-Remaining", "4999")
		if r.URL.Query().Get("page") == "2" {
			_, _ = w.Write([]byte("[{\"name\":\"repo2\",\"full_name\":\"octo/repo2\"}]"))
			return
		}
		w.Header().Set("Link", "<http://"+r.Host+r.URL.Path+"?page=2>; rel=\"next\"")
		_, _ = w.Write([]byte("[{\"name\":\"repo1\",\"full_name\":\"octo/repo1\"}]"))
	}))
	defer srv.Close()
	c := &Client{BaseURL: srv.URL}
	repos, err := c.restRepos(context.Background(), "octo", "", false)
	if err != nil {
		t.Fatalf("restRepos: %v", err)
	}
	if len(repos) != 2 || repos[0].RepoName != "repo1" || repos[1].RepoName != "repo2" {
		t.Fatalf("unexpected repos: %+v", repos)
	}
}
