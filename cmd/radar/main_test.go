package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/parkr/radar"
)

// fakeStorage records the URLs it is asked to save.
type fakeStorage chan string

func (s fakeStorage) Create(ctx context.Context, m radar.RadarItem) error {
	s <- m.URL
	return nil
}

func (s fakeStorage) Shutdown(ctx context.Context) {}

func TestGetMailgunService_MissingCredentials(t *testing.T) {
	t.Setenv("MG_FROM_EMAIL", "radar@example.com")
	t.Setenv("MG_API_KEY", "")
	t.Setenv("MG_DOMAIN", "")

	storage := make(fakeStorage, 2)
	h := radar.NewEmailHandler(storage, getMailgunService(), []string{"me@example.com"}, false, make(chan bool, 2))
	go h.Start()

	// The reply to the first URL is sent before the second is saved.
	for _, u := range []string{"https://example.com/1", "https://example.com/2"} {
		form := url.Values{"From": {"me@example.com"}, "body-plain": {u}}
		req := httptest.NewRequest("POST", "/emails", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != http.StatusCreated {
			t.Fatalf("emailing %s: expected status 201, got %d", u, w.Code)
		}
		select {
		case <-storage:
		case <-time.After(5 * time.Second):
			t.Fatalf("%s was never saved", u)
		}
	}
}
