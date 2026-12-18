package questionnaire

import "sort"

// Plan returns the linkIds this user will be asked, in order, given the
// answers so far. It is a pure function of (questionnaire, answers): ask it
// twice with the same answers and you get the same plan, which is what makes
// a quiz session reproducible.
//
// The plan is domain-major:
//
//  1. Every base item, in definition order.
//  2. A ranking of the domains, weakest first, from the BASE answers only.
//     Base answers alone keep the ranking stable while the user answers
//     follow-ups: if follow-up answers moved the ranking, the questions
//     already planned could reshuffle under the user mid-quiz.
//  3. For each domain in that order, up to FollowUps.PerDomain follow-ups of
//     that domain (see planDomain). A domain is finished before the next one
//     starts, so the second question of the weakest domain comes right after
//     its first, not after every domain's first.
//
// A domain's follow-ups depend only on that domain's answers (the validator
// enforces same-domain conditions), so each domain contributes exactly
// min(PerDomain, reachable follow-ups) questions whatever the other domains
// answered. The validator proves the reachable number is always PerDomain.
func Plan(q Questionnaire, answers map[string]Answer) []string {
	plan := []string{}

	// effective holds the answers that count while planning: all base answers,
	// plus follow-up answers once they are known to be pinned. Evaluating
	// conditions against it (rather than the raw map) means the answer of a
	// disabled parent cannot keep its own children enabled.
	effective := baseAnswers(q, answers)
	for _, item := range q.Items {
		if item.Role == RoleBase {
			plan = append(plan, item.LinkID)
		}
	}

	for _, domain := range rankedDomains(q, effective) {
		plan = append(plan, planDomain(q, domain, answers, effective)...)
	}
	return plan
}

// baseAnswers returns the answers given to base items, as a new map.
func baseAnswers(q Questionnaire, answers map[string]Answer) map[string]Answer {
	base := map[string]Answer{}
	for _, item := range q.Items {
		if item.Role != RoleBase {
			continue
		}
		if a, ok := answered(answers, item.LinkID); ok {
			base[item.LinkID] = a
		}
	}
	return base
}

// planDomain returns the follow-ups of one domain, at most PerDomain, in the
// order they will be asked. effective must hold the base answers; answers of
// pinned follow-ups are added to it so later conditions can read them.
//
//  1. Pinned: follow-ups already answered and still enabled keep their place
//     (definition order). An answered question never disappears unless an
//     edit to an earlier answer has disabled it, or the domain is already
//     full. Items only reference earlier items, so one pass in definition
//     order sees every parent before its children.
//  2. Fill: the remaining slots take the enabled, not yet planned follow-ups
//     of the domain in definition order, one at a time. After each pick the
//     next enabled one is looked for again, which lets a nested follow-up
//     (one whose enableWhen reads another follow-up) appear as soon as its
//     parent has been answered.
func planDomain(q Questionnaire, domain string, answers, effective map[string]Answer) []string {
	picked := []string{}
	isPicked := map[string]bool{}
	pick := func(item Item) {
		picked = append(picked, item.LinkID)
		isPicked[item.LinkID] = true
	}

	for _, item := range q.Items {
		if len(picked) >= q.FollowUps.PerDomain {
			break
		}
		if item.Role != RoleFollowUp || item.Domain != domain {
			continue
		}
		if a, ok := answered(answers, item.LinkID); ok && Enabled(item, effective) {
			effective[item.LinkID] = a
			pick(item)
		}
	}

	for len(picked) < q.FollowUps.PerDomain {
		found := false
		for _, item := range q.Items {
			if item.Role == RoleFollowUp && item.Domain == domain && !isPicked[item.LinkID] && Enabled(item, effective) {
				pick(item)
				found = true
				break
			}
		}
		if !found {
			break
		}
	}
	return picked
}

// rankedDomains lists the domains weakest first. A domain's strength is
// points earned / points possible over the answered scored items in the
// answers given, the same normalisation scoring uses. Ties keep the order of
// q.Domains. A domain with nothing answered yet has no evidence of weakness,
// so it counts as full marks.
//
// Fractions are compared by cross-multiplication, so no floating point is
// involved and the order is exact on every machine.
func rankedDomains(q Questionnaire, answers map[string]Answer) []string {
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
	return order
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
