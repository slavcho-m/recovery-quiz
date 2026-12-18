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

// defaults gives the best answer to every question of the fixture. A test
// overrides what it cares about with with(); the flow asks only the questions
// it needs and the rest stay unused, as in a real session.
func defaults() map[string]questionnaire.Answer {
	return map[string]questionnaire.Answer{
		"sleep_quality": code("good"), "training_load": code("light"), "energy": code("high"), "stress_level": code("low"),
		"sleep_hours": num(9), "sleep_screen": code("none"), "sleep_caffeine": code("morning"),
		"sleep_regularity": code("regular"), "sleep_bedtime": code("never"),
		"training_soreness": code("none"), "training_rest": code("two_plus"), "training_lighter": code("no"), "training_fuel": code("usually"),
		"wellbeing_mood": code("good"), "wellbeing_social": code("connected"), "wellbeing_hobbies": code("most_weeks"),
		"stress_sources": code("rare"), "stress_switch_off": code("easily"), "stress_support": code("yes"), "stress_breaks": code("usually"),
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

// session plays defaults() with the overrides through the flow, like a
// client would, and returns the answers of the questions that were asked.
func session(t testing.TB, q questionnaire.Questionnaire, overrides map[string]questionnaire.Answer) map[string]questionnaire.Answer {
	t.Helper()
	return answerThrough(t, q, with(defaults(), overrides))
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
