// Command api runs the Recovery Quiz HTTP API:
//
//	ADDR=:8080 go run ./cmd/api
//
// The same binary runs locally as an HTTP server and, when the AWS Lambda
// runtime starts it (AWS_LAMBDA_RUNTIME_API is set), as a Lambda function
// behind an API Gateway HTTP API.
//
//	ADDR               listen address when local (default ":8080")
//	STORE              memory (local default) or dynamodb (Lambda default)
//	TABLE_NAME         DynamoDB table, required with STORE=dynamodb
//	DYNAMODB_ENDPOINT  optional, to use DynamoDB Local
//
// With STORE=memory sessions are lost on restart.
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

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/awslabs/aws-lambda-go-api-proxy/httpadapter"

	"github.com/slavcho-m/recovery-quiz/backend/content"
	"github.com/slavcho-m/recovery-quiz/backend/internal/httpapi"
	"github.com/slavcho-m/recovery-quiz/backend/internal/session"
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

	settings, err := loadSettings(getenv)
	if err != nil {
		fmt.Fprintln(stderr, "api:", err)
		return 1
	}
	clock := session.SystemClock{}
	repo, err := newRepository(ctx, settings, clock)
	if err != nil {
		fmt.Fprintln(stderr, "api:", err)
		return 1
	}
	svc := session.NewService(q, s, repo, clock, session.CryptoIDs{})

	// One handler for both modes: the Lambda adapter only translates API
	// Gateway events to and from it. That keeps one code path, so local
	// behaviour is the deployed behaviour.
	handler := httpapi.New(svc, logger)
	if settings.lambda {
		if settings.store == storeDynamoDB {
			prime(ctx, repo, logger)
		}
		logger.Info("starting on lambda", "store", settings.store, "questionnaire", q.Version, "scoring", s.Version)
		lambda.StartWithOptions(httpadapter.NewV2(handler).ProxyWithContext, lambda.WithContext(ctx))
		return 0
	}

	addr := getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}
	server := &http.Server{
		Addr:    addr,
		Handler: handler,
		// Timeouts so a slow or stalled client cannot hold a connection forever.
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	serveErr := make(chan error, 1)
	go func() { serveErr <- server.ListenAndServe() }()
	logger.Info("listening", "addr", addr, "store", settings.store, "questionnaire", q.Version, "scoring", s.Version)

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

// primeTimeout bounds the priming call, so a slow or unreachable DynamoDB can
// never hold up a cold start by more than this.
const primeTimeout = 2 * time.Second

// prime makes one cheap DynamoDB read during Lambda's init phase, before the
// first request arrives.
//
// Why: measurements on the deployed function showed the first DynamoDB call
// of a fresh instance is the slow one (1.5 s at 128 MB, 158 ms at 1024 MB),
// because it loads credentials and opens the TLS connection, which is CPU
// work, and request-time CPU scales with memory. Init took about 90 ms at
// every memory size, so doing that work here keeps the first user request
// fast without paying for more memory on every warm call.
//
// The read asks for a session that cannot exist: "not found" is the expected,
// successful outcome. Any other error is logged and ignored: priming is an
// optimisation, and the first request will simply open the connection itself.
func prime(ctx context.Context, repo session.Repository, logger *slog.Logger) {
	ctx, cancel := context.WithTimeout(ctx, primeTimeout)
	defer cancel()
	start := time.Now()
	_, err := repo.Get(ctx, "prime-connection")
	elapsed := float64(time.Since(start).Microseconds()) / 1000
	if err != nil && !errors.Is(err, session.ErrNotFound) {
		logger.Warn("priming failed", "duration_ms", elapsed, "error", err.Error())
		return
	}
	logger.Info("primed dynamodb connection", "duration_ms", elapsed)
}
