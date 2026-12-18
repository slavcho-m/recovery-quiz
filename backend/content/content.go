// Package content holds the real Recovery Quiz definition: the questionnaire
// and its scoring configuration, embedded in the binary.
//
// The two JSON files are the product. Wording, points, branching, suggestion
// texts and bands all live there, so they can be reviewed and changed without
// touching Go code. Load is the only way the rest of the program should get
// them.
package content

import (
	_ "embed"
	"errors"
	"fmt"
	"strings"

	"github.com/slavcho-m/recovery-quiz/backend/internal/questionnaire"
	"github.com/slavcho-m/recovery-quiz/backend/internal/scoring"
)

//go:embed questionnaire.v1.json
var questionnaireJSON []byte

//go:embed scoring.v1.json
var scoringJSON []byte

// Load parses the embedded questionnaire and scoring configuration and runs
// both validators. It returns an error that lists every issue found, one per
// line, if anything is wrong.
//
// Why validate at load time and not only in a test or in CI: an invalid
// definition (a dead end in the question flow, a rule that reads a question
// that does not exist, a suggestion for the wrong version) would otherwise
// fail on a user's request, or worse, quietly score wrongly. Making Load
// refuse it means such a definition can never boot: the server has to
// call Load at start-up and exit if it fails.
func Load() (questionnaire.Questionnaire, scoring.Scoring, error) {
	q, err := questionnaire.Parse(questionnaireJSON)
	if err != nil {
		return questionnaire.Questionnaire{}, scoring.Scoring{}, fmt.Errorf("content: questionnaire.v1.json: %w", err)
	}
	s, err := scoring.Parse(scoringJSON)
	if err != nil {
		return questionnaire.Questionnaire{}, scoring.Scoring{}, fmt.Errorf("content: scoring.v1.json: %w", err)
	}

	issues := questionnaire.Validate(q)
	issues = append(issues, scoring.ValidateAgainst(s, q)...)
	if len(issues) > 0 {
		lines := make([]string, len(issues))
		for i, issue := range issues {
			lines[i] = issue.String()
		}
		return questionnaire.Questionnaire{}, scoring.Scoring{}, errors.New("content: invalid definition:\n" + strings.Join(lines, "\n"))
	}
	return q, s, nil
}
