package webhook

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func sign(secret, body string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(body))
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

func TestWebhookFiresOnValidSignature(t *testing.T) {
	body := `{"ref":"refs/heads/main","repository":{"full_name":"acme/platform-core"}}`
	var got string
	h := &Handler{Secret: "s3cret", OnPush: func(repo, ref string) { got = repo }}

	req := httptest.NewRequest(http.MethodPost, "/webhook", strings.NewReader(body))
	req.Header.Set("X-Hub-Signature-256", sign("s3cret", body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusAccepted || got != "acme/platform-core" {
		t.Fatalf("valid push should fire OnPush; code=%d repo=%q", rec.Code, got)
	}
}

func TestWebhookRejectsBadSignature(t *testing.T) {
	body := `{"ref":"refs/heads/main","repository":{"full_name":"acme/x"}}`
	fired := false
	h := &Handler{Secret: "s3cret", OnPush: func(string, string) { fired = true }}
	req := httptest.NewRequest(http.MethodPost, "/webhook", strings.NewReader(body))
	req.Header.Set("X-Hub-Signature-256", sign("WRONG", body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized || fired {
		t.Fatalf("bad signature must be rejected; code=%d fired=%v", rec.Code, fired)
	}
}
