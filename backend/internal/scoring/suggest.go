package scoring

import (
	"math/big"
	"sort"

	"github.com/slavcho-m/recovery-quiz/backend/internal/questionnaire"
)

const (
	// maxSuggestions is the most suggestions a result carries.
	maxSuggestions = 3
	// minSuggestions is how many a result always carries: if fewer rules
	// fired, maintain rules fill up to this number.
	minSuggestions = 2
	// maxPerDomain is the most suggestions one domain may contribute, so a
	// result never reads as advice about a single area.
	maxPerDomain = 2
)

// suggest picks the suggestions for a result.
//
// Triggered rules are ordered by the weakness of their domain (weakest first,
// ties in questionnaire domain order), then by Priority (higher first), then
// by ID, so the order never depends on map iteration or file order. The top
// three are kept, at most two from one domain: a triggered rule is skipped
// once its domain already has two, and the ranking carries on with the rest.
// If fewer than two rules fired, maintain rules ("keep it
// up") fill the gap, one per domain, weakest domain first; a domain that already has a suggestion is skipped.
//
// answers must hold exactly the asked questions: rules only ever see answers
// the user was really asked.
func suggest(q questionnaire.Questionnaire, s Scoring, answers map[string]questionnaire.Answer, plan []string, exact map[string]*big.Rat) []Suggestion {
	// Domains weakest first; rank is each domain's position in that order.
	order := domainsSortedByScore(q.Domains, exact)
	rank := make(map[string]int, len(order))
	for position, domain := range order {
		rank[domain] = position
	}

	var triggered []Rule
	for _, rule := range s.Rules {
		// Rules reuse the questionnaire's condition evaluator: one grammar.
		if questionnaire.Evaluate(rule.When, rule.Behavior, answers) {
			triggered = append(triggered, rule)
		}
	}
	sortRules(triggered, rank)

	suggestions := []Suggestion{}
	covered := map[string]bool{}
	perDomain := map[string]int{}
	for _, rule := range triggered {
		if len(suggestions) == maxSuggestions {
			break
		}
		if perDomain[rule.Domain] >= maxPerDomain {
			continue
		}
		suggestions = append(suggestions, Suggestion{
			RuleID:      rule.ID,
			Domain:      rule.Domain,
			Text:        rule.Text,
			TriggeredBy: triggeredBy(q, rule, answers),
			Evidence:    evidenceOf(rule),
		})
		perDomain[rule.Domain]++
		covered[rule.Domain] = true
	}

	for _, domain := range order {
		if len(suggestions) >= minSuggestions {
			break
		}
		if covered[domain] {
			continue
		}
		rule, ok := maintainRuleFor(s.MaintainRules, domain)
		if !ok {
			continue
		}
		suggestions = append(suggestions, Suggestion{
			RuleID:      rule.ID,
			Domain:      rule.Domain,
			Text:        rule.Text,
			TriggeredBy: domainAnswers(q, domain, answers, plan),
			Evidence:    evidenceOf(rule),
		})
		covered[domain] = true
	}
	return suggestions
}

// evidenceOf copies the rule's references. The copy is never nil, so the JSON
// always has an array, and a caller cannot change the configuration through
// the result.
func evidenceOf(rule Rule) []string {
	return append([]string{}, rule.Evidence...)
}

// domainsSortedByScore lists the domains weakest first by exact score. Equal
// scores keep their order in the questionnaire (the sort is stable).
func domainsSortedByScore(domains []string, exact map[string]*big.Rat) []string {
	order := append([]string(nil), domains...)
	sort.SliceStable(order, func(i, j int) bool {
		return exact[order[i]].Cmp(exact[order[j]]) < 0
	})
	return order
}

// sortRules orders triggered rules: weakest domain, then higher priority,
// then ID. ID is unique (validated), so the order is total.
func sortRules(rules []Rule, rank map[string]int) {
	sort.SliceStable(rules, func(i, j int) bool {
		a, b := rules[i], rules[j]
		if rank[a.Domain] != rank[b.Domain] {
			return rank[a.Domain] < rank[b.Domain]
		}
		if a.Priority != b.Priority {
			return a.Priority > b.Priority
		}
		return a.ID < b.ID
	})
}

// maintainRuleFor returns the domain's maintain rule: if there are several,
// the one with the highest priority, then the lowest ID.
func maintainRuleFor(rules []Rule, domain string) (Rule, bool) {
	var candidates []Rule
	for _, rule := range rules {
		if rule.Domain == domain {
			candidates = append(candidates, rule)
		}
	}
	if len(candidates) == 0 {
		return Rule{}, false
	}
	sortRules(candidates, map[string]int{})
	return candidates[0], true
}

// triggeredBy lists the conditions of a rule that are true, each with the
// question text and the answer the user gave. For "any" rules this shows only
// the conditions that actually fired.
func triggeredBy(q questionnaire.Questionnaire, rule Rule, answers map[string]questionnaire.Answer) []TriggerAnswer {
	out := []TriggerAnswer{}
	for _, cond := range rule.When {
		if !questionnaire.Holds(cond, answers) {
			continue
		}
		item, _ := q.Item(cond.Question)
		display := "not answered"
		if a, ok := answers[cond.Question]; ok && !a.IsEmpty() {
			display = item.Display(a)
		}
		out = append(out, TriggerAnswer{LinkID: cond.Question, QuestionText: item.Text, AnswerDisplay: display})
	}
	return out
}

// domainAnswers lists the answered scored questions of a domain, in plan
// order. A maintain rule shows these as the reason: "this domain is going
// well, here is what you told us".
func domainAnswers(q questionnaire.Questionnaire, domain string, answers map[string]questionnaire.Answer, plan []string) []TriggerAnswer {
	out := []TriggerAnswer{}
	for _, id := range plan {
		item, _ := q.Item(id)
		if item.Domain != domain || !item.Scored {
			continue
		}
		out = append(out, TriggerAnswer{LinkID: id, QuestionText: item.Text, AnswerDisplay: item.Display(answers[id])})
	}
	return out
}
