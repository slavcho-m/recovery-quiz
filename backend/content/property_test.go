package content_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/slavcho-m/recovery-quiz/backend/internal/questionnaire"
	"github.com/slavcho-m/recovery-quiz/backend/internal/scoring"
)

// sequence is one way a domain's questions can unfold: the ids asked in the
// domain (opener first), and one answer path that produces exactly them.
type sequence struct {
	asked   []string
	answers map[string]questionnaire.Answer
}

// domainSequences enumerates every answer path of one domain, using the
// public flow only, and returns one representative path per distinct
// question sequence.
//
// The other domains are left unanswered: a follow-up only reads its own
// domain, so they cannot change what this domain asks.
func domainSequences(t *testing.T, q questionnaire.Questionnaire, domain string) []sequence {
	t.Helper()
	var found []sequence
	seen := map[string]bool{}

	var walk func(answers map[string]questionnaire.Answer)
	walk = func(answers map[string]questionnaire.Answer) {
		var asked []string
		next := ""
		for _, id := range questionnaire.Plan(q, answers) {
			item, _ := q.Item(id)
			if item.Domain != domain {
				continue
			}
			asked = append(asked, id)
			if _, ok := answers[id]; !ok && next == "" {
				next = id
			}
		}
		if next == "" {
			key := strings.Join(asked, ",")
			if !seen[key] {
				seen[key] = true
				found = append(found, sequence{asked: asked, answers: answers})
			}
			return
		}
		item, _ := q.Item(next)
		for _, option := range item.AnswerOptions {
			updated, err := questionnaire.Apply(q, answers, next, code(option.Code))
			if err != nil {
				t.Fatalf("Apply(%s=%s): %v", next, option.Code, err)
			}
			walk(updated)
		}
	}
	walk(map[string]questionnaire.Answer{})
	return found
}

// TestEveryCombinationOfQuestionsIsTwelveAndScores is the exhaustive proof on
// the real content.
//
// Per domain it finds every distinct sequence of questions (expected: 6) with
// one representative answer path each. The cross product of the four domains
// (6 x 6 x 6 x 6 = 1,296) covers every set of questions a user can be asked,
// because domains are independent. Each combination is then played as a real
// session through Apply and Next.
func TestEveryCombinationOfQuestionsIsTwelveAndScores(t *testing.T) {
	q, s := load(t)

	perDomain := make([][]sequence, len(q.Domains))
	for i, domain := range q.Domains {
		perDomain[i] = domainSequences(t, q, domain)
		if len(perDomain[i]) != 6 {
			t.Fatalf("domain %s has %d distinct question sequences, want 6", domain, len(perDomain[i]))
		}
		for _, seq := range perDomain[i] {
			if len(seq.asked) != 3 {
				t.Fatalf("domain %s: sequence %v has %d questions, want 3 (opener + 2)", domain, seq.asked, len(seq.asked))
			}
		}
	}

	combinations := 0
	var combine func(i int, given map[string]questionnaire.Answer)
	combine = func(i int, given map[string]questionnaire.Answer) {
		if i == len(perDomain) {
			combinations++
			checkSession(t, q, s, given)
			return
		}
		for _, seq := range perDomain[i] {
			merged := map[string]questionnaire.Answer{}
			for id, a := range given {
				merged[id] = a
			}
			for id, a := range seq.answers {
				merged[id] = a
			}
			combine(i+1, merged)
		}
	}
	combine(0, map[string]questionnaire.Answer{})

	if combinations != 1296 {
		t.Fatalf("checked %d combinations, want 1,296", combinations)
	}
}

func checkSession(t *testing.T, q questionnaire.Questionnaire, s scoring.Scoring, given map[string]questionnaire.Answer) {
	t.Helper()
	answers, asked := play(t, q, given)
	if len(asked) != 12 || len(answers) != 12 {
		t.Fatalf("session has %d questions and %d answers, want 12: %v", len(asked), len(answers), asked)
	}

	// Four openers first, then one block of two per domain, weakest first.
	openers := asked[:4]
	for i, id := range openers {
		if item, _ := q.Item(id); item.Role != questionnaire.RoleBase || item.Domain != q.Domains[i] {
			t.Fatalf("question %d should be the %s opener, got %v", i+1, q.Domains[i], asked)
		}
	}
	wantOrder := weakestFirst(q, answers)
	for block := 0; block < 4; block++ {
		for _, id := range asked[4+2*block : 6+2*block] {
			if item, _ := q.Item(id); item.Role != questionnaire.RoleFollowUp || item.Domain != wantOrder[block] {
				t.Fatalf("block %d should be two %s follow-ups (weakest first %v), got %v", block+1, wantOrder[block], wantOrder, asked)
			}
		}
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

	if first.Overall < 0 || first.Overall > 100 || first.Band == "" {
		t.Fatalf("overall %d, band %q for %v", first.Overall, first.Band, answers)
	}
	if len(first.Domains) != len(q.Domains) {
		t.Fatalf("want a score for every domain, got %v", first.Domains)
	}
	for _, d := range first.Domains {
		if d.Score < 0 || d.Score > 100 {
			t.Fatalf("domain %s score %d out of range for %v", d.Domain, d.Score, answers)
		}
	}
	if len(first.Breakdown) != 12 {
		t.Fatalf("every question is scored: want 12 breakdown entries, got %d", len(first.Breakdown))
	}
	if n := len(first.Suggestions); n < 2 || n > 3 {
		t.Fatalf("want 2 or 3 suggestions, got %d for %v", n, answers)
	}
	perDomain := map[string]int{}
	for _, sug := range first.Suggestions {
		if perDomain[sug.Domain]++; perDomain[sug.Domain] > 2 {
			t.Fatalf("more than two suggestions for %s for %v", sug.Domain, answers)
		}
		if len(sug.TriggeredBy) == 0 || sug.Evidence == nil {
			t.Fatalf("suggestion %s needs a reason and an evidence array: %+v", sug.RuleID, sug)
		}
	}
}

// weakestFirst orders the domains by their opener's points / max points,
// weakest first, ties by the Domains order. It is written independently of
// the engine (plain cross-multiplication on the opener answers) so the test
// checks the engine rather than echoing it.
func weakestFirst(q questionnaire.Questionnaire, answers map[string]questionnaire.Answer) []string {
	type strength struct{ points, max int }
	byDomain := map[string]strength{}
	for _, item := range q.Items {
		if item.Role != questionnaire.RoleBase {
			continue
		}
		points, _ := item.PointsFor(answers[item.LinkID])
		byDomain[item.Domain] = strength{points, item.MaxPoints()}
	}
	order := append([]string(nil), q.Domains...)
	// Insertion sort: stable, tiny, and obviously correct.
	for i := 1; i < len(order); i++ {
		for j := i; j > 0; j-- {
			a, b := byDomain[order[j-1]], byDomain[order[j]]
			if a.points*b.max <= b.points*a.max {
				break
			}
			order[j-1], order[j] = order[j], order[j-1]
		}
	}
	return order
}
