package questionnaire

import "fmt"

// Codes of AnswerError. They become API error codes later, so they must not
// change.
const (
	ErrUnknownQuestion    = "unknown_question"
	ErrQuestionNotEnabled = "question_not_enabled"
	ErrInvalidAnswer      = "invalid_answer"
)

// AnswerError says why an answer was rejected.
type AnswerError struct {
	Code    string
	LinkID  string
	Message string
}

func (e *AnswerError) Error() string {
	return fmt.Sprintf("%s: %s: %s", e.LinkID, e.Code, e.Message)
}

func answerError(code, linkID, format string, args ...any) *AnswerError {
	return &AnswerError{Code: code, LinkID: linkID, Message: fmt.Sprintf(format, args...)}
}

// ValidateAnswer checks whether the answer a may be given to linkId, in the
// context of the answers so far. It returns nil or an *AnswerError.
//
// "Enabled" means the question is in the current Plan. Replacing an existing
// answer is fine: the question is in the plan because that answer pins it.
func ValidateAnswer(q Questionnaire, answers map[string]Answer, linkID string, a Answer) error {
	item, ok := q.Item(linkID)
	if !ok {
		return answerError(ErrUnknownQuestion, linkID, "no such question")
	}

	// Shape first: it does not depend on the other answers.
	if err := checkAnswerShape(item, a); err != nil {
		return err
	}

	for _, id := range Plan(q, answers) {
		if id == linkID {
			return nil
		}
	}
	return answerError(ErrQuestionNotEnabled, linkID, "this question is not part of the quiz for the current answers")
}

// checkAnswerShape verifies the answer matches the item's type and limits.
func checkAnswerShape(item Item, a Answer) *AnswerError {
	if (a.Code == nil) == (a.Integer == nil) {
		return answerError(ErrInvalidAnswer, item.LinkID, "exactly one of code or integer must be set")
	}
	switch item.Type {
	case TypeChoice:
		if a.Code == nil {
			return answerError(ErrInvalidAnswer, item.LinkID, "a choice question needs a code")
		}
		if !hasOption(item, *a.Code) {
			return answerError(ErrInvalidAnswer, item.LinkID, "%q is not one of the options", *a.Code)
		}
	case TypeInteger:
		if a.Integer == nil {
			return answerError(ErrInvalidAnswer, item.LinkID, "an integer question needs an integer")
		}
		tooLow := item.MinValue != nil && *a.Integer < *item.MinValue
		tooHigh := item.MaxValue != nil && *a.Integer > *item.MaxValue
		if tooLow || tooHigh {
			return answerError(ErrInvalidAnswer, item.LinkID, "%d is outside the allowed range", *a.Integer)
		}
	default:
		return answerError(ErrInvalidAnswer, item.LinkID, "question has an unknown type %q", item.Type)
	}
	return nil
}

// Apply records an answer and returns the new answer map. The input map is
// not modified. Answering a question again simply replaces the answer:
// editing an earlier answer is the normal case, not an error. After setting
// the answer, answers to questions the edit has switched off are pruned, so
// the returned map always matches the plan.
func Apply(q Questionnaire, answers map[string]Answer, linkID string, a Answer) (map[string]Answer, error) {
	if err := ValidateAnswer(q, answers, linkID, a); err != nil {
		return nil, err
	}
	updated := make(map[string]Answer, len(answers)+1)
	for id, existing := range answers {
		updated[id] = existing
	}
	updated[linkID] = a
	return Prune(q, updated), nil
}
