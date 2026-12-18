package session

import "github.com/slavcho-m/recovery-quiz/backend/internal/questionnaire"

// State is what a client sees of a session. It is a view built for rendering
// the quiz, not the stored record.
//
// It never contains option points or scoring rules: the scoring stays on the
// server, so a client cannot read the "right" answers off the wire.
type State struct {
	SessionID     string           `json:"sessionId"`
	Version       int              `json:"version"`
	Status        string           `json:"status"`
	Questionnaire QuestionnaireRef `json:"questionnaire"`
	Progress      Progress         `json:"progress"`
	// Steps are the questions planned so far, in plan order: the answered
	// ones plus the current one. With them a client can render Back (show an
	// earlier question with its answer) without another request.
	Steps []Step `json:"steps"`
	// Current is the linkId of the next question to answer, or nil when the
	// quiz is fully answered.
	Current *string `json:"current"`
}

// QuestionnaireRef names the questionnaire a session runs on.
type QuestionnaireRef struct {
	URL     string `json:"url"`
	Version string `json:"version"`
}

// Progress counts answered questions against the length of every path.
type Progress struct {
	Answered int `json:"answered"`
	Total    int `json:"total"`
}

// Step is one question as shown to the user.
type Step struct {
	LinkID string `json:"linkId"`
	Domain string `json:"domain"`
	Role   string `json:"role"`
	Text   string `json:"text"`
	// Type is "choice" or "integer". For an integer question Min and Max
	// (when set) bound the answer.
	Type    string                `json:"type"`
	Options []Option              `json:"options,omitempty"`
	Min     *int                  `json:"min,omitempty"`
	Max     *int                  `json:"max,omitempty"`
	Answer  *questionnaire.Answer `json:"answer,omitempty"`
}

// Option is a selectable answer of a choice question.
type Option struct {
	Code    string `json:"code"`
	Display string `json:"display"`
}

// buildState derives the client view from a stored session.
func buildState(q questionnaire.Questionnaire, s Session) State {
	current, done := questionnaire.Next(q, s.Answers)

	steps := []Step{}
	for _, id := range questionnaire.Plan(q, s.Answers) {
		a, answered := s.Answers[id]
		if !answered && (done || id != current) {
			continue
		}
		item, _ := q.Item(id)
		step := Step{
			LinkID: item.LinkID,
			Domain: item.Domain,
			Role:   item.Role,
			Text:   item.Text,
			Type:   item.Type,
			Min:    item.MinValue,
			Max:    item.MaxValue,
		}
		for _, option := range item.AnswerOptions {
			step.Options = append(step.Options, Option{Code: option.Code, Display: option.Display})
		}
		if answered {
			step.Answer = &a
		}
		steps = append(steps, step)
	}

	state := State{
		SessionID:     s.ID,
		Version:       s.Version,
		Status:        s.Status,
		Questionnaire: QuestionnaireRef{URL: s.QuestionnaireURL, Version: s.QuestionnaireVersion},
		Progress:      Progress{Answered: len(s.Answers), Total: q.PathBounds.Max},
		Steps:         steps,
	}
	if !done {
		state.Current = &current
	}
	return state
}
