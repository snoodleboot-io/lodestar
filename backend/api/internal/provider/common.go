package provider

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"
)

// errCloneNotImpl: discovery/auth are implemented per provider; content extraction
// shares the gitclone-tagged path (LDS-6), whose generalisation to non-GitHub
// providers is a tracked follow-up.
var errCloneNotImpl = errors.New("FetchDocs: build with -tags gitclone (LDS-6); generalisation to this provider is a follow-up")

func defaultClient(c *http.Client) *http.Client {
	if c != nil {
		return c
	}
	return &http.Client{Timeout: 20 * time.Second}
}

// getJSON issues a GET and decodes JSON into out. headers carries auth; secrets
// are never logged.
func getJSON(ctx context.Context, client *http.Client, url string, headers map[string]string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := defaultClient(client).Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("GET %s: status %d", url, resp.StatusCode)
	}
	return json.NewDecoder(resp.Body).Decode(out)
}
