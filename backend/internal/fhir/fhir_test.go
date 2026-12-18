package fhir_test

import (
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/slavcho-m/recovery-quiz/backend/content"
	"github.com/slavcho-m/recovery-quiz/backend/internal/fhir"
	"github.com/slavcho-m/recovery-quiz/backend/internal/questionnaire"
	"github.com/slavcho-m/recovery-quiz/backend/internal/session"
)

// update regenerates the golden files: go test ./internal/fhir -update
var update = flag.Bool("update", false, "rewrite the golden files in testdata")

// persona answers every question the flow asks with its second option, so
// the path (and which follow-ups appear) is fixed and the golden file stable.
func persona(t *testing.T, q questionnaire.Questionnaire) session.Session {
	t.Helper()
	answers := map[string]questionnaire.Answer{}
	for {
		id, done := questionnaire.Next(q, answers)
		if done {
			break
		}
		item, _ := q.Item(id)
		a := questionnaire.Answer{}
		if item.Type == questionnaire.TypeInteger {
			n := *item.MinValue
			a.Integer = &n
		} else {
			c := item.AnswerOptions[1].Code
			a.Code = &c
		}
		var err error
		if answers, err = questionnaire.Apply(q, answers, id, a); err != nil {
			t.Fatal(err)
		}
	}
	start := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	done := start.Add(4 * time.Minute)
	return session.Session{
		ID: "AAAAAAAAAAAAAAAAAAAAAA", QuestionnaireURL: q.URL, QuestionnaireVersion: q.Version, ScoringVersion: "1.0.0",
		Status: session.StatusCompleted, Answers: answers, Version: 13,
		CreatedAt: start, UpdatedAt: done, CompletedAt: &done, ExpiresAt: done.Add(session.Lifetime),
	}
}

func golden(t *testing.T, name string, v any) {
	t.Helper()
	got, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	got = append(got, '\n')
	path := filepath.Join("testdata", name)
	if *update {
		if err := os.WriteFile(path, got, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("%v (run with -update to create it)", err)
	}
	if string(got) != string(want) {
		t.Fatalf("%s differs from the golden file; run with -update if the change is intended\n%s", name, got)
	}
}

func TestGoldenQuestionnaire(t *testing.T) {
	q, _, err := content.Load()
	if err != nil {
		t.Fatal(err)
	}
	golden(t, "questionnaire.golden.json", fhir.Questionnaire(q))
}

func TestGoldenQuestionnaireResponse(t *testing.T) {
	q, _, err := content.Load()
	if err != nil {
		t.Fatal(err)
	}
	golden(t, "response.golden.json", fhir.QuestionnaireResponse(q, persona(t, q)))
}

func TestResponseMatchesTheQuestionnaire(t *testing.T) {
	q, _, err := content.Load()
	if err != nil {
		t.Fatal(err)
	}
	fq := fhir.Questionnaire(q)
	resp := fhir.QuestionnaireResponse(q, persona(t, q))

	if want := fq.URL + "|" + fq.Version; resp.Questionnaire != want {
		t.Fatalf("questionnaire %q, want %q", resp.Questionnaire, want)
	}
	if resp.Status != "completed" || resp.Authored != "2026-12-01T10:04:00Z" {
		t.Fatalf("status %q authored %q", resp.Status, resp.Authored)
	}
	if len(resp.Item) != q.PathBounds.Max {
		t.Fatalf("%d items, want %d", len(resp.Item), q.PathBounds.Max)
	}
	byID := map[string]fhir.QuestionnaireItem{}
	for _, item := range fq.Item {
		byID[item.LinkID] = item
	}
	for _, ri := range resp.Item {
		item, ok := byID[ri.LinkID]
		if !ok {
			t.Fatalf("response item %q is not in the questionnaire", ri.LinkID)
		}
		if len(ri.Answer) != 1 {
			t.Fatalf("%s: %d answers", ri.LinkID, len(ri.Answer))
		}
		coding := ri.Answer[0].ValueCoding
		if coding == nil {
			continue
		}
		found := false
		for _, option := range item.AnswerOption {
			if option.ValueCoding.Code == coding.Code && option.ValueCoding.System == coding.System {
				found = true
			}
		}
		if !found {
			t.Fatalf("%s: answer %q is not one of the options", ri.LinkID, coding.Code)
		}
	}
}

func TestPrunedAnswersNeverAppear(t *testing.T) {
	q, _, err := content.Load()
	if err != nil {
		t.Fatal(err)
	}
	s := persona(t, q)
	// An answer to a question that is not on the plan (left behind by a
	// hand-edited record) must not be exported.
	c := q.Items[0].AnswerOptions[0].Code
	for _, item := range q.Items {
		if _, planned := s.Answers[item.LinkID]; !planned {
			s.Answers[item.LinkID] = questionnaire.Answer{Code: &c}
			break
		}
	}
	if got := len(fhir.QuestionnaireResponse(q, s).Item); got != q.PathBounds.Max {
		t.Fatalf("%d items, want %d", got, q.PathBounds.Max)
	}
}

func TestInProgressResponse(t *testing.T) {
	q, _, _ := content.Load()
	s := persona(t, q)
	s.Status, s.CompletedAt = session.StatusInProgress, nil
	resp := fhir.QuestionnaireResponse(q, s)
	if resp.Status != "in-progress" || resp.Authored != s.UpdatedAt.UTC().Format(time.RFC3339) {
		t.Fatalf("%+v", resp)
	}
}

// FHIR requires response items in questionnaire order. The plan order differs
// (the flow is per domain), so this guards the mapper from using it.
func TestResponseItemsFollowTheQuestionnaireOrder(t *testing.T) {
	q, _, err := content.Load()
	if err != nil {
		t.Fatal(err)
	}
	position := map[string]int{}
	for i, item := range fhir.Questionnaire(q).Item {
		position[item.LinkID] = i
	}
	last := -1
	for _, ri := range fhir.QuestionnaireResponse(q, persona(t, q)).Item {
		if position[ri.LinkID] <= last {
			t.Fatalf("%s is out of questionnaire order", ri.LinkID)
		}
		last = position[ri.LinkID]
	}
}
