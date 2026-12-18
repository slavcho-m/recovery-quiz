package questionnaire

// This file evaluates enableWhen conditions. The same grammar drives two
// things: which follow-up questions are enabled (questionnaire) and which
// suggestions are triggered (scoring rules). Having one evaluator means one
// set of semantics to learn, test and explain.

// IsEmpty reports whether the answer holds no value. An empty Answer in the
// map is treated exactly like a missing one.
func (a Answer) IsEmpty() bool { return a.Code == nil && a.Integer == nil }

// answered returns the user's answer to linkID, and false if there is none.
func answered(answers map[string]Answer, linkID string) (Answer, bool) {
	a, ok := answers[linkID]
	if !ok || a.IsEmpty() {
		return Answer{}, false
	}
	return a, true
}

// Holds reports whether a single condition is true for the given answers.
//
// A condition on an unanswered question is false, with one deliberate
// exception: `exists = false` is true, because "has not been answered" is
// exactly what it asks. This also means "!=" is false for an unanswered
// question; "not yet answered" must not count as "answered something else".
func Holds(c EnableWhen, answers map[string]Answer) bool {
	a, ok := answered(answers, c.Question)

	if c.Operator == OpExists {
		return c.AnswerBoolean != nil && ok == *c.AnswerBoolean
	}
	if !ok {
		return false
	}

	// A condition compares like with like: a code against a code, an integer
	// against an integer. Anything else (which Validate rejects) is false.
	switch {
	case c.AnswerCode != nil:
		if a.Code == nil {
			return false
		}
		switch c.Operator {
		case OpEq:
			return *a.Code == *c.AnswerCode
		case OpNe:
			return *a.Code != *c.AnswerCode
		}
	case c.AnswerInteger != nil:
		if a.Integer == nil {
			return false
		}
		return compareInts(*a.Integer, c.Operator, *c.AnswerInteger)
	}
	return false
}

// compareInts applies a comparison operator to two integers.
func compareInts(got int, op string, want int) bool {
	switch op {
	case OpEq:
		return got == want
	case OpNe:
		return got != want
	case OpGt:
		return got > want
	case OpLt:
		return got < want
	case OpGe:
		return got >= want
	case OpLe:
		return got <= want
	}
	return false
}

// Evaluate combines several conditions: BehaviorAny is true if at least one
// holds, anything else (BehaviorAll, or empty for a single condition) needs
// all of them. An empty condition list is true: nothing restricts it.
func Evaluate(conds []EnableWhen, behavior string, answers map[string]Answer) bool {
	if len(conds) == 0 {
		return true
	}
	for _, c := range conds {
		holds := Holds(c, answers)
		if behavior == BehaviorAny && holds {
			return true
		}
		if behavior != BehaviorAny && !holds {
			return false
		}
	}
	return behavior != BehaviorAny
}

// Enabled reports whether the item's enableWhen conditions are satisfied by
// the answers. Base items have no conditions, so they are always enabled.
func Enabled(item Item, answers map[string]Answer) bool {
	return Evaluate(item.EnableWhen, item.EnableBehavior, answers)
}
