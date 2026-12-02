package jike

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

// tokenFile is the on-disk path for persisted tokens.
func tokenFile() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = os.Getenv("HOME")
	}
	return filepath.Join(dir, "jike", "token.json")
}

// TokenData is the persisted token set.
type TokenData struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// LoadToken reads the stored token from disk.
func LoadToken() (TokenData, bool) {
	b, err := os.ReadFile(tokenFile())
	if err != nil {
		return TokenData{}, false
	}
	var td TokenData
	if json.Unmarshal(b, &td) != nil || td.AccessToken == "" {
		return TokenData{}, false
	}
	return td, true
}

// SaveToken writes tokens to disk.
func SaveToken(td TokenData) error {
	p := tokenFile()
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return err
	}
	b, err := json.MarshalIndent(td, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(p, b, 0o600)
}

// sessionCreateResp is the response from /sessions.create.
type sessionCreateResp struct {
	UUID string `json:"uuid"`
}

// sessionConfirmResp is the response from /sessions.wait_for_confirmation.
type sessionConfirmResp struct {
	ConfirmState string `json:"confirmState"`
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
}

// CreateSession calls /sessions.create and returns a login UUID.
// The user should open jike://u/session/<uuid> to confirm.
func CreateSession(ctx context.Context, baseURL, userAgent string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+"/sessions.create",
		bytes.NewReader([]byte("{}")))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", userAgent)

	hc := &http.Client{Timeout: 30 * time.Second}
	resp, err := hc.Do(req)
	if err != nil {
		return "", err
	}
	defer func() { _ = resp.Body.Close() }()

	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	var sr sessionCreateResp
	if err := json.Unmarshal(b, &sr); err != nil {
		return "", fmt.Errorf("parse session: %w", err)
	}
	if sr.UUID == "" {
		return "", fmt.Errorf("no UUID in response")
	}
	return sr.UUID, nil
}

// WaitForConfirmation polls /sessions.wait_for_confirmation until confirmed
// or the context is cancelled. Returns access and refresh tokens.
func WaitForConfirmation(ctx context.Context, baseURL, userAgent, uuid string) (TokenData, error) {
	hc := &http.Client{Timeout: 30 * time.Second}
	for {
		select {
		case <-ctx.Done():
			return TokenData{}, ctx.Err()
		default:
		}

		body := fmt.Sprintf(`{"uuid":%q}`, uuid)
		req, err := http.NewRequestWithContext(ctx, http.MethodPost,
			baseURL+"/sessions.wait_for_confirmation", bytes.NewReader([]byte(body)))
		if err != nil {
			return TokenData{}, err
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("User-Agent", userAgent)

		resp, err := hc.Do(req)
		if err != nil {
			return TokenData{}, err
		}
		b, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()

		var cr sessionConfirmResp
		if err := json.Unmarshal(b, &cr); err != nil {
			return TokenData{}, fmt.Errorf("parse confirmation: %w", err)
		}

		switch cr.ConfirmState {
		case "CONFIRMED":
			return TokenData{
				AccessToken:  cr.AccessToken,
				RefreshToken: cr.RefreshToken,
				UpdatedAt:    time.Now(),
			}, nil
		case "EXPIRED":
			return TokenData{}, fmt.Errorf("session expired")
		case "WAITING", "SCANNED":
			// keep polling
		default:
			if cr.AccessToken != "" {
				// Some responses don't include confirmState but do have tokens
				return TokenData{
					AccessToken:  cr.AccessToken,
					RefreshToken: cr.RefreshToken,
					UpdatedAt:    time.Now(),
				}, nil
			}
		}

		select {
		case <-ctx.Done():
			return TokenData{}, ctx.Err()
		case <-time.After(2 * time.Second):
		}
	}
}

// refreshTokenResp is the response from /app_auth_tokens.refresh.
type refreshTokenResp struct {
	AccessToken  string `json:"x-jike-access-token"`
	RefreshToken string `json:"x-jike-refresh-token"`
}

// RefreshAccessToken exchanges a refresh token for a new access token.
func (c *Client) RefreshAccessToken(ctx context.Context) error {
	if c.cfg.RefreshToken == "" {
		return fmt.Errorf("no refresh token available")
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		c.cfg.BaseURL+"/app_auth_tokens.refresh", bytes.NewReader([]byte("{}")))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", c.cfg.UserAgent)
	req.Header.Set("x-jike-refresh-token", c.cfg.RefreshToken)

	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("refresh failed: http %d", resp.StatusCode)
	}

	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	var rr refreshTokenResp
	if err := json.Unmarshal(b, &rr); err != nil {
		return fmt.Errorf("parse refresh response: %w", err)
	}
	if rr.AccessToken == "" {
		return fmt.Errorf("no access token in refresh response")
	}

	c.cfg.AccessToken = rr.AccessToken
	if rr.RefreshToken != "" {
		c.cfg.RefreshToken = rr.RefreshToken
	}
	// Persist updated tokens
	_ = SaveToken(TokenData{
		AccessToken:  c.cfg.AccessToken,
		RefreshToken: c.cfg.RefreshToken,
		UpdatedAt:    time.Now(),
	})
	return nil
}
