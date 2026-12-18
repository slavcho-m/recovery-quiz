package httpapi_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/slavcho-m/recovery-quiz/backend/internal/scoring"
	"github.com/slavcho-m/recovery-quiz/backend/internal/session"
)

const unknownID = "AAAAAAAAAAAAAAAAAAAAAA" // well-formed, never issued

func TestHealth(t *testing.T) {
	h := newHarness(t)
	res := h.do("GET", "/healthz", "", nil)
	if res.Code != 200 || strings.TrimSpace(string(res.Body)) != `{"status":"ok"}` {
		t.Fatalf("%d %s", res.Code, res.Body)
	}
}

func TestStart(t *testing.T) {
	h := newHarness(t)
	res := h.do("POST", "/v1/sessions", "", nil)
	if res.Code != http.StatusCreated {
		t.Fatalf("status %d", res.Code)
	}
	st := res.state(t)
	if len(st.SessionID) != 22 || st.Version != 1 || st.Current == nil || st.Progress.Total != 12 {
		t.Fatalf("state: %+v", st)
	}
	if res.Header.Get("Idempotent-Replayed") != "" {
		t.Fatal("a fresh session is not a replay")
	}
	// The wire format never carries points.
	if strings.Contains(strings.ToLower(string(res.Body)), "ordinal") || strings.Contains(string(res.Body), "points") {
		t.Fatalf("points leaked: %s", res.Body)
	}
}

func TestSecurityHeaders(t *testing.T) {
	h := newHarness(t)
	for _, r := range []response{
		h.do("POST", "/v1/sessions", "", nil),
		h.do("GET", "/v1/sessions/"+unknownID, "", nil),
		h.do("GET", "/nowhere", "", nil),
	} {
		if r.Header.Get("Cache-Control") != "no-store" || r.Header.Get("X-Content-Type-Options") != "nosniff" || r.Header.Get("X-Request-Id") == "" {
			t.Errorf("status %d: headers %v", r.Code, r.Header)
		}
	}
	if ct := h.do("POST", "/v1/sessions", "", nil).Header.Get("Content-Type"); ct != "application/json" {
		t.Errorf("content type %q", ct)
	}
}

func TestRequestID(t *testing.T) {
	h := newHarness(t)
	if got := h.do("GET", "/healthz", "", map[string]string{"X-Request-Id": "abc-123_x.y"}).Header.Get("X-Request-Id"); got != "abc-123_x.y" {
		t.Errorf("a valid id should be echoed, got %q", got)
	}
	for _, bad := range []string{"has space", "semi;colon", strings.Repeat("a", 65)} {
		got := h.do("GET", "/healthz", "", map[string]string{"X-Request-Id": bad}).Header.Get("X-Request-Id")
		if got == bad || len(got) != 16 {
			t.Errorf("%q should be replaced by a generated id, got %q", bad, got)
		}
	}
	if a, b := h.do("GET", "/healthz", "", nil).Header.Get("X-Request-Id"), h.do("GET", "/healthz", "", nil).Header.Get("X-Request-Id"); a == b {
		t.Error("generated ids should differ")
	}
}

func TestStartIdempotencyKey(t *testing.T) {
	h := newHarness(t)
	key := map[string]string{"Idempotency-Key": "smoke-test-1"}
	first := h.do("POST", "/v1/sessions", "", key)
	second := h.do("POST", "/v1/sessions", "", key)
	if first.Code != 201 || second.Code != 201 {
		t.Fatalf("codes %d %d", first.Code, second.Code)
	}
	if second.Header.Get("Idempotent-Replayed") != "true" || first.Header.Get("Idempotent-Replayed") != "" {
		t.Fatalf("replay headers: %q %q", first.Header.Get("Idempotent-Replayed"), second.Header.Get("Idempotent-Replayed"))
	}
	if first.state(t).SessionID != second.state(t).SessionID {
		t.Fatal("a replay must return the first session")
	}
}

func TestInvalidIdempotencyKey(t *testing.T) {
	h := newHarness(t)
	for _, key := range []string{"short", "has space in it", "bad/chars!", strings.Repeat("k", 65)} {
		res := h.do("POST", "/v1/sessions", "", map[string]string{"Idempotency-Key": key})
		if res.Code != 400 || res.problem(t).Code != "invalid_idempotency_key" {
			t.Errorf("%q: %d %s", key, res.Code, res.Body)
		}
	}
}

func TestGetAndNotFound(t *testing.T) {
	h := newHarness(t)
	st := h.start()
	res := h.do("GET", "/v1/sessions/"+st.SessionID, "", nil)
	if res.Code != 200 || res.state(t).SessionID != st.SessionID {
		t.Fatalf("%d %s", res.Code, res.Body)
	}

	// A well-formed unknown ID and a malformed one look the same, so the API
	// does not reveal which ID formats are valid.
	unknown := h.do("GET", "/v1/sessions/"+unknownID, "", nil)
	for _, id := range []string{"short", "has%20space", "AAAAAAAAAAAAAAAAAAAAAAAA", "%E2%82%AC"} {
		bad := h.do("GET", "/v1/sessions/"+id, "", nil)
		if bad.Code != 404 || bad.problem(t) != unknown.problem(t) {
			t.Errorf("%q: %d %s", id, bad.Code, bad.Body)
		}
	}
	if unknown.Code != 404 || unknown.problem(t).Code != "session_not_found" {
		t.Fatalf("unknown: %d %s", unknown.Code, unknown.Body)
	}
	// Every route treats a bad ID the same way.
	for _, c := range [][2]string{{"PUT", "/v1/sessions/nope/answers/x"}, {"POST", "/v1/sessions/nope/complete"}, {"GET", "/v1/sessions/nope/result"}} {
		body := ""
		if c[0] != "GET" {
			body = `{}`
		}
		if res := h.do(c[0], c[1], body, nil); res.Code != 404 || res.problem(t).Code != "session_not_found" {
			t.Errorf("%v: %d %s", c, res.Code, res.Body)
		}
	}
}

func TestExpired(t *testing.T) {
	h := newHarness(t)
	st := h.start()
	h.clock.Advance(session.Lifetime)
	res := h.do("GET", "/v1/sessions/"+st.SessionID, "", nil)
	if res.Code != 410 || res.problem(t).Code != "session_expired" {
		t.Fatalf("%d %s", res.Code, res.Body)
	}
}

func TestAnswerProblems(t *testing.T) {
	h := newHarness(t)
	st := h.start()
	id := st.SessionID
	tests := []struct {
		name       string
		linkID     string
		body       string
		wantStatus int
		wantCode   string
	}{
		{"unknown question", "nope", answerBody("x", 1), 404, "unknown_question"},
		{"unknown option", "sleep_duration", answerBody("forever", 1), 422, "invalid_answer"},
		{"integer for a choice", "sleep_duration", `{"answer":{"integer":3},"expectedVersion":1}`, 422, "invalid_answer"},
		{"code and integer", "sleep_duration", `{"answer":{"code":"under_6","integer":3},"expectedVersion":1}`, 422, "invalid_answer"},
		{"empty answer", "sleep_duration", `{"answer":{},"expectedVersion":1}`, 422, "invalid_answer"},
		{"question not enabled", "stress_support", answerBody("yes_easily", 1), 422, "question_not_enabled"},
		{"answer missing", "sleep_duration", `{"expectedVersion":1}`, 400, "invalid_request"},
		{"answer null", "sleep_duration", `{"answer":null,"expectedVersion":1}`, 400, "invalid_request"},
		{"version missing", "sleep_duration", `{"answer":{"code":"under_6"}}`, 400, "invalid_request"},
		{"unknown field", "sleep_duration", `{"answer":{"code":"under_6"},"expectedVersion":1,"extra":true}`, 400, "invalid_request"},
		{"unknown field in answer", "sleep_duration", `{"answer":{"code":"under_6","points":4},"expectedVersion":1}`, 400, "invalid_request"},
		{"not json", "sleep_duration", `{"answer":`, 400, "invalid_request"},
		{"wrong type", "sleep_duration", `{"answer":{"integer":"three"},"expectedVersion":1}`, 400, "invalid_request"},
		{"fractional version", "sleep_duration", `{"answer":{"code":"under_6"},"expectedVersion":1.5}`, 400, "invalid_request"},
		{"two objects", "sleep_duration", answerBody("under_6", 1) + `{}`, 400, "invalid_request"},
		{"body too large", "sleep_duration", `{"answer":{"code":"` + strings.Repeat("a", 9000) + `"},"expectedVersion":1}`, 413, "payload_too_large"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := h.put(id, tt.linkID, tt.body)
			if res.Code != tt.wantStatus || res.problem(t).Code != tt.wantCode {
				t.Fatalf("want %d %s, got %d %s", tt.wantStatus, tt.wantCode, res.Code, res.Body)
			}
			if p := res.problem(t); p.Type != "https://quiz.mickovski.com/problems/"+tt.wantCode || p.Status != tt.wantStatus || p.Title == "" || p.Detail == "" {
				t.Fatalf("problem document: %+v", p)
			}
		})
	}

	t.Run("empty body", func(t *testing.T) {
		if res := h.put(id, "sleep_duration", ""); res.Code != 415 {
			// No body also means no content type here, which is checked first.
			t.Fatalf("%d %s", res.Code, res.Body)
		}
		res := h.do("PUT", "/v1/sessions/"+id+"/answers/sleep_duration", "", map[string]string{"Content-Type": "application/json"})
		if res.Code != 400 || res.problem(t).Code != "invalid_request" {
			t.Fatalf("%d %s", res.Code, res.Body)
		}
	})
	t.Run("wrong content type", func(t *testing.T) {
		for _, ct := range []string{"text/plain", "application/xml", "", "not a type"} {
			res := h.do("PUT", "/v1/sessions/"+id+"/answers/sleep_duration", answerBody("under_6", 1), map[string]string{"Content-Type": ct})
			if res.Code != 415 || res.problem(t).Code != "unsupported_media_type" {
				t.Errorf("%q: %d %s", ct, res.Code, res.Body)
			}
		}
		// A charset parameter is fine.
		res := h.do("PUT", "/v1/sessions/"+id+"/answers/sleep_duration", answerBody("under_6", 1), map[string]string{"Content-Type": "application/json; charset=utf-8"})
		if res.Code != 200 {
			t.Errorf("charset: %d %s", res.Code, res.Body)
		}
	})

	if after := h.do("GET", "/v1/sessions/"+id, "", nil).state(t); after.Version != 2 {
		t.Fatalf("only the one good answer should have been written, version %d", after.Version)
	}
}

func TestAnswerSameValueTwiceKeepsTheVersion(t *testing.T) {
	h := newHarness(t)
	st := h.start()
	first := h.put(st.SessionID, "sleep_duration", answerBody("7_to_9", 1))
	if first.Code != 200 || first.state(t).Version != 2 {
		t.Fatalf("%d %s", first.Code, first.Body)
	}
	again := h.put(st.SessionID, "sleep_duration", answerBody("7_to_9", 2))
	if again.Code != 200 || again.state(t).Version != 2 {
		t.Fatalf("%d %s", again.Code, again.Body)
	}
}

func TestVersionConflictCarriesTheState(t *testing.T) {
	h := newHarness(t)
	st := h.start()
	h.put(st.SessionID, "sleep_duration", answerBody("7_to_9", 1))

	res := h.put(st.SessionID, "sleep_duration", answerBody("under_6", 1))
	p := res.problem(t)
	if res.Code != 409 || p.Code != "version_conflict" || p.State == nil {
		t.Fatalf("%d %s", res.Code, res.Body)
	}
	if p.State.Version != 2 || p.State.SessionID != st.SessionID || p.State.Progress.Answered != 1 {
		t.Fatalf("state in the conflict: %+v", p.State)
	}

	res = h.do("POST", "/v1/sessions/"+st.SessionID+"/complete", `{"expectedVersion":1}`, nil)
	if res.Code != 409 || res.problem(t).Code != "version_conflict" || res.problem(t).State == nil {
		t.Fatalf("complete conflict: %d %s", res.Code, res.Body)
	}
}

func TestCompleteAndResult(t *testing.T) {
	h := newHarness(t)
	st := h.start()
	id := st.SessionID

	res := h.do("GET", "/v1/sessions/"+id+"/result", "", nil)
	if res.Code != 409 || res.problem(t).Code != "session_incomplete" {
		t.Fatalf("result too early: %d %s", res.Code, res.Body)
	}
	res = h.do("POST", "/v1/sessions/"+id+"/complete", `{"expectedVersion":1}`, nil)
	if res.Code != 409 || res.problem(t).Code != "session_incomplete" {
		t.Fatalf("complete too early: %d %s", res.Code, res.Body)
	}
	for _, body := range []string{`{}`, `{"expectedVersion":1,"x":1}`} {
		if res := h.do("POST", "/v1/sessions/"+id+"/complete", body, nil); res.Code != 400 {
			t.Errorf("%s: %d %s", body, res.Code, res.Body)
		}
	}
	if res := h.do("POST", "/v1/sessions/"+id+"/complete", `{"expectedVersion":1}`, map[string]string{"Content-Type": "text/plain"}); res.Code != 415 {
		t.Errorf("content type: %d", res.Code)
	}

	st = h.finish(st, 0)
	done := h.do("POST", "/v1/sessions/"+id+"/complete", `{"expectedVersion":13}`, nil)
	if done.Code != 200 {
		t.Fatalf("complete: %d %s", done.Code, done.Body)
	}
	var result scoring.Result
	if err := json.Unmarshal(done.Body, &result); err != nil || len(result.Domains) != 4 || result.Band == "" {
		t.Fatalf("result: %v %+v", err, result)
	}
	// Completing again, and reading the result, give the same bytes.
	again := h.do("POST", "/v1/sessions/"+id+"/complete", `{"expectedVersion":13}`, nil)
	got := h.do("GET", "/v1/sessions/"+id+"/result", "", nil)
	if again.Code != 200 || got.Code != 200 || string(again.Body) != string(done.Body) || string(got.Body) != string(done.Body) {
		t.Fatalf("the frozen result should be identical:\n%s\n%s\n%s", done.Body, again.Body, got.Body)
	}

	res = h.put(id, "sleep_duration", answerBody("7_to_9", 14))
	if res.Code != 409 || res.problem(t).Code != "session_completed" {
		t.Fatalf("answer after complete: %d %s", res.Code, res.Body)
	}
	if final := h.do("GET", "/v1/sessions/"+id, "", nil).state(t); final.Status != "completed" || final.Current != nil {
		t.Fatalf("final state: %+v", final)
	}
}

func TestUnknownAddressAndMethods(t *testing.T) {
	h := newHarness(t)
	st := h.start()
	for _, path := range []string{"/", "/nowhere", "/v1", "/v1/sessions/" + st.SessionID + "/nope", "/v1/sessions/" + st.SessionID + "/answers"} {
		res := h.do("GET", path, "", nil)
		if res.Code != 404 || res.problem(t).Code != "not_found" {
			t.Errorf("%s: %d %s", path, res.Code, res.Body)
		}
	}
	tests := []struct{ method, path, allow string }{
		{"DELETE", "/v1/sessions", "POST"},
		{"GET", "/v1/sessions", "POST"},
		{"POST", "/v1/sessions/" + st.SessionID, "GET"},
		{"GET", "/v1/sessions/" + st.SessionID + "/complete", "POST"},
		{"POST", "/v1/sessions/" + st.SessionID + "/result", "GET"},
		{"POST", "/v1/sessions/" + st.SessionID + "/answers/sleep_duration", "PUT"},
		{"POST", "/healthz", "GET"},
	}
	for _, tt := range tests {
		res := h.do(tt.method, tt.path, "", nil)
		if res.Code != 405 || res.problem(t).Code != "method_not_allowed" || res.Header.Get("Allow") != tt.allow {
			t.Errorf("%s %s: %d allow=%q %s", tt.method, tt.path, res.Code, res.Header.Get("Allow"), res.Body)
		}
	}
}

// failingRepo makes the store misbehave, to test the 500 path.
type failingRepo struct {
	session.Repository
	panics bool
}

func (f failingRepo) Get(ctx context.Context, id string) (session.Session, error) {
	if f.panics {
		panic("secret internal detail")
	}
	return session.Session{}, errors.New("secret internal detail: connection refused")
}

func TestInternalErrorsLeakNothing(t *testing.T) {
	for _, panics := range []bool{false, true} {
		h := newHarnessWith(t, func(r session.Repository) session.Repository { return failingRepo{Repository: r, panics: panics} })
		res := h.do("GET", "/v1/sessions/"+unknownID, "", nil)
		if res.Code != 500 || res.problem(t).Code != "internal_error" {
			t.Fatalf("panics=%v: %d %s", panics, res.Code, res.Body)
		}
		if strings.Contains(string(res.Body), "secret") {
			t.Fatalf("internal detail leaked to the client: %s", res.Body)
		}
		// The cause is for the operator: it is in the log, at error level.
		logs := h.logs.String()
		if !strings.Contains(logs, `"level":"ERROR"`) || !strings.Contains(logs, "secret internal detail") || !strings.Contains(logs, `"error_code":"internal_error"`) {
			t.Fatalf("panics=%v: the cause should be logged: %s", panics, logs)
		}
	}
}
