package httpapi

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log/slog"
	"net/http"
	"regexp"
	"time"
)

// requestInfo is what the log line needs to know about a request but only
// the handlers learn: the error code, and which session it was about. It
// travels in the request context.
type requestInfo struct {
	requestID   string
	errorCode   string
	sessionHash string
	cause       error
}

type infoKey struct{}

func infoFrom(ctx context.Context) *requestInfo {
	info, _ := ctx.Value(infoKey{}).(*requestInfo)
	return info
}

// noteError records the error code (and an internal cause, which is only
// ever logged) for the request log.
func noteError(r *http.Request, code string, cause error) {
	if info := infoFrom(r.Context()); info != nil {
		info.errorCode = code
		info.cause = cause
	}
}

// noteSession records a short hash of the session ID for the request log.
//
// The full ID is a credential (anyone holding it can read and change the
// session), so it never goes into logs. Eight hex characters of its SHA-256
// are enough to follow one session through the logs and useless for getting
// into it.
func noteSession(r *http.Request, id string) {
	if info := infoFrom(r.Context()); info != nil {
		sum := sha256.Sum256([]byte(id))
		info.sessionHash = hex.EncodeToString(sum[:])[:8]
	}
}

// requestIDPattern is what a client-supplied X-Request-Id may look like. It
// is restricted so a client cannot inject odd characters into logs and
// response headers.
var requestIDPattern = regexp.MustCompile(`^[A-Za-z0-9._-]{1,64}$`)

func newRequestID() string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "unknown"
	}
	return hex.EncodeToString(b)
}

// withRequestID keeps the client's X-Request-Id if it is valid, otherwise
// makes one, and echoes it. It also creates the per-request log info.
func withRequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-Id")
		if !requestIDPattern.MatchString(id) {
			id = newRequestID()
		}
		w.Header().Set("X-Request-Id", id)
		ctx := context.WithValue(r.Context(), infoKey{}, &requestInfo{requestID: id})
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// withSecurityHeaders sets the headers every response carries. Responses
// hold personal answers, so nothing may be cached; nosniff stops browsers
// guessing a content type.
func withSecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		next.ServeHTTP(w, r)
	})
}

// statusRecorder remembers the status code and whether anything was written.
type statusRecorder struct {
	http.ResponseWriter
	status  int
	written bool
}

func (s *statusRecorder) WriteHeader(status int) {
	if !s.written {
		s.status = status
		s.written = true
	}
	s.ResponseWriter.WriteHeader(status)
}

func (s *statusRecorder) Write(b []byte) (int, error) {
	if !s.written {
		s.WriteHeader(http.StatusOK)
	}
	return s.ResponseWriter.Write(b)
}

func (s *statusRecorder) Unwrap() http.ResponseWriter { return s.ResponseWriter }

// withLogging writes one structured line per request.
//
// What is logged is deliberately small: request ID, method, route pattern,
// status, duration, error code and the session hash. Never the path (it
// holds the session ID), the query, the body or any answer.
func withLogging(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)

		info := infoFrom(r.Context())
		attrs := []slog.Attr{
			slog.String("request_id", info.requestID),
			slog.String("method", r.Method),
			// r.Pattern, set by the mux, is the route as written in the
			// code ("GET /v1/sessions/{id}"), never the raw path.
			slog.String("route", r.Pattern),
			slog.Int("status", rec.status),
			slog.Float64("duration_ms", float64(time.Since(start).Microseconds())/1000),
		}
		if info.errorCode != "" {
			attrs = append(attrs, slog.String("error_code", info.errorCode))
		}
		if info.sessionHash != "" {
			attrs = append(attrs, slog.String("session", info.sessionHash))
		}
		level := slog.LevelInfo
		if rec.status >= 500 {
			level = slog.LevelError
			if info.cause != nil {
				// An internal cause (a store failure, a panic) helps debugging.
				// It comes from our own code, not from the request.
				attrs = append(attrs, slog.String("cause", info.cause.Error()))
			}
		}
		logger.LogAttrs(r.Context(), level, "request", attrs...)
	})
}

// withRecover turns a panic in a handler into a 500 problem instead of a
// dropped connection.
func withRecover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				e := newAPIError(http.StatusInternalServerError, codeInternalError, "something went wrong on our side")
				e.cause = panicError{v}
				writeProblem(w, r, e)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

type panicError struct{ value any }

func (p panicError) Error() string { return "panic: " + fmt.Sprint(p.value) }
