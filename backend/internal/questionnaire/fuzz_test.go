package questionnaire_test

import (
	"errors"
	"testing"

	"github.com/slavcho-m/recovery-quiz/backend/internal/questionnaire"
)

// FuzzApply throws arbitrary linkIds, codes and integers at Apply. Whatever
// the input, it must not panic, and it must either succeed or fail with an
// *AnswerError (never some other error, never both a map and an error).
func FuzzApply(f *testing.F) {
	f.Add("sleep_quality", "good", 0, uint8(0))
	f.Add("sleep_hours", "", 7, uint8(1))
	f.Add("sleep_hours", "x", 7, uint8(2))
	f.Add("nope", "", 0, uint8(3))
	f.Add("", "", -1, uint8(1))
	f.Add("training_soreness", "severe", 0, uint8(0))
	f.Add("sleep_screen", "lots", 0, uint8(0))

	q := load(f)
	starting := with(bestBase(), map[string]questionnaire.Answer{"sleep_quality": code("poor")})

	f.Fuzz(func(t *testing.T, linkID, codeValue string, n int, kind uint8) {
		var a questionnaire.Answer
		switch kind % 4 {
		case 0:
			a = questionnaire.Answer{Code: &codeValue}
		case 1:
			a = questionnaire.Answer{Integer: &n}
		case 2:
			a = questionnaire.Answer{Code: &codeValue, Integer: &n}
		}

		got, err := questionnaire.Apply(q, starting, linkID, a)
		if err != nil {
			var answerErr *questionnaire.AnswerError
			if !errors.As(err, &answerErr) {
				t.Fatalf("error is %T, want *AnswerError", err)
			}
			if got != nil {
				t.Fatal("a rejected answer must return a nil map")
			}
			return
		}
		if got == nil {
			t.Fatal("a successful Apply must return a map")
		}
		// The result must always be consistent with its own plan.
		if len(got) > len(questionnaire.Plan(q, got)) {
			t.Fatalf("answers outnumber the plan: %v", got)
		}
	})
}
