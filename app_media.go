package main

import (
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

const (
	maxFetchedImageBytes = 2 << 20
	maxImageCacheEntries = 64
)

var imageHostAllowlist = map[string]struct{}{
	"github.com":                    {},
	"avatars.githubusercontent.com": {},
	"www.gravatar.com":              {},
}

func parseAllowedImageURL(raw string) (*url.URL, error) {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return nil, fmt.Errorf("invalid image URL: only http and https URLs are allowed")
	}
	if parsed.User != nil {
		return nil, fmt.Errorf("invalid image URL: credentials are not allowed")
	}
	host := strings.ToLower(strings.TrimSuffix(parsed.Hostname(), "."))
	if _, ok := imageHostAllowlist[host]; !ok {
		return nil, fmt.Errorf("image host is not allowed: %s", host)
	}
	if p := parsed.Port(); p != "" && !((parsed.Scheme == "https" && p == "443") || (parsed.Scheme == "http" && p == "80")) {
		return nil, fmt.Errorf("image URL port is not allowed: %s", p)
	}
	return parsed, nil
}

func isBlockedImageIP(ip net.IP) bool {
	if ip == nil {
		return true
	}
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsUnspecified() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsMulticast() {
		return true
	}
	if ip4 := ip.To4(); ip4 != nil && ip4[0] == 100 && ip4[1] >= 64 && ip4[1] <= 127 {
		return true
	}
	return false
}

func (a *App) lookupImageIPs(ctx context.Context, host string) ([]net.IPAddr, error) {
	if a.imageLookupIP != nil {
		return a.imageLookupIP(ctx, host)
	}
	return net.DefaultResolver.LookupIPAddr(ctx, host)
}

func (a *App) validateImageHost(ctx context.Context, host string) error {
	ips, err := a.lookupImageIPs(ctx, host)
	if err != nil {
		return fmt.Errorf("failed to resolve image host %s: %w", host, err)
	}
	if len(ips) == 0 {
		return fmt.Errorf("image host %s resolved to no addresses", host)
	}
	for _, item := range ips {
		if isBlockedImageIP(item.IP) {
			return fmt.Errorf("image host %s resolves to a blocked address", host)
		}
	}
	return nil
}

func validateImageURLWithLookup(ctx context.Context, rawURL string, lookup imageIPLookup) (*url.URL, error) {
	parsed, err := parseAllowedImageURL(rawURL)
	if err != nil {
		return nil, err
	}
	ips, err := lookup(ctx, strings.ToLower(strings.TrimSuffix(parsed.Hostname(), ".")))
	if err != nil {
		return nil, fmt.Errorf("failed to resolve image host: %w", err)
	}
	if len(ips) == 0 {
		return nil, fmt.Errorf("image host resolved to no addresses")
	}
	for _, item := range ips {
		if isBlockedImageIP(item.IP) {
			return nil, fmt.Errorf("image host resolves to a blocked address")
		}
	}
	return parsed, nil
}

type imageIPLookup func(ctx context.Context, host string) ([]net.IPAddr, error)

func (a *App) imageClient() *http.Client {
	lookup := imageIPLookup(func(ctx context.Context, host string) ([]net.IPAddr, error) {
		return a.lookupImageIPs(ctx, host)
	})
	checkRedirect := func(req *http.Request, via []*http.Request) error {
		if len(via) >= 5 {
			return fmt.Errorf("too many image redirects")
		}
		_, err := validateImageURLWithLookup(req.Context(), req.URL.String(), lookup)
		return err
	}
	if a.imageHTTPClient != nil {
		client := *a.imageHTTPClient
		prev := client.CheckRedirect
		client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
			if err := checkRedirect(req, via); err != nil {
				return err
			}
			if prev != nil {
				return prev(req, via)
			}
			return nil
		}
		if client.Timeout == 0 {
			client.Timeout = 10 * time.Second
		}
		return &client
	}
	dialer := &net.Dialer{Timeout: 5 * time.Second}
	transport := &http.Transport{
		Proxy:               nil,
		TLSHandshakeTimeout: 10 * time.Second,
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			host, port, err := net.SplitHostPort(addr)
			if err != nil {
				return nil, err
			}
			ips, err := lookup(ctx, host)
			if err != nil {
				return nil, err
			}
			var lastErr error
			for _, item := range ips {
				if isBlockedImageIP(item.IP) {
					continue
				}
				conn, err := dialer.DialContext(ctx, network, net.JoinHostPort(item.IP.String(), port))
				if err == nil {
					return conn, nil
				}
				lastErr = err
			}
			if lastErr != nil {
				return nil, lastErr
			}
			return nil, fmt.Errorf("no allowed address for image host %s", host)
		},
	}
	return &http.Client{Timeout: 10 * time.Second, Transport: transport, CheckRedirect: checkRedirect}
}

func (a *App) imageCacheGet(key string) (string, bool) {
	a.imageCacheMu.Lock()
	defer a.imageCacheMu.Unlock()
	cached, ok := a.imageCache[key]
	if !ok {
		return "", false
	}
	for i, k := range a.imageCacheOrder {
		if k == key {
			a.imageCacheOrder = append(a.imageCacheOrder[:i], a.imageCacheOrder[i+1:]...)
			break
		}
	}
	a.imageCacheOrder = append(a.imageCacheOrder, key)
	return cached, true
}

func (a *App) imageCachePut(key, value string) {
	a.imageCacheMu.Lock()
	defer a.imageCacheMu.Unlock()
	if a.imageCache == nil {
		a.imageCache = make(map[string]string)
	}
	if _, exists := a.imageCache[key]; exists {
		for i, k := range a.imageCacheOrder {
			if k == key {
				a.imageCacheOrder = append(a.imageCacheOrder[:i], a.imageCacheOrder[i+1:]...)
				break
			}
		}
	} else if len(a.imageCache) >= maxImageCacheEntries && len(a.imageCacheOrder) > 0 {
		oldest := a.imageCacheOrder[0]
		a.imageCacheOrder = a.imageCacheOrder[1:]
		delete(a.imageCache, oldest)
	}
	a.imageCache[key] = value
	a.imageCacheOrder = append(a.imageCacheOrder, key)
}

func (a *App) FetchImageDataURL(imageURL string) (string, error) {
	rawURL := strings.TrimSpace(imageURL)
	parsed, err := parseAllowedImageURL(rawURL)
	if err != nil {
		return "", err
	}
	if cached, ok := a.imageCacheGet(rawURL); ok {
		return cached, nil
	}

	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	if err := a.validateImageHost(ctx, strings.ToLower(strings.TrimSuffix(parsed.Hostname(), "."))); err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return "", fmt.Errorf("failed to build image request: %w", err)
	}
	req.Header.Set("User-Agent", "GitCheckCommits")

	client := a.imageClient()
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to fetch image: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("image request returned HTTP %d", resp.StatusCode)
	}

	data, err := io.ReadAll(io.LimitReader(resp.Body, maxFetchedImageBytes+1))
	if err != nil {
		return "", fmt.Errorf("failed to read image body: %w", err)
	}
	if len(data) == 0 {
		return "", fmt.Errorf("image body is empty")
	}
	if len(data) > maxFetchedImageBytes {
		return "", fmt.Errorf("image exceeds maximum size of 2 MB")
	}

	mimeType := strings.TrimSpace(resp.Header.Get("Content-Type"))
	if idx := strings.Index(mimeType, ";"); idx != -1 {
		mimeType = strings.TrimSpace(mimeType[:idx])
	}
	mimeType = strings.ToLower(mimeType)
	if mimeType == "" {
		mimeType = http.DetectContentType(data)
		if idx := strings.Index(mimeType, ";"); idx != -1 {
			mimeType = strings.TrimSpace(mimeType[:idx])
		}
		mimeType = strings.ToLower(mimeType)
	}
	if !strings.HasPrefix(mimeType, "image/") {
		return "", fmt.Errorf("unsupported content type: %s", mimeType)
	}

	dataURL := "data:" + mimeType + ";base64," + base64.StdEncoding.EncodeToString(data)

	a.imageCachePut(rawURL, dataURL)

	return dataURL, nil
}

func (a *App) SavePNGFile(defaultName string, dataURL string) (string, error) {
	outPath, err := a.saveDialog(defaultName, "*.png")
	if err != nil || outPath == "" {
		return "", err
	}
	b64 := dataURL
	if idx := strings.Index(b64, ","); idx != -1 {
		b64 = b64[idx+1:]
	}
	raw, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(outPath, raw, 0o644); err != nil {
		return "", err
	}
	return outPath, nil
}

type NamedPNG struct {
	FileName string `json:"fileName"`
	DataURL  string `json:"dataUrl"`
}

func (a *App) SavePNGsToFolder(files []NamedPNG) (string, error) {
	app := application.Get()
	if app == nil {
		return "", fmt.Errorf("application is not initialized")
	}
	dir, err := app.Dialog.OpenFileWithOptions(&application.OpenFileDialogOptions{
		Title:                "Choose folder for PNG export",
		CanChooseDirectories: true,
		CanChooseFiles:       false,
	}).PromptForSingleSelection()
	if err != nil || dir == "" {
		return "", err
	}
	for _, f := range files {
		b64 := strings.TrimPrefix(f.DataURL, "data:image/png;base64,")
		if idx := strings.Index(b64, ","); idx != -1 && strings.HasPrefix(b64, "data:") {
			b64 = b64[idx+1:]
		}
		raw, err := base64.StdEncoding.DecodeString(b64)
		if err != nil {
			return "", fmt.Errorf("failed to decode %s: %w", f.FileName, err)
		}
		name := filepath.Base(f.FileName)
		if name == "." || name == "" || name == string(filepath.Separator) {
			continue
		}
		if err := os.WriteFile(filepath.Join(dir, name), raw, 0o644); err != nil {
			return "", fmt.Errorf("failed to write %s: %w", name, err)
		}
	}
	return dir, nil
}
