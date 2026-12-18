package scoring

import (
	"fmt"
	"sort"

	"github.com/slavcho-m/recovery-quiz/backend/internal/questionnaire"
)

// ValidateAgainst checks the scoring configuration against the questionnaire
// it claims to belong to and reports every issue found.
func ValidateAgainst(s Scoring, q questionnaire.Questionnaire) []questionnaire.Issue {
	var c questionnaire.Collector

	if !questionnaire.IsSemver(s.Version) {
		c.Add("version", questionnaire.CodeInvalidValue, "%q is not a MAJOR.MINOR.PATCH version", s.Version)
	}

	// The config is only meaningful for the questionnaire it was written for.
	if s.Questionnaire.URL != q.URL {
		c.Add("questionnaire.url", questionnaire.CodeVersionMismatch, "scoring is for %q but the questionnaire is %q", s.Questionnaire.URL, q.URL)
	}
	if s.Questionnaire.Version != q.Version {
		c.Add("questionnaire.version", questionnaire.CodeVersionMismatch, "scoring is for version %q but the questionnaire is %q", s.Questionnaire.Version, q.Version)
	}

	validateWeights(&c, s, q)
	validateBands(&c, s)

	ids := map[string]string{} // rule id -> path where first seen
	for i, rule := range s.Rules {
		validateRule(&c, q, rule, fmt.Sprintf("rules[%d]", i), ids, true)
	}
	for i, rule := range s.MaintainRules {
		validateRule(&c, q, rule, fmt.Sprintf("maintainRules[%d]", i), ids, false)
	}

	// Every domain needs a maintain rule, so a user is never left without a
	// suggestion for a domain just because nothing fired.
	for _, domain := range q.Domains {
		found := false
		for _, rule := range s.MaintainRules {
			if rule.Domain == domain {
				found = true
				break
			}
		}
		if !found {
			c.Add("maintainRules", questionnaire.CodeDomainUncovered, "domain %q has no maintain rule", domain)
		}
	}
	return c.Issues
}

// validateWeights requires a positive weight for every domain and none for
// domains the questionnaire does not have.
func validateWeights(c *questionnaire.Collector, s Scoring, q questionnaire.Questionnaire) {
	for _, domain := range q.Domains {
		weight, ok := s.Weights[domain]
		switch {
		case !ok:
			c.Add("weights."+domain, questionnaire.CodeRequired, "domain %q needs a weight", domain)
		case weight <= 0:
			c.Add("weights."+domain, questionnaire.CodeOutOfRange, "weight must be above 0, got %d", weight)
		}
	}
	// Sorted so the issues come out in the same order every run.
	unknown := make([]string, 0)
	for domain := range s.Weights {
		if !containsString(q.Domains, domain) {
			unknown = append(unknown, domain)
		}
	}
	sort.Strings(unknown)
	for _, domain := range unknown {
		c.Add("weights."+domain, questionnaire.CodeInvalidValue, "%q is not a domain of the questionnaire", domain)
	}
}

// validateBands requires at least one band, labels on all of them, mins
// strictly descending within 0..100, and the last min equal to 0, so every
// overall score belongs to exactly one band.
func validateBands(c *questionnaire.Collector, s Scoring) {
	if len(s.Bands) == 0 {
		c.Add("bands", questionnaire.CodeRequired, "at least one band is required")
		return
	}
	for i, band := range s.Bands {
		path := fmt.Sprintf("bands[%d]", i)
		if band.Label == "" {
			c.Add(path+".label", questionnaire.CodeRequired, "is required")
		}
		if band.Min < 0 || band.Min > 100 {
			c.Add(path+".min", questionnaire.CodeOutOfRange, "must be between 0 and 100, got %d", band.Min)
		}
		if i > 0 && band.Min >= s.Bands[i-1].Min {
			c.Add(path+".min", questionnaire.CodeOutOfRange, "bands must be sorted from the highest min to the lowest, but %d is not below %d", band.Min, s.Bands[i-1].Min)
		}
	}
	if last := s.Bands[len(s.Bands)-1]; last.Min != 0 {
		c.Add(fmt.Sprintf("bands[%d].min", len(s.Bands)-1), questionnaire.CodeOutOfRange, "the last band must start at 0, got %d", last.Min)
	}
}

// validateRule checks one rule. triggered is true for the main rules, which
// need conditions, and false for maintain rules, which must not have any.
func validateRule(c *questionnaire.Collector, q questionnaire.Questionnaire, rule Rule, path string, ids map[string]string, triggered bool) {
	switch {
	case rule.ID == "":
		c.Add(path+".id", questionnaire.CodeRequired, "is required")
	default:
		if first, dup := ids[rule.ID]; dup {
			c.Add(path+".id", questionnaire.CodeDuplicate, "%q is already used by %s", rule.ID, first)
		} else {
			ids[rule.ID] = path
		}
	}

	if !containsString(q.Domains, rule.Domain) {
		c.Add(path+".domain", questionnaire.CodeInvalidValue, "%q is not a domain of the questionnaire", rule.Domain)
	}
	if rule.Text == "" {
		c.Add(path+".text", questionnaire.CodeRequired, "is required")
	}

	if !triggered {
		if len(rule.When) > 0 {
			c.Add(path+".when", questionnaire.CodeNotAllowed, "a maintain rule applies to its whole domain and has no conditions")
		}
		return
	}

	if len(rule.When) == 0 {
		c.Add(path+".when", questionnaire.CodeRequired, "a rule needs at least one condition")
	}
	if len(rule.When) > 1 && rule.Behavior == "" {
		c.Add(path+".behavior", questionnaire.CodeRequired, "is required when there is more than one condition")
	}
	if rule.Behavior != "" && rule.Behavior != questionnaire.BehaviorAll && rule.Behavior != questionnaire.BehaviorAny {
		c.Add(path+".behavior", questionnaire.CodeInvalidValue, "%q is not one of all, any", rule.Behavior)
	}
	// The same checks as for enableWhen: known operators, answers that fit
	// the referenced question. Rules may read any item.
	c.Issues = append(c.Issues, questionnaire.ValidateConditions(q, path+".when", rule.When)...)
}

func containsString(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}
