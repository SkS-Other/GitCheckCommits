package github

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	// DefaultOAuthClientID is the GitHub OAuth App client ID used for Device Flow sign-in.
	DefaultOAuthClientID = "Ov23li7x6Q5fXi0sRgIJ"
	// DefaultAuthBaseURL is the base URL for GitHub OAuth Device Flow endpoints.
	DefaultAuthBaseURL = "https://github.com"

	defaultDeviceFlowScope = "read:user repo"
	deviceGrantType        = "urn:ietf:params:oauth:grant-type:device_code"
)

// DeviceCodeResponse holds the device authorization payload returned by GitHub.
type DeviceCodeResponse struct {
	DeviceCode      string `json:"deviceCode"`
	UserCode        string `json:"userCode"`
	VerificationURI string `json:"verificationUri"`
	ExpiresIn       int    `json:"expiresIn"`
	Interval        int    `json:"interval"`
}

func (c *Client) authBaseURL() string {
	if c != nil && strings.TrimSpace(c.AuthBaseURL) != "" {
		return strings.TrimRight(c.AuthBaseURL, "/")
	}
	return DefaultAuthBaseURL
}

// StartDeviceFlow initiates the GitHub OAuth Device Authorization Grant flow.
func (c *Client) StartDeviceFlow(ctx context.Context, clientID string) (DeviceCodeResponse, error) {
	id := strings.TrimSpace(clientID)
	if id == "" {
		id = DefaultOAuthClientID
	}

	form := url.Values{}
	form.Set("client_id", id)
	form.Set("scope", defaultDeviceFlowScope)

	endpoint := c.authBaseURL() + "/login/device/code"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return DeviceCodeResponse{}, fmt.Errorf("build GitHub device code request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", defaultUserAgent)

	resp, err := c.httpClient().Do(req)
	if err != nil {
		return DeviceCodeResponse{}, fmt.Errorf("GitHub device code request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		if msg := strings.TrimSpace(string(body)); msg != "" {
			return DeviceCodeResponse{}, fmt.Errorf("GitHub device code error %d: %s", resp.StatusCode, msg)
		}
		return DeviceCodeResponse{}, fmt.Errorf("GitHub device code error %d", resp.StatusCode)
	}

	var raw struct {
		DeviceCode       string `json:"device_code"`
		UserCode         string `json:"user_code"`
		VerificationURI  string `json:"verification_uri"`
		ExpiresIn        int    `json:"expires_in"`
		Interval         int    `json:"interval"`
		Error            string `json:"error"`
		ErrorDescription string `json:"error_description"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return DeviceCodeResponse{}, fmt.Errorf("decode GitHub device code response: %w", err)
	}
	if raw.Error != "" {
		if raw.ErrorDescription != "" {
			return DeviceCodeResponse{}, fmt.Errorf("GitHub device flow error (%s): %s", raw.Error, raw.ErrorDescription)
		}
		return DeviceCodeResponse{}, fmt.Errorf("GitHub device flow error: %s", raw.Error)
	}
	if strings.TrimSpace(raw.DeviceCode) == "" || strings.TrimSpace(raw.UserCode) == "" {
		return DeviceCodeResponse{}, fmt.Errorf("GitHub device code response missing device_code or user_code")
	}

	return DeviceCodeResponse{
		DeviceCode:      raw.DeviceCode,
		UserCode:        raw.UserCode,
		VerificationURI: raw.VerificationURI,
		ExpiresIn:       raw.ExpiresIn,
		Interval:        raw.Interval,
	}, nil
}

// PollDeviceToken polls GitHub until the user authorizes the device code, denies access, or the code expires.
func (c *Client) PollDeviceToken(ctx context.Context, clientID, deviceCode string, intervalSec int) (string, error) {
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

	endpoint := c.authBaseURL() + "/login/oauth/access_token"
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
			return "", fmt.Errorf("build GitHub token poll request: %w", err)
		}
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("Accept", "application/json")
		req.Header.Set("User-Agent", defaultUserAgent)

		resp, err := c.httpClient().Do(req)
		if err != nil {
			if ctx.Err() != nil {
				return "", ctx.Err()
			}
			return "", fmt.Errorf("GitHub token poll request failed: %w", err)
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

		if statusCode >= 400 {
			return "", fmt.Errorf("GitHub token poll HTTP error %d", statusCode)
		}
		if decodeErr != nil {
			return "", fmt.Errorf("decode GitHub token poll response: %w", decodeErr)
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
				return "", fmt.Errorf("GitHub OAuth error (%s): %s", raw.Error, raw.ErrorDescription)
			}
			if raw.Error != "" {
				return "", fmt.Errorf("GitHub OAuth error: %s", raw.Error)
			}
			return "", fmt.Errorf("GitHub OAuth returned an empty access token")
		}
	}
}

// FetchAuthenticatedUserLogin returns the login of the user owning token.
func (c *Client) FetchAuthenticatedUserLogin(ctx context.Context, token string) (string, error) {
	if strings.TrimSpace(token) == "" {
		return "", fmt.Errorf("GitHub token cannot be empty")
	}
	var rawUser ghUser
	if _, err := c.getJSON(ctx, "/user", token, &rawUser); err != nil {
		return "", err
	}
	if strings.TrimSpace(rawUser.Login) == "" {
		return "", fmt.Errorf("GitHub /user response missing login")
	}
	return rawUser.Login, nil
}
