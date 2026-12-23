package gitlab

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestStartDeviceFlow(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/oauth/authorize_device" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if got := r.Header.Get("Accept"); got != "application/json" {
			t.Errorf("Accept = %q, want application/json", got)
		}
		if got := r.Header.Get("User-Agent"); got != "GitCheckCommits" {
			t.Errorf("User-Agent = %q, want GitCheckCommits", got)
		}
		if err := r.ParseForm(); err != nil {
			t.Fatalf("ParseForm: %v", err)
		}
		if got := r.PostForm.Get("client_id"); got != DefaultOAuthClientID {
			t.Errorf("client_id = %q, want %q", got, DefaultOAuthClientID)
		}
		if got := r.PostForm.Get("scope"); got != "read_user read_api read_repository" {
			t.Errorf("scope = %q, want read_user read_api read_repository", got)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"device_code": "gl-dev-123",
			"user_code": "GLAB-1234",
			"verification_uri": "https://gitlab.com/oauth/device",
			"verification_uri_complete": "https://gitlab.com/oauth/device?user_code=GLAB-1234",
			"expires_in": 300,
			"interval": 5
		}`))
	}))
	defer srv.Close()

	client := &Client{HTTPClient: srv.Client()}
	resp, err := client.StartDeviceFlow(context.Background(), srv.URL, "")
	if err != nil {
		t.Fatalf("StartDeviceFlow returned error: %v", err)
	}
	if resp.DeviceCode != "gl-dev-123" {
		t.Errorf("DeviceCode = %q, want gl-dev-123", resp.DeviceCode)
	}
	if resp.UserCode != "GLAB-1234" {
		t.Errorf("UserCode = %q, want GLAB-1234", resp.UserCode)
	}
	if resp.VerificationURI != "https://gitlab.com/oauth/device" {
		t.Errorf("VerificationURI = %q, want https://gitlab.com/oauth/device", resp.VerificationURI)
	}
	if resp.ExpiresIn != 300 || resp.Interval != 5 {
		t.Errorf("unexpected expiresIn/interval: %+v", resp)
	}

	t.Run("falls back to verification_uri_complete", func(t *testing.T) {
		completeSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{
				"device_code": "gl-dev-456",
				"user_code": "GLAB-5678",
				"verification_uri_complete": "https://gitlab.com/oauth/device?user_code=GLAB-5678",
				"expires_in": 300,
				"interval": 5
			}`))
		}))
		defer completeSrv.Close()

		c := &Client{HTTPClient: completeSrv.Client()}
		r, err := c.StartDeviceFlow(context.Background(), completeSrv.URL, "custom-id")
		if err != nil {
			t.Fatalf("StartDeviceFlow returned error: %v", err)
		}
		if r.VerificationURI != "https://gitlab.com/oauth/device?user_code=GLAB-5678" {
			t.Errorf("VerificationURI = %q, want verification_uri_complete", r.VerificationURI)
		}
	})

	t.Run("http error", func(t *testing.T) {
		errSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "bad request", http.StatusBadRequest)
		}))
		defer errSrv.Close()

		c := &Client{HTTPClient: errSrv.Client()}
		if _, err := c.StartDeviceFlow(context.Background(), errSrv.URL, "custom-id"); err == nil {
			t.Fatalf("expected error for HTTP 400")
		}
	})

	t.Run("missing fields", func(t *testing.T) {
		emptySrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"verification_uri": "https://gitlab.com/oauth/device"}`))
		}))
		defer emptySrv.Close()

		c := &Client{HTTPClient: emptySrv.Client()}
		if _, err := c.StartDeviceFlow(context.Background(), emptySrv.URL, "custom-id"); err == nil {
			t.Fatalf("expected error for missing device_code/user_code")
		}
	})
}

func TestPollDeviceTokenSuccessAfterPendingAndSlowDown(t *testing.T) {
	var attempts atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/oauth/token" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if got := r.Header.Get("Accept"); got != "application/json" {
			t.Errorf("Accept = %q, want application/json", got)
		}
		if got := r.Header.Get("User-Agent"); got != "GitCheckCommits" {
			t.Errorf("User-Agent = %q, want GitCheckCommits", got)
		}
		if err := r.ParseForm(); err != nil {
			t.Fatalf("ParseForm: %v", err)
		}
		if got := r.PostForm.Get("client_id"); got != DefaultOAuthClientID {
			t.Errorf("client_id = %q, want %q", got, DefaultOAuthClientID)
		}
		if got := r.PostForm.Get("device_code"); got != "gl-dev-code" {
			t.Errorf("device_code = %q, want gl-dev-code", got)
		}
		if got := r.PostForm.Get("grant_type"); got != "urn:ietf:params:oauth:grant-type:device_code" {
			t.Errorf("grant_type = %q", got)
		}

		w.Header().Set("Content-Type", "application/json")
		switch attempts.Add(1) {
		case 1:
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error": "authorization_pending"}`))
		case 2:
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error": "slow_down"}`))
		default:
			_, _ = w.Write([]byte(`{"access_token": "oauth_gitlab_token", "token_type": "Bearer"}`))
		}
	}))
	defer srv.Close()

	client := &Client{
		HTTPClient:           srv.Client(),
		pollIntervalOverride: time.Millisecond,
	}
	tok, err := client.PollDeviceToken(context.Background(), srv.URL, "", "gl-dev-code", 0)
	if err != nil {
		t.Fatalf("PollDeviceToken returned error: %v", err)
	}
	if tok != "oauth_gitlab_token" {
		t.Fatalf("token = %q, want oauth_gitlab_token", tok)
	}
	if attempts.Load() != 3 {
		t.Fatalf("attempts = %d, want 3", attempts.Load())
	}
}

func TestPollDeviceTokenDeniedAndExpired(t *testing.T) {
	tests := []struct {
		name       string
		status     int
		body       string
		wantSubstr string
	}{
		{
			name:       "access denied",
			status:     http.StatusBadRequest,
			body:       `{"error": "access_denied", "error_description": "The user has denied your application access."}`,
			wantSubstr: "access_denied",
		},
		{
			name:       "expired token",
			status:     http.StatusBadRequest,
			body:       `{"error": "expired_token", "error_description": "This device_code has expired."}`,
			wantSubstr: "expired_token",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer srv.Close()

			client := &Client{
				HTTPClient:           srv.Client(),
				pollIntervalOverride: time.Millisecond,
			}
			_, err := client.PollDeviceToken(context.Background(), srv.URL, "cid", "gl-dev-code", 1)
			if err == nil {
				t.Fatalf("expected error containing %q, got nil", tc.wantSubstr)
			}
			if !strings.Contains(err.Error(), tc.wantSubstr) {
				t.Fatalf("error = %q, want substring %q", err.Error(), tc.wantSubstr)
			}
		})
	}
}

func TestPollDeviceTokenCancel(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error": "authorization_pending"}`))
	}))
	defer srv.Close()

	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(10 * time.Millisecond)
		cancel()
	}()

	client := &Client{
		HTTPClient:           srv.Client(),
		pollIntervalOverride: 5 * time.Second,
	}
	_, err := client.PollDeviceToken(ctx, srv.URL, "cid", "gl-dev-code", 5)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestFetchAuthenticatedUsernameUsesBearer(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v4/user" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer gl_oauth_tok" {
			t.Errorf("Authorization = %q, want Bearer gl_oauth_tok", got)
		}
		if got := r.Header.Get("PRIVATE-TOKEN"); got != "" {
			t.Errorf("expected empty PRIVATE-TOKEN, got %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"username": "tanuki"}`))
	}))
	defer srv.Close()

	client := &Client{HTTPClient: srv.Client()}
	username, err := client.FetchAuthenticatedUsername(context.Background(), srv.URL, "gl_oauth_tok")
	if err != nil {
		t.Fatalf("FetchAuthenticatedUsername returned error: %v", err)
	}
	if username != "tanuki" {
		t.Fatalf("username = %q, want tanuki", username)
	}
}
