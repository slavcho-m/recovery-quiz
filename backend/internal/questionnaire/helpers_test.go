package questionnaire_test

import (
	"os"
	"testing"

	"github.com/slavcho-m/recovery-quiz/backend/internal/questionnaire"
)

// load parses a fresh copy of the fixture questionnaire. Each call returns an
// independent value, so a test can break it without affecting other tests.
func load(t testing.TB) questionnaire.Questionnaire {
	t.Helper()
	data, err := os.ReadFile("testdata/fixture.questionnaire.json")
	if err != nil {
		t.Fatal(err)
	}
	q, err := questionnaire.Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	return q
}

func ip(n int) *int       { return &n }
func sp(s string) *string { return &s }
func bp(b bool) *bool     { return &b }
func code(s string) questionnaire.Answer {
	return questionnaire.Answer{Code: &s}
}
func num(n int) questionnaire.Answer {
	return questionnaire.Answer{Integer: &n}
}

// bestBase answers every base question with the best option.
func bestBase() map[string]questionnaire.Answer {
	return map[string]questionnaire.Answer{
		"sleep_quality": code("good"),
		"training_load": code("light"),
		"energy":        code("high"),
		"stress_level":  code("low"),
	}
}

// bestFull is bestBase plus the best answer to every follow-up the flow asks
// for it: twelve answers, each domain with exactly two follow-ups.
func bestFull() map[string]questionnaire.Answer {
	return with(bestBase(), map[string]questionnaire.Answer{
		"sleep_regularity":  code("regular"),
		"sleep_bedtime":     code("never"),
		"training_rest":     code("two_plus"),
		"training_fuel":     code("usually"),
		"wellbeing_mood":    code("good"),
		"wellbeing_hobbies": code("most_weeks"),
		"stress_switch_off": code("easily"),
		"stress_breaks":     code("usually"),
	})
}

// with returns a copy of base with the extra answers added or replaced.
func with(base map[string]questionnaire.Answer, extra map[string]questionnaire.Answer) map[string]questionnaire.Answer {
	out := map[string]questionnaire.Answer{}
	for k, v := range base {
		out[k] = v
	}
	for k, v := range extra {
		out[k] = v
	}
	return out
}

var baseIDs = []string{"sleep_quality", "training_load", "energy", "stress_level"}
