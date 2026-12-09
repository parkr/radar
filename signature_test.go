package radar

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"
)

// noopStorage accepts every item.
type noopStorage struct{}

func (noopStorage) Create(ctx context.Context, m RadarItem) error { return nil }
func (noopStorage) Shutdown(ctx context.Context)                  {}

func signedEmail(key string, sentAt time.Time) url.Values {
	timestamp, token := strconv.FormatInt(sentAt.Unix(), 10), "token"
	mac := hmac.New(sha256.New, []byte(key))
	mac.Write([]byte(timestamp + token))
	return url.Values{
		"From":       {"me@example.com"},
		"body-plain": {"https://example.com/1"},
		"timestamp":  {timestamp},
		"token":      {token},
		"signature":  {hex.EncodeToString(mac.Sum(nil))},
	}
}

func TestEmailHandler_WebhookSigningKey(t *testing.T) {
	unsigned := url.Values{"From": {"me@example.com"}, "body-plain": {"https://example.com/1"}}
	testcases := []struct {
		name     string
		key      string
		form     url.Values
		expected int
	}{
		{"signed", "key", signedEmail("key", time.Now()), http.StatusCreated},
		{"retried hours later", "key", signedEmail("key", time.Now().Add(-8*time.Hour)), http.StatusCreated},
		{"too old", "key", signedEmail("key", time.Now().Add(-13*time.Hour)), http.StatusUnauthorized},
		{"wrong key", "key", signedEmail("other", time.Now()), http.StatusUnauthorized},
		{"unsigned", "key", unsigned, http.StatusUnauthorized},
		{"no key configured", "", unsigned, http.StatusCreated},
	}
	for _, testcase := range testcases {
		t.Run(testcase.name, func(t *testing.T) {
			h := NewEmailHandler(noopStorage{}, NewMailgunService(nil, ""), []string{"me@example.com"}, false, nil)
			h.WebhookSigningKey = testcase.key

			req := httptest.NewRequest("POST", "/emails", strings.NewReader(testcase.form.Encode()))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			w := httptest.NewRecorder()
			h.ServeHTTP(w, req)
			if w.Code != testcase.expected {
				t.Fatalf("expected status %d, got %d: %s", testcase.expected, w.Code, w.Body)
			}
		})
	}
}
