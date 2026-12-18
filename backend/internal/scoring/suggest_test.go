package scoring_test

import (
	"reflect"
	"testing"

	"github.com/slavcho-m/recovery-quiz/backend/internal/questionnaire"
	"github.com/slavcho-m/recovery-quiz/backend/internal/scoring"
)

func ids(suggestions []scoring.Suggestion) []string {
	out := []string{}
	for _, s := range suggestions {
		out = append(out, s.RuleID)
	}
	return out
}

func TestSuggestionRankingAndCap(t *testing.T) {
	q, s := load(t)
	// Domain scores: training 25, stress 25 (tie: training first in Domains),
	// sleep 50, wellbeing 100. Five rules fire; the top three are kept:
	// training by priority (10, then 5), then the first stress rule.
	answers := with(bestBase(), map[string]questionnaire.Answer{
		"sleep_quality": code("very_poor"), "training_load": code("overreaching"), "stress_level": code("high_stress"),
		"training_soreness": code("moderate"), "stress_sources": code("frequent"),
	})
	got, err := scoring.Score(q, s, answerThrough(t, q, answers))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"training_deload", "training_soreness_rest", "stress_unwind"}
	if !reflect.DeepEqual(ids(got.Suggestions), want) {
		t.Fatalf("got %v, want %v", ids(got.Suggestions), want)
	}
}

func TestSuggestionPriorityWithinADomain(t *testing.T) {
	q, s := load(t)
	// Both sleep rules fire; sleep_more_hours has the higher priority (20).
	answers := with(bestBase(), map[string]questionnaire.Answer{
		"sleep_quality": code("very_poor"), "sleep_hours": num(5), "sleep_screen": code("lots"),
	})
	got, err := scoring.Score(q, s, answerThrough(t, q, answers))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"sleep_more_hours", "sleep_wind_down"}
	if !reflect.DeepEqual(ids(got.Suggestions), want) {
		t.Fatalf("got %v, want %v", ids(got.Suggestions), want)
	}
	// An integer answer is shown as the number.
	trigger := got.Suggestions[0].TriggeredBy
	wantTrigger := []scoring.TriggerAnswer{{LinkID: "sleep_hours", QuestionText: "How many hours do you sleep on a typical night?", AnswerDisplay: "5"}}
	if !reflect.DeepEqual(trigger, wantTrigger) {
		t.Fatalf("got %+v, want %+v", trigger, wantTrigger)
	}
}

func TestSuggestionShowsOnlyTheConditionsThatFired(t *testing.T) {
	q, s := load(t)
	// sleep_wind_down is "any of: very_poor, poor". Only "poor" is true.
	answers := with(bestBase(), map[string]questionnaire.Answer{"sleep_quality": code("poor")})
	got, err := scoring.Score(q, s, answers)
	if err != nil {
		t.Fatal(err)
	}
	want := []scoring.TriggerAnswer{{LinkID: "sleep_quality", QuestionText: "How well have you slept recently?", AnswerDisplay: "Poorly"}}
	if len(got.Suggestions) == 0 || got.Suggestions[0].RuleID != "sleep_wind_down" ||
		!reflect.DeepEqual(got.Suggestions[0].TriggeredBy, want) {
		t.Fatalf("unexpected suggestions %+v", got.Suggestions)
	}
}

func TestSuggestionAllBehaviourShowsEveryCondition(t *testing.T) {
	q, s := load(t)
	answers := with(bestBase(), map[string]questionnaire.Answer{
		"energy": code("low"), "mood": code("poor"), "wellbeing_social": code("isolated"),
	})
	got, err := scoring.Score(q, s, answerThrough(t, q, answers))
	if err != nil {
		t.Fatal(err)
	}
	if got.Suggestions[0].RuleID != "wellbeing_energy" {
		t.Fatalf("wellbeing is the weakest domain, want wellbeing_energy first, got %v", ids(got.Suggestions))
	}
	want := []scoring.TriggerAnswer{
		{LinkID: "energy", QuestionText: "How is your energy during the day?", AnswerDisplay: "Low"},
		{LinkID: "mood", QuestionText: "How would you describe your mood?", AnswerDisplay: "Poor"},
	}
	if !reflect.DeepEqual(got.Suggestions[0].TriggeredBy, want) {
		t.Fatalf("got %+v, want %+v", got.Suggestions[0].TriggeredBy, want)
	}
}

func TestMaintainRulesFillUpToTwo(t *testing.T) {
	q, s := load(t)

	t.Run("nothing fired: two maintain rules, ties in domain order", func(t *testing.T) {
		got, err := scoring.Score(q, s, bestBase())
		if err != nil {
			t.Fatal(err)
		}
		if want := []string{"maintain_sleep", "maintain_training"}; !reflect.DeepEqual(ids(got.Suggestions), want) {
			t.Fatalf("got %v, want %v", ids(got.Suggestions), want)
		}
		// A maintain rule shows the domain's answered scored questions.
		want := []scoring.TriggerAnswer{
			{LinkID: "sleep_quality", QuestionText: "How well have you slept recently?", AnswerDisplay: "Very well"},
			{LinkID: "sleep_regularity", QuestionText: "How regular are your bed and wake times?", AnswerDisplay: "Regular"},
		}
		if !reflect.DeepEqual(got.Suggestions[0].TriggeredBy, want) {
			t.Fatalf("got %+v, want %+v", got.Suggestions[0].TriggeredBy, want)
		}
	})

	t.Run("one fired: one maintain rule from another domain, weakest first", func(t *testing.T) {
		// Only sleep_wind_down fires. Stress (3/4 = 75) is weaker than the
		// others (100), so the maintain rule comes from stress, not sleep
		// (already covered) and not training.
		answers := with(bestBase(), map[string]questionnaire.Answer{"sleep_quality": code("poor"), "stress_level": code("manageable")})
		got, err := scoring.Score(q, s, answers)
		if err != nil {
			t.Fatal(err)
		}
		if want := []string{"sleep_wind_down", "maintain_stress"}; !reflect.DeepEqual(ids(got.Suggestions), want) {
			t.Fatalf("got %v, want %v", ids(got.Suggestions), want)
		}
	})

	t.Run("two fired: no maintain rule", func(t *testing.T) {
		answers := with(bestBase(), map[string]questionnaire.Answer{"sleep_quality": code("very_poor"), "sleep_hours": num(5), "sleep_screen": code("lots")})
		got, err := scoring.Score(q, s, answers)
		if err != nil {
			t.Fatal(err)
		}
		if len(got.Suggestions) != 2 {
			t.Fatalf("got %v", ids(got.Suggestions))
		}
	})
}

func TestSuggestionsAreDeterministic(t *testing.T) {
	q, s := load(t)
	answers := with(bestBase(), map[string]questionnaire.Answer{"sleep_quality": code("poor")})
	first, err := scoring.Score(q, s, answers)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 50; i++ {
		again, _ := scoring.Score(q, s, answers)
		if !reflect.DeepEqual(first, again) {
			t.Fatal("scoring the same answers gave a different result")
		}
	}
}
