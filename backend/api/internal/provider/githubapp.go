package provider

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// GitHubApp mints short-lived, installation-scoped tokens (LDS-35): sign an app
// JWT (RS256) with the app private key, exchange it for an installation token.
// Preferred over long-lived PATs.
type GitHubApp struct {
	AppID          string
	InstallationID string
	Key            *rsa.PrivateKey
	BaseURL        string
	Client         *http.Client
}

func (a *GitHubApp) base() string {
	if a.BaseURL != "" {
		return a.BaseURL
	}
	return "https://api.github.com"
}

// jwt builds a signed app JWT valid for ~9 minutes.
func (a *GitHubApp) jwt(now time.Time) (string, error) {
	enc := base64.RawURLEncoding.EncodeToString
	hdr, _ := json.Marshal(map[string]string{"alg": "RS256", "typ": "JWT"})
	claims, _ := json.Marshal(map[string]any{
		"iat": now.Add(-30 * time.Second).Unix(),
		"exp": now.Add(9 * time.Minute).Unix(),
		"iss": a.AppID,
	})
	signingInput := enc(hdr) + "." + enc(claims)
	sum := sha256.Sum256([]byte(signingInput))
	sig, err := rsa.SignPKCS1v15(rand.Reader, a.Key, crypto.SHA256, sum[:])
	if err != nil {
		return "", err
	}
	return signingInput + "." + enc(sig), nil
}

// InstallationToken exchanges the app JWT for a scoped installation token.
func (a *GitHubApp) InstallationToken(ctx context.Context) (token string, expires time.Time, err error) {
	j, err := a.jwt(time.Now())
	if err != nil {
		return "", time.Time{}, err
	}
	u := fmt.Sprintf("%s/app/installations/%s/access_tokens", a.base(), a.InstallationID)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u, strings.NewReader("{}"))
	if err != nil {
		return "", time.Time{}, err
	}
	req.Header.Set("Authorization", "Bearer "+j)
	req.Header.Set("Accept", "application/vnd.github+json")
	resp, err := defaultClient(a.Client).Do(req)
	if err != nil {
		return "", time.Time{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return "", time.Time{}, fmt.Errorf("github app token: status %d", resp.StatusCode)
	}
	var out struct {
		Token     string    `json:"token"`
		ExpiresAt time.Time `json:"expires_at"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", time.Time{}, err
	}
	return out.Token, out.ExpiresAt, nil
}
