package github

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
		if r.URL.Path != "/login/device/code" {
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
		if got := r.PostForm.Get("scope"); got != "read:user repo" {
			t.Errorf("scope = %q, want read:user repo", got)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"device_code": "dev-123",
			"user_code": "ABCD-1234",
			"verification_uri": "https://github.com/login/device",
			"expires_in": 900,
			"interval": 5
		}`))
	}))
	defer srv.Close()

	client := &Client{AuthBaseURL: srv.URL}
	resp, err := client.StartDeviceFlow(context.Background(), "")
	if err != nil {
		t.Fatalf("StartDeviceFlow returned error: %v", err)
	}
	if resp.DeviceCode != "dev-123" {
		t.Errorf("DeviceCode = %q, want dev-123", resp.DeviceCode)
	}
	if resp.UserCode != "ABCD-1234" {
		t.Errorf("UserCode = %q, want ABCD-1234", resp.UserCode)
	}
	if resp.VerificationURI != "https://github.com/login/device" {
		t.Errorf("VerificationURI = %q, want https://github.com/login/device", resp.VerificationURI)
	}
	if resp.ExpiresIn != 900 || resp.Interval != 5 {
		t.Errorf("unexpected expiresIn/interval: %+v", resp)
	}

	t.Run("http error", func(t *testing.T) {
		errSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "bad request", http.StatusBadRequest)
		}))
		defer errSrv.Close()

		c := &Client{AuthBaseURL: errSrv.URL}
		if _, err := c.StartDeviceFlow(context.Background(), "custom-id"); err == nil {
			t.Fatalf("expected error for HTTP 400")
		}
	})

	t.Run("missing fields", func(t *testing.T) {
		emptySrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"verification_uri": "https://github.com/login/device"}`))
		}))
		defer emptySrv.Close()

		c := &Client{AuthBaseURL: emptySrv.URL}
		if _, err := c.StartDeviceFlow(context.Background(), "custom-id"); err == nil {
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
		if r.URL.Path != "/login/oauth/access_token" {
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
		if got := r.PostForm.Get("device_code"); got != "dev-code" {
			t.Errorf("device_code = %q, want dev-code", got)
		}
		if got := r.PostForm.Get("grant_type"); got != "urn:ietf:params:oauth:grant-type:device_code" {
			t.Errorf("grant_type = %q", got)
		}

		w.Header().Set("Content-Type", "application/json")
		switch attempts.Add(1) {
		case 1:
			_, _ = w.Write([]byte(`{"error": "authorization_pending"}`))
		case 2:
			_, _ = w.Write([]byte(`{"error": "slow_down"}`))
		default:
			_, _ = w.Write([]byte(`{"access_token": "gho_success_token", "token_type": "bearer"}`))
		}
	}))
	defer srv.Close()

	client := &Client{
		AuthBaseURL:          srv.URL,
		pollIntervalOverride: time.Millisecond,
	}
	tok, err := client.PollDeviceToken(context.Background(), "", "dev-code", 0)
	if err != nil {
		t.Fatalf("PollDeviceToken returned error: %v", err)
	}
	if tok != "gho_success_token" {
		t.Fatalf("token = %q, want gho_success_token", tok)
	}
	if attempts.Load() != 3 {
		t.Fatalf("attempts = %d, want 3", attempts.Load())
	}
}

func TestPollDeviceTokenDeniedAndExpired(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		wantSubstr string
	}{
		{
			name:       "access denied",
			body:       `{"error": "access_denied", "error_description": "The user has denied your application access."}`,
			wantSubstr: "access_denied",
		},
		{
			name:       "expired token",
			body:       `{"error": "expired_token", "error_description": "This 'device_code' has expired."}`,
			wantSubstr: "expired_token",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(tc.body))
			}))
			defer srv.Close()

			client := &Client{
				AuthBaseURL:          srv.URL,
				pollIntervalOverride: time.Millisecond,
			}
			_, err := client.PollDeviceToken(context.Background(), "cid", "dev-code", 1)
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
		_, _ = w.Write([]byte(`{"error": "authorization_pending"}`))
	}))
	defer srv.Close()

	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(10 * time.Millisecond)
		cancel()
	}()

	client := &Client{
		AuthBaseURL:          srv.URL,
		pollIntervalOverride: 5 * time.Second,
	}
	_, err := client.PollDeviceToken(ctx, "cid", "dev-code", 5)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestFetchAuthenticatedUserLogin(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/user" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer gho_tok" {
			t.Errorf("Authorization = %q, want Bearer gho_tok", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"login": "octocat"}`))
	}))
	defer srv.Close()

	client := &Client{BaseURL: srv.URL}
	login, err := client.FetchAuthenticatedUserLogin(context.Background(), "gho_tok")
	if err != nil {
		t.Fatalf("FetchAuthenticatedUserLogin returned error: %v", err)
	}
	if login != "octocat" {
		t.Fatalf("login = %q, want octocat", login)
	}
}
