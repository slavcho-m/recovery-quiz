package httpapi_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/slavcho-m/recovery-quiz/backend/internal/scoring"
	"github.com/slavcho-m/recovery-quiz/backend/internal/session"
)

func linkIDs(st session.State) []string {
	ids := []string{}
	for _, step := range st.Steps {
		ids = append(ids, step.LinkID)
	}
	return ids
}

func TestHappyPathThroughTheAPI(t *testing.T) {
	h := newHarness(t)
	st := h.start()
	id := st.SessionID

	// Answer all 12 questions by following Current.
	for i := 0; i < 12; i++ {
		if st.Current == nil {
			t.Fatalf("quiz ended after %d questions", i)
		}
		if st.Progress.Answered != i || len(st.Steps) != i+1 {
			t.Fatalf("question %d: progress %+v, %d steps", i+1, st.Progress, len(st.Steps))
		}
		if last := st.Steps[len(st.Steps)-1]; last.LinkID != *st.Current || last.Answer != nil {
			t.Fatalf("the last step should be the unanswered current question: %+v", last)
		}
		st = h.answerCurrent(st, i%3)
	}
	if st.Current != nil || st.Progress.Answered != 12 || len(st.Steps) != 12 {
		t.Fatalf("after 12 answers: %+v current=%v", st.Progress, st.Current)
	}

	res := h.do("POST", "/v1/sessions/"+id+"/complete", `{"expectedVersion":13}`, nil)
	if res.Code != http.StatusOK {
		t.Fatalf("complete: %d %s", res.Code, res.Body)
	}
	var result scoring.Result
	if err := json.Unmarshal(res.Body, &result); err != nil {
		t.Fatal(err)
	}
	if result.QuestionnaireVersion != "1.0.0" || len(result.Domains) != 4 || len(result.Breakdown) != 12 || len(result.Suggestions) == 0 {
		t.Fatalf("result: %+v", result)
	}
	if got := h.do("GET", "/v1/sessions/"+id+"/result", "", nil); got.Code != 200 || string(got.Body) != string(res.Body) {
		t.Fatalf("GET result differs from the complete response: %d", got.Code)
	}
}

func TestBackEditChangesThePathAndPrunes(t *testing.T) {
	h := newHarness(t)
	st := h.finish(h.start(), 0)
	before := linkIDs(st)
	if len(before) != 12 {
		t.Fatalf("setup: %d steps", len(before))
	}

	// Back to question 1: a better night of sleep switches two sleep
	// follow-ups off. Their answers go, and the new path asks others.
	res := h.put(st.SessionID, "sleep_duration", answerBody("7_to_9", st.Version))
	if res.Code != 200 {
		t.Fatalf("%d %s", res.Code, res.Body)
	}
	edited := res.state(t)
	if edited.Progress.Answered != 10 || edited.Current == nil || len(edited.Steps) != 11 {
		t.Fatalf("after the edit: %+v current=%v steps=%d", edited.Progress, edited.Current, len(edited.Steps))
	}
	kept := map[string]bool{}
	for _, step := range edited.Steps {
		if step.Answer != nil {
			kept[step.LinkID] = true
		}
	}
	pruned := 0
	for _, id := range before {
		if !kept[id] {
			pruned++
		}
	}
	// The current question is new (not in the old path or not answered yet).
	if pruned != 2 {
		t.Fatalf("want 2 answers pruned, got %d", pruned)
	}
	if edited.Steps[0].Answer == nil || *edited.Steps[0].Answer.Code != "7_to_9" {
		t.Fatalf("the edited answer should be stored: %+v", edited.Steps[0])
	}

	// The quiz can be finished again, and then it completes.
	again := h.finish(edited, 0)
	if again.Progress.Answered != 12 {
		t.Fatalf("progress: %+v", again.Progress)
	}
	if res := h.do("POST", "/v1/sessions/"+st.SessionID+"/complete", `{"expectedVersion":`+itoa(again.Version)+`}`, nil); res.Code != 200 {
		t.Fatalf("complete: %d %s", res.Code, res.Body)
	}
}

func itoa(n int) string {
	b, _ := json.Marshal(n)
	return string(b)
}

// TestLogsHoldNoPersonalData runs a whole quiz and then reads the log.
// Answers and session IDs are the private data of this service, and an ID is
// a credential, so none of them may ever reach a log line.
func TestLogsHoldNoPersonalData(t *testing.T) {
	h := newHarness(t)
	st := h.start()
	id := st.SessionID
	st = h.finish(st, 1)
	h.put(id, "sleep_duration", answerBody("under_6", 1)) // a version conflict
	h.do("POST", "/v1/sessions/"+id+"/complete", itoaBody(st.Version), nil)
	h.do("GET", "/v1/sessions/"+id+"/result", "", nil)
	h.do("GET", "/v1/sessions/"+id+"/fhir", "", nil)
	h.do("GET", "/v1/sessions/"+id+"/nope", "", nil)

	logs := h.logs.String()
	if logs == "" {
		t.Fatal("nothing was logged")
	}
	if strings.Contains(logs, id) {
		t.Fatal("the full session ID is in the log")
	}
	for _, item := range h.q.Items {
		for _, option := range item.AnswerOptions {
			// Short displays such as "1" would match any number in a line.
			shortDisplay := len(option.Display) < 4
			if strings.Contains(logs, `"`+option.Code+`"`) || (!shortDisplay && strings.Contains(logs, option.Display)) {
				t.Fatalf("an answer (%q / %q) is in the log", option.Code, option.Display)
			}
		}
	}

	// And what it should contain is there, once per request.
	wantHash := sha256.Sum256([]byte(id))
	hash := hex.EncodeToString(wantHash[:])[:8]
	lines := strings.Split(strings.TrimSpace(logs), "\n")
	routes := map[string]bool{}
	sawHash := false
	for _, line := range lines {
		var entry map[string]any
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			t.Fatalf("log line is not JSON: %s", line)
		}
		for _, key := range []string{"request_id", "method", "route", "status", "duration_ms"} {
			if _, ok := entry[key]; !ok {
				t.Fatalf("log line lacks %s: %s", key, line)
			}
		}
		routes[entry["route"].(string)] = true
		if entry["session"] == hash {
			sawHash = true
		}
	}
	for _, route := range []string{"POST /v1/sessions", "PUT /v1/sessions/{id}/answers/{linkId}", "POST /v1/sessions/{id}/complete", "GET /v1/sessions/{id}/result", "GET /v1/sessions/{id}/fhir"} {
		if !routes[route] {
			t.Errorf("route pattern %q not logged; got %v", route, routes)
		}
	}
	if !sawHash {
		t.Error("the session hash (first 8 hex of SHA-256) is not logged")
	}
	if !strings.Contains(logs, `"error_code":"version_conflict"`) {
		t.Error("the error code of the conflict is not logged")
	}
}

func itoaBody(version int) string { return `{"expectedVersion":` + itoa(version) + `}` }

func TestRetryOfALostAnswerResponseThroughTheAPI(t *testing.T) {
	h := newHarness(t)
	st := h.start()
	step := st.Steps[0]
	body := answerBody(step.Options[0].Code, st.Version)

	first := h.put(st.SessionID, step.LinkID, body)
	if first.Code != http.StatusOK {
		t.Fatalf("first: %d %s", first.Code, first.Body)
	}
	// The same request again, as a client does when the response was lost.
	retry := h.put(st.SessionID, step.LinkID, body)
	if retry.Code != http.StatusOK || string(retry.Body) != string(first.Body) {
		t.Fatalf("retry: %d %s", retry.Code, retry.Body)
	}
	// Another answer with the stale version is still a conflict.
	other := h.put(st.SessionID, step.LinkID, answerBody(step.Options[1].Code, st.Version))
	if other.Code != http.StatusConflict || other.problem(t).Code != "version_conflict" {
		t.Fatalf("different answer on a stale version: %d %s", other.Code, other.Body)
	}
}

func TestQuestionnaireIsServedAsFHIR(t *testing.T) {
	h := newHarness(t)
	res := h.do("GET", "/v1/questionnaire", "", nil)
	if res.Code != http.StatusOK || res.Header.Get("Content-Type") != "application/fhir+json" {
		t.Fatalf("%d %q", res.Code, res.Header.Get("Content-Type"))
	}
	var q struct {
		ResourceType string `json:"resourceType"`
		Version      string `json:"version"`
		Item         []struct {
			LinkID string `json:"linkId"`
		} `json:"item"`
	}
	if err := json.Unmarshal(res.Body, &q); err != nil {
		t.Fatal(err)
	}
	if q.ResourceType != "Questionnaire" || q.Version != "1.0.0" || len(q.Item) != len(h.q.Items) {
		t.Fatalf("%+v", q)
	}
	if post := h.do("POST", "/v1/questionnaire", "", nil); post.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST: %d", post.Code)
	}
}

func TestFHIRResponseDownload(t *testing.T) {
	h := newHarness(t)
	st := h.start()
	id := st.SessionID

	if res := h.do("GET", "/v1/sessions/"+id+"/fhir", "", nil); res.Code != http.StatusConflict || res.problem(t).Code != "session_incomplete" {
		t.Fatalf("fhir too early: %d %s", res.Code, res.Body)
	}
	if res := h.do("GET", "/v1/sessions/nope/fhir", "", nil); res.Code != http.StatusNotFound {
		t.Fatalf("unknown id: %d", res.Code)
	}

	st = h.finish(st, 0)
	h.do("POST", "/v1/sessions/"+id+"/complete", itoaBody(st.Version), nil)
	res := h.do("GET", "/v1/sessions/"+id+"/fhir", "", nil)
	if res.Code != http.StatusOK || res.Header.Get("Content-Type") != "application/fhir+json" {
		t.Fatalf("%d %q", res.Code, res.Header.Get("Content-Type"))
	}
	if cd := res.Header.Get("Content-Disposition"); cd != `attachment; filename="recovery-quiz-response.json"` {
		t.Fatalf("content disposition %q", cd)
	}
	var r struct {
		ResourceType string `json:"resourceType"`
		Status       string `json:"status"`
		Item         []any  `json:"item"`
	}
	if err := json.Unmarshal(res.Body, &r); err != nil || r.ResourceType != "QuestionnaireResponse" || r.Status != "completed" || len(r.Item) != 12 {
		t.Fatalf("%v %+v", err, r)
	}
	if post := h.do("POST", "/v1/sessions/"+id+"/fhir", "", nil); post.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST: %d", post.Code)
	}
}
