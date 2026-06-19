package provider

import (
	"context"
	"crypto/rsa"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"crypto/rand"
)

func TestGitHubAppInstallationToken(t *testing.T) {
	key, _ := rsa.GenerateKey(rand.Reader, 2048)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.Header.Get("Authorization"), "Bearer ") {
			t.Error("missing app JWT bearer")
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"token": "ghs_install", "expires_at": time.Now().Add(time.Hour)})
	}))
	defer srv.Close()
	app := &GitHubApp{AppID: "123", InstallationID: "456", Key: key, BaseURL: srv.URL}
	// jwt must have three parts
	j, err := app.jwt(time.Now())
	if err != nil || strings.Count(j, ".") != 2 {
		t.Fatalf("bad jwt: %q %v", j, err)
	}
	tok, _, err := app.InstallationToken(context.Background())
	if err != nil || tok != "ghs_install" {
		t.Fatalf("token exchange failed: %q %v", tok, err)
	}
}

func TestDeviceFlow(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/login/device/code":
			_ = json.NewEncoder(w).Encode(map[string]any{"device_code": "dc", "user_code": "WXYZ-1234", "verification_uri": "https://github.com/login/device", "interval": 1})
		case "/login/oauth/access_token":
			_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "gho_token"})
		}
	}))
	defer srv.Close()
	d := &DeviceFlow{ClientID: "cli", BaseURL: srv.URL}
	dc, err := d.RequestCode(context.Background(), "repo")
	if err != nil || dc.UserCode != "WXYZ-1234" {
		t.Fatalf("device code request failed: %+v %v", dc, err)
	}
	tok, err := d.PollToken(context.Background(), dc.DeviceCode, dc.Interval, time.Now().Add(5*time.Second))
	if err != nil || tok != "gho_token" {
		t.Fatalf("poll failed: %q %v", tok, err)
	}
}
