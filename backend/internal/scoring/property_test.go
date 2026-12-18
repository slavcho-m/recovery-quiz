package scoring_test

import (
	"encoding/json"
	"math/rand"
	"testing"

	"github.com/slavcho-m/recovery-quiz/backend/internal/questionnaire"
	"github.com/slavcho-m/recovery-quiz/backend/internal/scoring"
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

// TestEverySessionScores plays many complete sessions with random answers
// (a fixed seed, so the run is reproducible) and checks what the take-home
// promises for every one: the path length is the guaranteed one, scoring
// succeeds, every number is within 0..100, a band is set, scoring twice is
// identical, and there are two or three suggestions, at most two per domain,
// each with a reason.
func TestEverySessionScores(t *testing.T) {
	q, s := load(t)
	rng := rand.New(rand.NewSource(7))

	for session := 0; session < 3000; session++ {
		answers := map[string]questionnaire.Answer{}
		for {
			id, done := questionnaire.Next(q, answers)
			if done {
				break
			}
			item, _ := q.Item(id)
			options := candidates(item)
			var err error
			if answers, err = questionnaire.Apply(q, answers, id, options[rng.Intn(len(options))]); err != nil {
				t.Fatalf("Apply(%s): %v", id, err)
			}
		}
		if n := len(answers); n < q.PathBounds.Min || n > q.PathBounds.Max {
			t.Fatalf("path length %d outside %d..%d: %v", n, q.PathBounds.Min, q.PathBounds.Max, answers)
		}

		first, err := scoring.Score(q, s, answers)
		if err != nil {
			t.Fatalf("Score failed for %v: %v", answers, err)
		}
		second, err := scoring.Score(q, s, answers)
		if err != nil {
			t.Fatal(err)
		}
		a, _ := json.Marshal(first)
		b, _ := json.Marshal(second)
		if string(a) != string(b) {
			t.Fatalf("scoring twice differs for %v", answers)
		}

		if first.Overall < 0 || first.Overall > 100 {
			t.Fatalf("overall %d out of range for %v", first.Overall, answers)
		}
		if first.Band == "" {
			t.Fatalf("no band for %v", answers)
		}
		if len(first.Domains) != len(q.Domains) {
			t.Fatalf("want a score for every domain, got %v", first.Domains)
		}
		for _, d := range first.Domains {
			if d.Score < 0 || d.Score > 100 {
				t.Fatalf("domain %s score %d out of range for %v", d.Domain, d.Score, answers)
			}
		}
		if n := len(first.Suggestions); n < 2 || n > 3 {
			t.Fatalf("want 2 or 3 suggestions, got %d for %v", n, answers)
		}
		perDomain := map[string]int{}
		for _, sug := range first.Suggestions {
			if perDomain[sug.Domain]++; perDomain[sug.Domain] > 2 {
				t.Fatalf("more than two suggestions for %s: %v", sug.Domain, ids(first.Suggestions))
			}
			if len(sug.TriggeredBy) == 0 {
				t.Fatalf("suggestion %s has no reason for %v", sug.RuleID, answers)
			}
			if sug.Evidence == nil {
				t.Fatalf("suggestion %s has nil evidence", sug.RuleID)
			}
		}
	}
}
