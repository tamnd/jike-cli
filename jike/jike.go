// Package jike is the library behind the jike command line:
// the HTTP client, request shaping, and the typed data models for Jike (即刻).
//
// Jike's REST API at api.ruguoapp.com requires authentication for all
// endpoints. Use `jike login` to authenticate via QR code, or supply
// JIKE_ACCESS_TOKEN from an existing session.
//
// API base URL: https://api.ruguoapp.com
// Auth header:  x-jike-access-token: <token>
// All requests: POST with Content-Type: application/json
package jike

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

// APIHost is the Jike API hostname.
const APIHost = "api.ruguoapp.com"

// APIBaseURL is the Jike API root.
const APIBaseURL = "https://" + APIHost

// WebHost is the Jike web hostname.
const WebHost = "web.okjike.com"

// DefaultUserAgent identifies this client.
const DefaultUserAgent = "jike/dev (+https://github.com/tamnd/jike-cli)"

// Config holds constructor parameters for Client.
type Config struct {
	// BaseURL is the API root. Override in tests.
	BaseURL      string
	UserAgent    string
	AccessToken  string
	RefreshToken string
	Rate         time.Duration
	Retries      int
	Timeout      time.Duration
}

// DefaultConfig returns sensible defaults.
func DefaultConfig() Config {
	return Config{
		BaseURL:   APIBaseURL,
		UserAgent: DefaultUserAgent,
		Rate:      200 * time.Millisecond,
		Retries:   3,
		Timeout:   30 * time.Second,
	}
}

// Client is a rate-limited HTTP client for the Jike API.
type Client struct {
	cfg  Config
	http *http.Client
	mu   sync.Mutex
	last time.Time
}

// NewClient returns a Client configured with cfg.
func NewClient(cfg Config) *Client {
	return &Client{
		cfg:  cfg,
		http: &http.Client{Timeout: cfg.Timeout},
	}
}

// post sends a POST request with JSON body and reads the response.
func (c *Client) post(ctx context.Context, path string, body any) ([]byte, error) {
	var lastErr error
	for attempt := 0; attempt <= c.cfg.Retries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff(attempt)):
			}
		}
		data, retry, err := c.do(ctx, path, body)
		if err == nil {
			return data, nil
		}
		lastErr = err
		if !retry {
			return nil, err
		}
	}
	return nil, fmt.Errorf("post %s: %w", path, lastErr)
}

func (c *Client) do(ctx context.Context, path string, body any) ([]byte, bool, error) {
	c.pace()

	var bodyReader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, false, err
		}
		bodyReader = bytes.NewReader(b)
	} else {
		bodyReader = bytes.NewReader([]byte("{}"))
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.cfg.BaseURL+path, bodyReader)
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("User-Agent", c.cfg.UserAgent)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	if c.cfg.AccessToken != "" {
		req.Header.Set("x-jike-access-token", c.cfg.AccessToken)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, true, err
	}
	defer func() { _ = resp.Body.Close() }()

	// 401 is not retryable from here; caller handles token refresh
	if resp.StatusCode == http.StatusUnauthorized {
		return nil, false, ErrUnauthorized
	}
	if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
		return nil, true, fmt.Errorf("http %d", resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, false, fmt.Errorf("http %d", resp.StatusCode)
	}

	data, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, true, err
	}
	return data, false, nil
}

// pace blocks until at least Rate has elapsed since the last request.
func (c *Client) pace() {
	if c.cfg.Rate <= 0 {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if wait := c.cfg.Rate - time.Since(c.last); wait > 0 {
		time.Sleep(wait)
	}
	c.last = time.Now()
}

func backoff(attempt int) time.Duration {
	d := time.Duration(attempt) * 500 * time.Millisecond
	if d > 5*time.Second {
		d = 5 * time.Second
	}
	return d
}
