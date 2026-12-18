package questionnaire_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/slavcho-m/recovery-quiz/backend/internal/questionnaire"
)

func TestValidateAnswerErrorCodes(t *testing.T) {
	q := load(t)
	both := questionnaire.Answer{Code: sp("good"), Integer: ip(1)}

	tests := []struct {
		name    string
		answers map[string]questionnaire.Answer
		linkID  string
		answer  questionnaire.Answer
		want    string // "" means no error
	}{
		{"valid choice", nil, "sleep_quality", code("good"), ""},
		{"valid edit of an answered base question", bestBase(), "sleep_quality", code("poor"), ""},
		{"valid follow-up that is enabled", with(bestBase(), map[string]questionnaire.Answer{"training_load": code("heavy")}), "training_soreness", code("severe"), ""},
		{"valid integer at the minimum", with(bestBase(), map[string]questionnaire.Answer{"sleep_quality": code("poor")}), "sleep_hours", num(3), ""},
		{"valid integer at the maximum", with(bestBase(), map[string]questionnaire.Answer{"sleep_quality": code("poor")}), "sleep_hours", num(12), ""},
		{"re-answering a pinned follow-up", with(stressWeakest, map[string]questionnaire.Answer{"stress_sources": code("rare")}), "stress_sources", code("constant"), ""},

		{"unknown question", nil, "nope", code("good"), questionnaire.ErrUnknownQuestion},
		{"follow-up that is not enabled", bestBase(), "sleep_hours", num(7), questionnaire.ErrQuestionNotEnabled},
		{"follow-up that lost its domain's allocation", with(bestBase(), map[string]questionnaire.Answer{"energy": code("low"), "wellbeing_mood": code("poor"), "wellbeing_social": code("isolated")}), "wellbeing_hobbies", code("rarely"), questionnaire.ErrQuestionNotEnabled},
		{"second question of a domain once its first is answered", with(bestBase(), map[string]questionnaire.Answer{"sleep_quality": code("poor"), "sleep_hours": num(5)}), "sleep_screen", code("some"), ""},

		{"both code and integer", nil, "sleep_quality", both, questionnaire.ErrInvalidAnswer},
		{"neither code nor integer", nil, "sleep_quality", questionnaire.Answer{}, questionnaire.ErrInvalidAnswer},
		{"integer for a choice", nil, "sleep_quality", num(1), questionnaire.ErrInvalidAnswer},
		{"code for an integer", with(bestBase(), map[string]questionnaire.Answer{"sleep_quality": code("poor")}), "sleep_hours", code("good"), questionnaire.ErrInvalidAnswer},
		{"code that is not an option", nil, "sleep_quality", code("excellent"), questionnaire.ErrInvalidAnswer},
		{"integer below the range", with(bestBase(), map[string]questionnaire.Answer{"sleep_quality": code("poor")}), "sleep_hours", num(2), questionnaire.ErrInvalidAnswer},
		{"integer above the range", with(bestBase(), map[string]questionnaire.Answer{"sleep_quality": code("poor")}), "sleep_hours", num(13), questionnaire.ErrInvalidAnswer},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := questionnaire.ValidateAnswer(q, tc.answers, tc.linkID, tc.answer)
			if tc.want == "" {
				if err != nil {
					t.Fatalf("want no error, got %v", err)
				}
				return
			}
			var answerErr *questionnaire.AnswerError
			if !errors.As(err, &answerErr) {
				t.Fatalf("want *AnswerError, got %T (%v)", err, err)
			}
			if answerErr.Code != tc.want || answerErr.LinkID != tc.linkID {
				t.Fatalf("got code %q linkId %q, want %q %q", answerErr.Code, answerErr.LinkID, tc.want, tc.linkID)
			}
			if answerErr.Error() == "" || answerErr.Message == "" {
				t.Fatal("error needs a message")
			}
		})
	}
}

func TestApplySetsAnswersWithoutMutatingTheInput(t *testing.T) {
	q := load(t)
	input := map[string]questionnaire.Answer{"sleep_quality": code("good")}
	got, err := questionnaire.Apply(q, input, "sleep_quality", code("fair"))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]questionnaire.Answer{"sleep_quality": code("fair")}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	if len(input) != 1 {
		t.Fatal("Apply mutated its input")
	}
}

func TestApplyEditingAnEarlierAnswerPrunesWhatItDisables(t *testing.T) {
	q := load(t)
	answers := with(stressWeakest, map[string]questionnaire.Answer{
		"training_load":     code("heavy"),
		"training_soreness": code("severe"),
		"stress_sources":    code("constant"),
	})

	got, err := questionnaire.Apply(q, answers, "training_load", code("light"))
	if err != nil {
		t.Fatalf("editing an earlier answer must be allowed, got %v", err)
	}
	if _, ok := got["training_soreness"]; ok {
		t.Fatal("soreness should be pruned once training_load no longer enables it")
	}
	if _, ok := got["stress_sources"]; !ok {
		t.Fatal("stress_sources is still enabled and must be kept")
	}
	if got["training_load"].Code == nil || *got["training_load"].Code != "light" {
		t.Fatal("the edited answer was not stored")
	}
	if _, ok := answers["training_soreness"]; !ok {
		t.Fatal("the input map was modified")
	}
}

func TestApplyEditingAParentPrunesItsChildren(t *testing.T) {
	q := load(t)
	answers := with(bestBase(), map[string]questionnaire.Answer{
		"sleep_quality": code("poor"),
		"sleep_hours":   num(5),
		"sleep_screen":  code("lots"),
	})
	got, err := questionnaire.Apply(q, answers, "sleep_hours", num(9))
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := got["sleep_screen"]; ok {
		t.Fatal("sleep_screen should be pruned when sleep_hours >= 6")
	}
	if _, ok := got["sleep_hours"]; !ok {
		t.Fatal("sleep_hours should be kept")
	}
}

func TestApplyRejectsWithoutChangingAnything(t *testing.T) {
	q := load(t)
	input := bestBase()
	got, err := questionnaire.Apply(q, input, "sleep_hours", num(7))
	if err == nil || got != nil {
		t.Fatalf("want nil map and an error, got %v, %v", got, err)
	}
}
