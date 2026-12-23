package gitlab

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/krl76/GitCheckCommits/internal/github"
)

const (
	// DefaultOAuthClientID is the GitLab OAuth App client ID used for Device Flow sign-in.
	DefaultOAuthClientID = "6cc45731d3c4f7b9867d85ae1833700f821fdae33328a69b03d8c547a8070704"

	defaultDeviceFlowScope = "read_user read_api read_repository"
	deviceGrantType        = "urn:ietf:params:oauth:grant-type:device_code"
)

// StartDeviceFlow initiates the GitLab OAuth Device Authorization Grant flow.
func (c *Client) StartDeviceFlow(ctx context.Context, baseURL, clientID string) (github.DeviceCodeResponse, error) {
	base := c.resolveBaseURL(baseURL)
	id := strings.TrimSpace(clientID)
	if id == "" {
		id = DefaultOAuthClientID
	}

	form := url.Values{}
	form.Set("client_id", id)
	form.Set("scope", defaultDeviceFlowScope)

	endpoint := base + "/oauth/authorize_device"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return github.DeviceCodeResponse{}, fmt.Errorf("build GitLab device code request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", defaultUserAgent)

	resp, err := c.httpClient().Do(req)
	if err != nil {
		return github.DeviceCodeResponse{}, fmt.Errorf("GitLab device code request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		if msg := strings.TrimSpace(string(body)); msg != "" {
			return github.DeviceCodeResponse{}, fmt.Errorf("GitLab device code error %d: %s", resp.StatusCode, msg)
		}
		return github.DeviceCodeResponse{}, fmt.Errorf("GitLab device code error %d", resp.StatusCode)
	}

	var raw struct {
		DeviceCode              string `json:"device_code"`
		UserCode                string `json:"user_code"`
		VerificationURI         string `json:"verification_uri"`
		VerificationURIComplete string `json:"verification_uri_complete"`
		ExpiresIn               int    `json:"expires_in"`
		Interval                int    `json:"interval"`
		Error                   string `json:"error"`
		ErrorDescription        string `json:"error_description"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return github.DeviceCodeResponse{}, fmt.Errorf("decode GitLab device code response: %w", err)
	}
	if raw.Error != "" {
		if raw.ErrorDescription != "" {
			return github.DeviceCodeResponse{}, fmt.Errorf("GitLab device flow error (%s): %s", raw.Error, raw.ErrorDescription)
		}
		return github.DeviceCodeResponse{}, fmt.Errorf("GitLab device flow error: %s", raw.Error)
	}
	if strings.TrimSpace(raw.DeviceCode) == "" || strings.TrimSpace(raw.UserCode) == "" {
		return github.DeviceCodeResponse{}, fmt.Errorf("GitLab device code response missing device_code or user_code")
	}

	verifyURI := strings.TrimSpace(raw.VerificationURI)
	if verifyURI == "" {
		verifyURI = strings.TrimSpace(raw.VerificationURIComplete)
	}

	return github.DeviceCodeResponse{
		DeviceCode:      raw.DeviceCode,
		UserCode:        raw.UserCode,
		VerificationURI: verifyURI,
		ExpiresIn:       raw.ExpiresIn,
		Interval:        raw.Interval,
	}, nil
}

// PollDeviceToken polls GitLab until the user authorizes the device code, denies access, or the code expires.
func (c *Client) PollDeviceToken(ctx context.Context, baseURL, clientID, deviceCode string, intervalSec int) (string, error) {
	base := c.resolveBaseURL(baseURL)
	id := strings.TrimSpace(clientID)
	if id == "" {
		id = DefaultOAuthClientID
	}
	code := strings.TrimSpace(deviceCode)
	if code == "" {
		return "", fmt.Errorf("device code cannot be empty")
	}

	if intervalSec <= 0 {
		intervalSec = 5
	}
	interval := time.Duration(intervalSec) * time.Second
	slowDownStep := 5 * time.Second
	if c != nil && c.pollIntervalOverride > 0 {
		interval = c.pollIntervalOverride
		slowDownStep = c.pollIntervalOverride
	}

	endpoint := base + "/oauth/token"
	for {
		timer := time.NewTimer(interval)
		select {
		case <-ctx.Done():
			timer.Stop()
			return "", ctx.Err()
		case <-timer.C:
		}

		form := url.Values{}
		form.Set("client_id", id)
		form.Set("device_code", code)
		form.Set("grant_type", deviceGrantType)

		req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
		if err != nil {
			return "", fmt.Errorf("build GitLab token poll request: %w", err)
		}
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("Accept", "application/json")
		req.Header.Set("User-Agent", defaultUserAgent)

		resp, err := c.httpClient().Do(req)
		if err != nil {
			if ctx.Err() != nil {
				return "", ctx.Err()
			}
			return "", fmt.Errorf("GitLab token poll request failed: %w", err)
		}

		var raw struct {
			AccessToken      string `json:"access_token"`
			TokenType        string `json:"token_type"`
			Scope            string `json:"scope"`
			Error            string `json:"error"`
			ErrorDescription string `json:"error_description"`
		}
		decodeErr := json.NewDecoder(resp.Body).Decode(&raw)
		statusCode := resp.StatusCode
		_ = resp.Body.Close()

		// RFC 8628 / GitLab return HTTP 400 with JSON error codes like authorization_pending.
		if statusCode >= 400 && (decodeErr != nil || raw.Error == "") {
			return "", fmt.Errorf("GitLab token poll HTTP error %d", statusCode)
		}
		if decodeErr != nil {
			return "", fmt.Errorf("decode GitLab token poll response: %w", decodeErr)
		}

		if strings.TrimSpace(raw.AccessToken) != "" {
			return raw.AccessToken, nil
		}

		switch raw.Error {
		case "authorization_pending":
			continue
		case "slow_down":
			interval += slowDownStep
			continue
		case "expired_token":
			if raw.ErrorDescription != "" {
				return "", fmt.Errorf("device code expired (expired_token): %s", raw.ErrorDescription)
			}
			return "", fmt.Errorf("device code expired (expired_token)")
		case "access_denied":
			if raw.ErrorDescription != "" {
				return "", fmt.Errorf("authorization denied (access_denied): %s", raw.ErrorDescription)
			}
			return "", fmt.Errorf("authorization denied (access_denied)")
		default:
			if raw.Error != "" && raw.ErrorDescription != "" {
				return "", fmt.Errorf("GitLab OAuth error (%s): %s", raw.Error, raw.ErrorDescription)
			}
			if raw.Error != "" {
				return "", fmt.Errorf("GitLab OAuth error: %s", raw.Error)
			}
			return "", fmt.Errorf("GitLab OAuth returned an empty access token")
		}
	}
}

// FetchAuthenticatedUsername returns the username of the user owning token.
func (c *Client) FetchAuthenticatedUsername(ctx context.Context, baseURL, token string) (string, error) {
	if strings.TrimSpace(token) == "" {
		return "", fmt.Errorf("GitLab token cannot be empty")
	}
	base := c.resolveBaseURL(baseURL)
	var rawUser glUser
	if _, err := c.getJSON(ctx, base, "/api/v4/user", token, &rawUser); err != nil {
		return "", err
	}
	if strings.TrimSpace(rawUser.Username) == "" {
		return "", fmt.Errorf("GitLab /api/v4/user response missing username")
	}
	return rawUser.Username, nil
}
