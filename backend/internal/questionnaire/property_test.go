package questionnaire_test

import (
	"testing"

	"github.com/slavcho-m/recovery-quiz/backend/internal/questionnaire"
)

// candidates lists the answers the exhaustive walk tries for an item: every
// option of a choice item; the minimum, middle and maximum of an integer.
func candidates(item questionnaire.Item) []questionnaire.Answer {
	if item.Type == questionnaire.TypeInteger {
		lo, hi := *item.MinValue, *item.MaxValue
		return []questionnaire.Answer{num(lo), num((lo + hi) / 2), num(hi)}
	}
	var out []questionnaire.Answer
	for _, option := range item.AnswerOptions {
		out = append(out, code(option.Code))
	}
	return out
}

// TestEveryPathStaysWithinBounds walks every reachable answer path of the
// fixture, always answering whatever Next asks, and checks the invariants the
// validator promises without enumerating.
func TestEveryPathStaysWithinBounds(t *testing.T) {
	q := load(t)
	paths := 0

	var walk func(answers map[string]questionnaire.Answer)
	walk = func(answers map[string]questionnaire.Answer) {
		id, done := questionnaire.Next(q, answers)
		if done {
			paths++
			if n := len(answers); n < q.PathBounds.Min || n > q.PathBounds.Max {
				t.Fatalf("path of %d questions is outside %d..%d: %v", n, q.PathBounds.Min, q.PathBounds.Max, answers)
			}
			if len(questionnaire.Plan(q, answers)) != len(answers) {
				t.Fatalf("answers and plan disagree: %v", answers)
			}
			return
		}
		item, _ := q.Item(id)
		for _, a := range candidates(item) {
			next, err := questionnaire.Apply(q, answers, id, a)
			if err != nil {
				t.Fatalf("Apply(%s) rejected a candidate answer: %v", id, err)
			}
			walk(next)
		}
	}
	walk(map[string]questionnaire.Answer{})

	if paths < 1000 {
		t.Fatalf("suspiciously few paths (%d): the walk is not exploring", paths)
	}
}
