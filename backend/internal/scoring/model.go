package scoring

import "github.com/slavcho-m/recovery-quiz/backend/internal/questionnaire"

// Scoring is the scoring configuration for one questionnaire version. It is
// data, like the questionnaire, so the weights and suggestion texts can be
// reviewed and changed without touching Go code.
type Scoring struct {
	Version string `json:"version"`
	// Questionnaire pins the exact questionnaire this config was written for.
	Questionnaire QuestionnaireRef `json:"questionnaire"`
	// Weights gives every domain an integer weight for the overall score.
	Weights map[string]int `json:"weights"`
	// Rules are the suggestions that fire when their conditions hold.
	Rules []Rule `json:"rules"`
	// MaintainRules are the "keep doing this" suggestions, used to fill up to
	// two suggestions when fewer rules fired. There is at least one per domain.
	MaintainRules []Rule `json:"maintainRules"`
}

// QuestionnaireRef identifies a questionnaire by url and version.
type QuestionnaireRef struct {
	URL     string `json:"url"`
	Version string `json:"version"`
}

// Rule is one suggestion. When uses the same condition grammar as the
// questionnaire's enableWhen.
type Rule struct {
	ID       string `json:"id"`
	Domain   string `json:"domain"`
	Priority int    `json:"priority"`
	// When lists the conditions; Behavior ("all" or "any") combines them.
	// Maintain rules have no conditions.
	When     []questionnaire.EnableWhen `json:"when,omitempty"`
	Behavior string                     `json:"behavior,omitempty"`
	Text     string                     `json:"text"`
	// Evidence holds free-text source notes for reviewers. It is not part of
	// the result.
	Evidence []string `json:"evidence,omitempty"`
}

// Result is the outcome of scoring one complete set of answers. All slices
// have a deterministic order, so the JSON is byte-for-byte reproducible.
type Result struct {
	QuestionnaireURL     string           `json:"questionnaireUrl"`
	QuestionnaireVersion string           `json:"questionnaireVersion"`
	ScoringVersion       string           `json:"scoringVersion"`
	Overall              int              `json:"overall"`
	Domains              []DomainScore    `json:"domains"`
	Suggestions          []Suggestion     `json:"suggestions"`
	Breakdown            []BreakdownEntry `json:"breakdown"`
}

// DomainScore is one domain's rounded 0-100 score.
type DomainScore struct {
	Domain string `json:"domain"`
	Score  int    `json:"score"`
}

// Suggestion is advice plus the answers that led to it.
type Suggestion struct {
	RuleID      string          `json:"ruleId"`
	Domain      string          `json:"domain"`
	Text        string          `json:"text"`
	TriggeredBy []TriggerAnswer `json:"triggeredBy"`
}

// TriggerAnswer is one answer shown as the reason for a suggestion.
type TriggerAnswer struct {
	LinkID        string `json:"linkId"`
	QuestionText  string `json:"questionText"`
	AnswerDisplay string `json:"answerDisplay"`
}

// BreakdownEntry shows how many points a scored question earned, so a score
// can be traced back to individual answers.
type BreakdownEntry struct {
	LinkID    string `json:"linkId"`
	Domain    string `json:"domain"`
	Points    int    `json:"points"`
	MaxPoints int    `json:"maxPoints"`
}
