package scoring

import (
	"fmt"

	"github.com/slavcho-m/recovery-quiz/backend/internal/questionnaire"
)

// Parse decodes a scoring configuration from JSON. Like the questionnaire,
// it rejects unknown fields and trailing data. Call ValidateAgainst for the
// semantic rules.
func Parse(data []byte) (Scoring, error) {
	var s Scoring
	if err := questionnaire.DecodeStrict(data, &s); err != nil {
		return Scoring{}, fmt.Errorf("parse scoring: %w", err)
	}
	return s, nil
}
