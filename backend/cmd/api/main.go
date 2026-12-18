// Command api runs the Recovery Quiz HTTP API:
//
//	ADDR=:8080 go run ./cmd/api
//
// For now sessions live in memory and are lost on restart; this is the local
// development server. ADDR is the listen address (default ":8080").
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/slavcho-m/recovery-quiz/backend/content"
	"github.com/slavcho-m/recovery-quiz/backend/internal/httpapi"
	"github.com/slavcho-m/recovery-quiz/backend/internal/session"
	"github.com/slavcho-m/recovery-quiz/backend/internal/store/memory"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	os.Exit(run(ctx, os.Getenv, os.Stdout, os.Stderr))
}

// run is main without the process exit, so it can be tested. It serves until
// ctx is cancelled, then shuts down gracefully.
func run(ctx context.Context, getenv func(string) string, stdout, stderr io.Writer) int {
	logger := slog.New(slog.NewJSONHandler(stdout, nil))

	// Load refuses an invalid definition, so a bad content file stops the
	// server here instead of failing on a user's request.
	q, s, err := content.Load()
	if err != nil {
		fmt.Fprintln(stderr, "api:", err)
		return 1
	}

	clock := session.SystemClock{}
	svc := session.NewService(q, s, memory.New(clock), clock, session.CryptoIDs{})

	addr := getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}
	server := &http.Server{
		Addr:    addr,
		Handler: httpapi.New(svc, logger),
		// Timeouts so a slow or stalled client cannot hold a connection forever.
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	serveErr := make(chan error, 1)
	go func() { serveErr <- server.ListenAndServe() }()
	logger.Info("listening", "addr", addr, "questionnaire", q.Version, "scoring", s.Version)

	select {
	case err := <-serveErr:
		fmt.Fprintln(stderr, "api:", err)
		return 1
	case <-ctx.Done():
	}

	// Give in-flight requests a few seconds to finish.
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil && !errors.Is(err, http.ErrServerClosed) {
		fmt.Fprintln(stderr, "api: shutdown:", err)
		return 1
	}
	logger.Info("stopped")
	return 0
}
