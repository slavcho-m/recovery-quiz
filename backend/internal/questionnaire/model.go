package questionnaire

import "strconv"

// Values of the closed vocabularies used by a Questionnaire. They are
// constants rather than free strings so a typo is a compile error in code and
// a validation issue in JSON.
const (
	ResourceType = "Questionnaire"

	TypeChoice  = "choice"
	TypeInteger = "integer"

	RoleBase     = "base"
	RoleFollowUp = "followUp"

	BehaviorAll = "all"
	BehaviorAny = "any"

	OpExists = "exists"
	OpEq     = "="
	OpNe     = "!="
	OpGt     = ">"
	OpLt     = "<"
	OpGe     = ">="
	OpLe     = "<="

	StatusDraft   = "draft"
	StatusActive  = "active"
	StatusRetired = "retired"
)

// Questionnaire is the full definition of a quiz.
type Questionnaire struct {
	ResourceType string `json:"resourceType"`
	URL          string `json:"url"`
	// Version is a semver string (MAJOR.MINOR.PATCH). A stored result records
	// the version it was scored against so it can be explained later.
	Version string `json:"version"`
	Name    string `json:"name"`
	Title   string `json:"title"`
	Status  string `json:"status"`
	// Domains is ordered. The order is also the tie-break order wherever two
	// domains score the same, so the outcome never depends on map iteration.
	Domains    []string       `json:"domains"`
	FollowUps  FollowUpPolicy `json:"followUps"`
	PathBounds PathBounds     `json:"pathBounds"`
	Items      []Item         `json:"item"`
}

// FollowUpPolicy says how many follow-up questions each domain asks. The
// allocation is per domain, never global: every domain gets the same depth,
// so every domain score rests on the same number of answers and a user's path
// has the same length as everyone else's.
type FollowUpPolicy struct {
	PerDomain int `json:"perDomain"`
}

// PathBounds is the allowed number of questions on any single path through
// the questionnaire (base questions plus the follow-ups that were asked). A
// questionnaire whose depth is guaranteed has Min == Max.
type PathBounds struct {
	Min int `json:"min"`
	Max int `json:"max"`
}

// Item is one question.
type Item struct {
	LinkID string `json:"linkId"`
	Text   string `json:"text"`
	// Type is TypeChoice or TypeInteger.
	Type   string `json:"type"`
	Domain string `json:"domain"`
	// Role is RoleBase (asked to everyone) or RoleFollowUp (asked only when
	// its enableWhen conditions hold and its domain has a follow-up slot
	// free).
	Role string `json:"role"`
	// Required is kept for FHIR compatibility. The flow treats every planned
	// question as required, because scoring needs a complete path.
	Required bool `json:"required"`
	// Scored items contribute points (the ordinalValue of the chosen option)
	// to their domain score. Only choice items can be scored.
	Scored        bool           `json:"scored"`
	AnswerOptions []AnswerOption `json:"answerOption,omitempty"`
	// MinValue and MaxValue bound an integer item, inclusive.
	MinValue       *int         `json:"minValue,omitempty"`
	MaxValue       *int         `json:"maxValue,omitempty"`
	EnableWhen     []EnableWhen `json:"enableWhen,omitempty"`
	EnableBehavior string       `json:"enableBehavior,omitempty"`
}

// AnswerOption is one selectable answer of a choice item.
type AnswerOption struct {
	Code    string `json:"code"`
	Display string `json:"display"`
	// OrdinalValue is the number of points the option is worth. It is
	// required on every option of a scored item.
	OrdinalValue *int `json:"ordinalValue,omitempty"`
}

// EnableWhen is one condition on a previous answer. Exactly one of the
// Answer* fields is set, matching what the operator compares against.
type EnableWhen struct {
	// Question is the linkId of the item whose answer is tested.
	Question      string  `json:"question"`
	Operator      string  `json:"operator"`
	AnswerCode    *string `json:"answerCode,omitempty"`
	AnswerInteger *int    `json:"answerInteger,omitempty"`
	AnswerBoolean *bool   `json:"answerBoolean,omitempty"`
}

// Answer is a user's answer to one item: a choice code or an integer, never
// both. Answers are kept in a map keyed by linkId.
type Answer struct {
	Code    *string `json:"code,omitempty"`
	Integer *int    `json:"integer,omitempty"`
}

// Item returns the item with the given linkId.
func (q Questionnaire) Item(linkID string) (Item, bool) {
	for _, item := range q.Items {
		if item.LinkID == linkID {
			return item, true
		}
	}
	return Item{}, false
}

// MaxPoints is the most points the item can award: the highest ordinalValue
// among its options. It is 0 for items that have no ordinal values.
func (i Item) MaxPoints() int {
	best := 0
	for _, option := range i.AnswerOptions {
		if option.OrdinalValue != nil && *option.OrdinalValue > best {
			best = *option.OrdinalValue
		}
	}
	return best
}

// PointsFor returns the points the given answer earns on this item. The bool
// is false if the item is not a choice item or the answer is not one of its
// options.
func (i Item) PointsFor(a Answer) (int, bool) {
	if i.Type != TypeChoice || a.Code == nil {
		return 0, false
	}
	for _, option := range i.AnswerOptions {
		if option.Code == *a.Code {
			if option.OrdinalValue == nil {
				return 0, true
			}
			return *option.OrdinalValue, true
		}
	}
	return 0, false
}

// Display returns the human-readable text of an answer: the option's display
// for a choice, the number for an integer. It is what suggestions show as
// "you answered ...".
func (i Item) Display(a Answer) string {
	switch {
	case a.Code != nil:
		for _, option := range i.AnswerOptions {
			if option.Code == *a.Code {
				return option.Display
			}
		}
		return *a.Code
	case a.Integer != nil:
		return strconv.Itoa(*a.Integer)
	}
	return ""
}
