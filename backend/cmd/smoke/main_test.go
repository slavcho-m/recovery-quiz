package main

import (
	"bytes"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/slavcho-m/recovery-quiz/backend/content"
	"github.com/slavcho-m/recovery-quiz/backend/internal/httpapi"
	"github.com/slavcho-m/recovery-quiz/backend/internal/session"
	"github.com/slavcho-m/recovery-quiz/backend/internal/store/memory"
)

// realHandler is the real API on the memory store.
func realHandler(t *testing.T) http.Handler {
	t.Helper()
	q, s, err := content.Load()
	if err != nil {
		t.Fatal(err)
	}
	clock := session.SystemClock{}
	svc := session.NewService(q, s, memory.New(clock), clock, session.CryptoIDs{})
	return httpapi.New(svc, slog.New(slog.NewJSONHandler(io.Discard, nil)))
}

func TestSmokePassesAgainstTheRealAPI(t *testing.T) {
	srv := httptest.NewServer(realHandler(t))
	defer srv.Close()

	var out bytes.Buffer
	if err := run(srv.Client(), srv.URL+"/", &out); err != nil {
		t.Fatalf("%v\n%s", err, out.String())
	}
	if !strings.Contains(out.String(), "answered 12 questions") {
		t.Fatalf("unexpected output:\n%s", out.String())
	}
	if strings.Contains(out.String(), "/v1/sessions/") && !strings.Contains(out.String(), "{id}") {
		t.Fatalf("the session ID must not be printed:\n%s", out.String())
	}
}

func TestSmokeNamesTheStepThatFailed(t *testing.T) {
	real := realHandler(t)
	// Break one step: completing answers 500.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/complete") {
			http.Error(w, "boom", http.StatusInternalServerError)
			return
		}
		real.ServeHTTP(w, r)
	}))
	defer srv.Close()

	err := run(srv.Client(), srv.URL, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "/complete: got status 500, want 200") {
		t.Fatalf("want a clear error naming the complete step, got %v", err)
	}
}

func TestSmokeFailsWhenTheHostIsUnhealthy(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	defer srv.Close()
	err := run(srv.Client(), srv.URL, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "GET /healthz: got status 404") {
		t.Fatalf("got %v", err)
	}
}

func TestSmokeFailsWhenTheHostIsUnreachable(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	url := srv.URL
	srv.Close()
	client := &http.Client{Timeout: time.Second}
	if err := run(client, url, io.Discard); err == nil {
		t.Fatal("want an error")
	}
}
