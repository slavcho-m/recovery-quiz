package questionnaire_test

import (
	"math/rand"
	"reflect"
	"testing"

	"github.com/slavcho-m/recovery-quiz/backend/internal/questionnaire"
)

// candidates lists the answers a walk tries for an item: every option of a
// choice item; the minimum, middle and maximum of an integer.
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

// TestEverySessionIsExactlyTheSameLengthAndDomainMajor plays many complete
// sessions with random answers (a fixed seed, so the run is reproducible),
// always answering whatever Next asks, and checks what the validator
// promises: the length is the guaranteed one, and after the base items each
// domain's follow-ups come as one block of PerDomain questions.
func TestEverySessionIsExactlyTheSameLengthAndDomainMajor(t *testing.T) {
	q := load(t)
	rng := rand.New(rand.NewSource(1))
	want := len(baseIDs) + q.FollowUps.PerDomain*len(q.Domains)

	for session := 0; session < 5000; session++ {
		answers := map[string]questionnaire.Answer{}
		var asked []string
		for {
			id, done := questionnaire.Next(q, answers)
			if done {
				break
			}
			item, _ := q.Item(id)
			options := candidates(item)
			next, err := questionnaire.Apply(q, answers, id, options[rng.Intn(len(options))])
			if err != nil {
				t.Fatalf("Apply(%s): %v", id, err)
			}
			answers = next
			asked = append(asked, id)
			if len(asked) > want {
				t.Fatalf("session is longer than %d questions: %v", want, asked)
			}
		}
		if len(asked) != want || len(answers) != want {
			t.Fatalf("session has %d questions and %d answers, want %d: %v", len(asked), len(answers), want, asked)
		}
		if !reflect.DeepEqual(asked[:len(baseIDs)], baseIDs) {
			t.Fatalf("base items must come first: %v", asked)
		}

		// After the base items: one contiguous block of PerDomain per domain.
		seen := map[string]bool{}
		rest := asked[len(baseIDs):]
		for i := 0; i < len(rest); i += q.FollowUps.PerDomain {
			first, _ := q.Item(rest[i])
			if seen[first.Domain] {
				t.Fatalf("domain %s appears in two blocks: %v", first.Domain, asked)
			}
			seen[first.Domain] = true
			for _, id := range rest[i : i+q.FollowUps.PerDomain] {
				if item, _ := q.Item(id); item.Domain != first.Domain {
					t.Fatalf("a domain block is interleaved: %v", asked)
				}
			}
		}
	}
}
