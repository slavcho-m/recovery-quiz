package questionnaire

import "sort"

// Plan returns the linkIds this user will be asked, in order, given the
// answers so far. It is a pure function of (questionnaire, answers): ask it
// twice with the same answers and you get the same plan, which is what makes
// a quiz session reproducible.
//
// The plan is built in four steps:
//
//  1. Every base item, in definition order.
//  2. A ranking of the domains, weakest first, from the BASE answers only.
//     Base answers alone keep the ranking stable while the user answers
//     follow-ups: if follow-up answers moved the ranking, the questions
//     already planned could reshuffle under the user mid-quiz.
//  3. Pinned follow-ups: those already answered and still enabled stay in the
//     plan, in definition order. An answered question never disappears
//     unless an edit to an earlier answer has disabled it.
//  4. The remaining follow-up slots (up to FollowUps.Max) are filled one pick
//     at a time with the enabled follow-up that has the smallest key
//     (picks already made in its domain, domain rank, definition index). That
//     spreads the follow-ups across domains, weakest domain first, and lets a
//     nested follow-up (one whose enableWhen reads another follow-up) appear
//     as soon as its parent has been answered.
//
// The path length is therefore always base items + min(Max, eligible
// follow-ups), which is what the validator's path-bounds check relies on.
func Plan(q Questionnaire, answers map[string]Answer) []string {
	plan := []string{}

	// effective holds the answers that count while planning: all base answers,
	// plus follow-up answers once they are known to be pinned. Evaluating
	// conditions against it (rather than the raw map) means the answer of a
	// disabled parent cannot keep its own children enabled.
	effective := map[string]Answer{}
	for _, item := range q.Items {
		if item.Role != RoleBase {
			continue
		}
		plan = append(plan, item.LinkID)
		if a, ok := answered(answers, item.LinkID); ok {
			effective[item.LinkID] = a
		}
	}

	rank := domainRank(q, effective)
	asked := 0                   // follow-up slots used so far
	picksIn := map[string]int{}  // follow-ups planned per domain
	planned := map[string]bool{} // follow-ups already in the plan
	pin := func(item Item) {
		plan = append(plan, item.LinkID)
		planned[item.LinkID] = true
		picksIn[item.Domain]++
		asked++
	}

	// Step 3: pinned follow-ups. Items only reference earlier items, so one
	// pass in definition order sees every parent before its children. The Max
	// cap also applies here, so an unusual answer set can never push a path
	// beyond the bounds; answers past the cap are pruned.
	for _, item := range q.Items {
		if item.Role != RoleFollowUp || asked >= q.FollowUps.Max {
			continue
		}
		a, ok := answered(answers, item.LinkID)
		if ok && Enabled(item, effective) {
			effective[item.LinkID] = a
			pin(item)
		}
	}

	// Step 4: fill the free slots greedily.
	for asked < q.FollowUps.Max {
		best := -1
		var bestKey [3]int
		for i, item := range q.Items {
			if item.Role != RoleFollowUp || planned[item.LinkID] || !Enabled(item, effective) {
				continue
			}
			key := [3]int{picksIn[item.Domain], rank[item.Domain], i}
			if best == -1 || keyLess(key, bestKey) {
				best, bestKey = i, key
			}
		}
		if best == -1 {
			break
		}
		pin(q.Items[best])
	}
	return plan
}

// keyLess compares two pick keys lexicographically.
func keyLess(a, b [3]int) bool {
	for i := range a {
		if a[i] != b[i] {
			return a[i] < b[i]
		}
	}
	return false
}

// domainRank maps each domain to its position when ranked weakest first
// (0 = weakest). A domain's strength is points earned / points possible over
// the answered scored items in the answers given, the same normalisation
// scoring uses. Ties keep the order of q.Domains. A domain with nothing
// answered yet has no evidence of weakness, so it counts as full marks.
//
// Fractions are compared by cross-multiplication, so no floating point is
// involved and the order is exact on every machine.
func domainRank(q Questionnaire, answers map[string]Answer) map[string]int {
	type strength struct{ points, max int }
	byDomain := map[string]strength{}
	for _, item := range q.Items {
		if item.Role != RoleBase || !item.Scored {
			continue
		}
		a, ok := answered(answers, item.LinkID)
		if !ok {
			continue
		}
		points, valid := item.PointsFor(a)
		if !valid {
			continue
		}
		s := byDomain[item.Domain]
		s.points += points
		s.max += item.MaxPoints()
		byDomain[item.Domain] = s
	}

	order := append([]string(nil), q.Domains...)
	// SliceStable keeps equal domains in their original (Domains) order.
	sort.SliceStable(order, func(i, j int) bool {
		a, b := byDomain[order[i]], byDomain[order[j]]
		if a.max == 0 {
			a = strength{1, 1}
		}
		if b.max == 0 {
			b = strength{1, 1}
		}
		return a.points*b.max < b.points*a.max
	})
	rank := make(map[string]int, len(order))
	for position, domain := range order {
		rank[domain] = position
	}
	return rank
}

// Next returns the first question in the plan that has no answer yet. done is
// true when every planned question is answered.
func Next(q Questionnaire, answers map[string]Answer) (linkID string, done bool) {
	for _, id := range Plan(q, answers) {
		if _, ok := answered(answers, id); !ok {
			return id, false
		}
	}
	return "", true
}

// Prune returns a new answer map without the answers to questions that are no
// longer in the plan. FHIR says a disabled item must not carry an answer, and
// scoring must not count an answer to a question the user is no longer asked.
// The input map is never modified.
func Prune(q Questionnaire, answers map[string]Answer) map[string]Answer {
	inPlan := map[string]bool{}
	for _, id := range Plan(q, answers) {
		inPlan[id] = true
	}
	pruned := make(map[string]Answer, len(answers))
	for id, a := range answers {
		if inPlan[id] && !a.IsEmpty() {
			pruned[id] = a
		}
	}
	return pruned
}
