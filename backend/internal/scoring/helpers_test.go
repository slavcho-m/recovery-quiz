package scoring_test

import (
	"os"
	"testing"

	"github.com/slavcho-m/recovery-quiz/backend/internal/questionnaire"
	"github.com/slavcho-m/recovery-quiz/backend/internal/scoring"
)

// load returns fresh copies of the fixture questionnaire and scoring config.
// The questionnaire fixture lives with its own package; the scoring fixture
// is written for it.
func load(t testing.TB) (questionnaire.Questionnaire, scoring.Scoring) {
	t.Helper()
	qData, err := os.ReadFile("../questionnaire/testdata/fixture.questionnaire.json")
	if err != nil {
		t.Fatal(err)
	}
	q, err := questionnaire.Parse(qData)
	if err != nil {
		t.Fatal(err)
	}
	sData, err := os.ReadFile("testdata/fixture.scoring.json")
	if err != nil {
		t.Fatal(err)
	}
	s, err := scoring.Parse(sData)
	if err != nil {
		t.Fatal(err)
	}
	return q, s
}

func ip(n int) *int       { return &n }
func sp(s string) *string { return &s }

func code(s string) questionnaire.Answer { return questionnaire.Answer{Code: &s} }
func num(n int) questionnaire.Answer     { return questionnaire.Answer{Integer: &n} }

// bestBase answers every base question with the best option.
func bestBase() map[string]questionnaire.Answer {
	return map[string]questionnaire.Answer{
		"sleep_quality":    code("good"),
		"sleep_regularity": code("regular"),
		"training_load":    code("light"),
		"energy":           code("high"),
		"mood":             code("good"),
		"stress_level":     code("low"),
	}
}

// with returns a copy of base with the extra answers added or replaced.
func with(base, extra map[string]questionnaire.Answer) map[string]questionnaire.Answer {
	out := map[string]questionnaire.Answer{}
	for k, v := range base {
		out[k] = v
	}
	for k, v := range extra {
		out[k] = v
	}
	return out
}

// answerThrough feeds answers to the flow the way a client would: ask Next,
// answer it from the given set, repeat until done. It fails if the set has no
// answer for a question the flow asks.
func answerThrough(t testing.TB, q questionnaire.Questionnaire, given map[string]questionnaire.Answer) map[string]questionnaire.Answer {
	t.Helper()
	answers := map[string]questionnaire.Answer{}
	for {
		id, done := questionnaire.Next(q, answers)
		if done {
			return answers
		}
		a, ok := given[id]
		if !ok {
			t.Fatalf("the flow asked %q but the test gave no answer for it", id)
		}
		var err error
		if answers, err = questionnaire.Apply(q, answers, id, a); err != nil {
			t.Fatal(err)
		}
	}
}
