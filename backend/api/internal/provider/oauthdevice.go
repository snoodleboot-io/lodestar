package provider

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// DeviceFlow implements OAuth 2.0 device authorization (LDS-36): show the user a
// code, then poll for the token. Friendlier than pasting a raw PAT.
type DeviceFlow struct {
	ClientID string
	BaseURL  string // default https://github.com
	Client   *http.Client
}

func (d *DeviceFlow) base() string {
	if d.BaseURL != "" {
		return d.BaseURL
	}
	return "https://github.com"
}

type DeviceCode struct {
	DeviceCode      string `json:"device_code"`
	UserCode        string `json:"user_code"`
	VerificationURI string `json:"verification_uri"`
	Interval        int    `json:"interval"`
}

func (d *DeviceFlow) RequestCode(ctx context.Context, scope string) (*DeviceCode, error) {
	form := url.Values{"client_id": {d.ClientID}, "scope": {scope}}
	dc := &DeviceCode{}
	if err := d.postForm(ctx, "/login/device/code", form, dc); err != nil {
		return nil, err
	}
	return dc, nil
}

// PollToken polls until the user authorises or the deadline passes.
func (d *DeviceFlow) PollToken(ctx context.Context, deviceCode string, interval int, deadline time.Time) (string, error) {
	if interval <= 0 {
		interval = 5
	}
	for time.Now().Before(deadline) {
		form := url.Values{
			"client_id":   {d.ClientID},
			"device_code": {deviceCode},
			"grant_type":  {"urn:ietf:params:oauth:grant-type:device_code"},
		}
		var out struct {
			AccessToken string `json:"access_token"`
			Error       string `json:"error"`
		}
		if err := d.postForm(ctx, "/login/oauth/access_token", form, &out); err != nil {
			return "", err
		}
		if out.AccessToken != "" {
			return out.AccessToken, nil
		}
		if out.Error != "" && out.Error != "authorization_pending" && out.Error != "slow_down" {
			return "", errors.New("device flow: " + out.Error)
		}
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-time.After(time.Duration(interval) * time.Second):
		}
	}
	return "", errors.New("device flow: timed out waiting for authorisation")
}

func (d *DeviceFlow) postForm(ctx context.Context, path string, form url.Values, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, d.base()+path, strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	resp, err := defaultClient(d.Client).Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return json.NewDecoder(resp.Body).Decode(out)
}
