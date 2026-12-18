package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers"
	"github.com/getkin/kin-openapi/routers/gorillamux"

	"github.com/slavcho-m/recovery-quiz/backend/content"
	"github.com/slavcho-m/recovery-quiz/backend/internal/httpapi"
	"github.com/slavcho-m/recovery-quiz/backend/internal/questionnaire"
	"github.com/slavcho-m/recovery-quiz/backend/internal/session"
	"github.com/slavcho-m/recovery-quiz/backend/internal/store/memory"
)

const specPath = "../../../api/openapi.yaml"

type fakeClock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *fakeClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

// syncBuffer is a log sink that is safe to write from handlers and read from
// the test.
type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

// harness runs the real handler on a real Service and memory store, and
// checks every response against api/openapi.yaml.
type harness struct {
	t       *testing.T
	handler http.Handler
	clock   *fakeClock
	logs    *syncBuffer
	q       questionnaire.Questionnaire
	spec    *openapi3.T
	router  routers.Router
}

func newHarness(t *testing.T) *harness {
	return newHarnessWith(t, nil)
}

// newHarnessWith lets a test wrap the repository (to make it fail).
func newHarnessWith(t *testing.T, wrap func(session.Repository) session.Repository) *harness {
	t.Helper()
	q, s, err := content.Load()
	if err != nil {
		t.Fatal(err)
	}
	clock := &fakeClock{now: time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)}
	var repo session.Repository = memory.New(clock)
	if wrap != nil {
		repo = wrap(repo)
	}
	svc := session.NewService(q, s, repo, clock, session.CryptoIDs{})
	logs := &syncBuffer{}
	handler := httpapi.New(svc, slog.New(slog.NewJSONHandler(logs, nil)))

	spec, err := openapi3.NewLoader().LoadFromFile(specPath)
	if err != nil {
		t.Fatalf("load spec: %v", err)
	}
	if err := spec.Validate(context.Background()); err != nil {
		t.Fatalf("the spec itself is invalid: %v", err)
	}
	router, err := gorillamux.NewRouter(spec)
	if err != nil {
		t.Fatal(err)
	}
	return &harness{t: t, handler: handler, clock: clock, logs: logs, q: q, spec: spec, router: router}
}

type response struct {
	Code   int
	Header http.Header
	Body   []byte
}

// problem decodes the body as a problem document.
func (r response) problem(t *testing.T) httpapi.Problem {
	t.Helper()
	var p httpapi.Problem
	if err := json.Unmarshal(r.Body, &p); err != nil {
		t.Fatalf("body is not a problem: %v\n%s", err, r.Body)
	}
	return p
}

func (r response) state(t *testing.T) session.State {
	t.Helper()
	var s session.State
	if err := json.Unmarshal(r.Body, &s); err != nil {
		t.Fatalf("body is not a state: %v\n%s", err, r.Body)
	}
	return s
}

// do sends a request. A body is sent as JSON unless headers say otherwise.
//
// Contract test: every response that passes through here, whatever test
// produced it, is validated against api/openapi.yaml (status, content type
// and body), and the test fails on any mismatch. That is what keeps the spec
// the clients generate their types from from drifting away from the code.
func (h *harness) do(method, path, body string, headers map[string]string) response {
	h.t.Helper()
	req := httptest.NewRequest(method, "http://localhost:8080"+path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range headers {
		if v == "" {
			req.Header.Del(k)
		} else {
			req.Header.Set(k, v)
		}
	}
	rec := httptest.NewRecorder()
	h.handler.ServeHTTP(rec, req)
	res := response{Code: rec.Code, Header: rec.Header(), Body: rec.Body.Bytes()}
	h.checkContract(method, path, res)
	return res
}

func (h *harness) checkContract(method, path string, res response) {
	h.t.Helper()
	probe := httptest.NewRequest(method, "http://localhost:8080"+path, nil)
	route, params, err := h.router.FindRoute(probe)
	if err != nil {
		// The spec has no path for this request (an unknown address or a
		// method it does not list), so all it can say is that the answer is
		// a problem document.
		if res.Code != http.StatusNotFound && res.Code != http.StatusMethodNotAllowed {
			h.t.Fatalf("%s %s: not in the spec but answered %d", method, path, res.Code)
		}
		h.checkProblemBody(res)
		return
	}
	input := &openapi3filter.ResponseValidationInput{
		RequestValidationInput: &openapi3filter.RequestValidationInput{Request: probe, PathParams: params, Route: route},
		Status:                 res.Code,
		Header:                 res.Header,
		Body:                   io.NopCloser(bytes.NewReader(res.Body)),
		Options:                &openapi3filter.Options{IncludeResponseStatus: true},
	}
	if err := openapi3filter.ValidateResponse(context.Background(), input); err != nil {
		h.t.Fatalf("%s %s -> %d does not match api/openapi.yaml: %v\n%s", method, path, res.Code, err, res.Body)
	}
}

func (h *harness) checkProblemBody(res response) {
	h.t.Helper()
	if ct := res.Header.Get("Content-Type"); ct != "application/problem+json" {
		h.t.Fatalf("content type %q, want application/problem+json", ct)
	}
	var v any
	if err := json.Unmarshal(res.Body, &v); err != nil {
		h.t.Fatalf("body is not JSON: %v", err)
	}
	if err := h.spec.Components.Schemas["Problem"].Value.VisitJSON(v); err != nil {
		h.t.Fatalf("body does not match the Problem schema: %v\n%s", err, res.Body)
	}
}

// start creates a session and returns its state.
func (h *harness) start() session.State {
	h.t.Helper()
	res := h.do("POST", "/v1/sessions", "", nil)
	if res.Code != http.StatusCreated {
		h.t.Fatalf("start: %d %s", res.Code, res.Body)
	}
	return res.state(h.t)
}

func answerBody(code string, version int) string {
	return fmt.Sprintf(`{"answer":{"code":%q},"expectedVersion":%d}`, code, version)
}

func (h *harness) put(id, linkID, body string) response {
	h.t.Helper()
	return h.do("PUT", "/v1/sessions/"+id+"/answers/"+linkID, body, nil)
}

// answerCurrent answers the current question with option number pick.
func (h *harness) answerCurrent(st session.State, pick int) session.State {
	h.t.Helper()
	for _, step := range st.Steps {
		if step.LinkID == *st.Current {
			res := h.put(st.SessionID, step.LinkID, answerBody(step.Options[pick].Code, st.Version))
			if res.Code != http.StatusOK {
				h.t.Fatalf("answer %s: %d %s", step.LinkID, res.Code, res.Body)
			}
			return res.state(h.t)
		}
	}
	h.t.Fatalf("current %s is not among the steps", *st.Current)
	return st
}

// finish answers every remaining question with option number pick.
func (h *harness) finish(st session.State, pick int) session.State {
	h.t.Helper()
	for st.Current != nil {
		st = h.answerCurrent(st, pick)
	}
	return st
}
