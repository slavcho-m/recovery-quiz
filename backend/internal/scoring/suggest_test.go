package scoring_test

import (
	"encoding/json"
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

func TestSuggestionRankingAndTheTwoPerDomainCap(t *testing.T) {
	q, s := load(t)
	// Training is 0/12 (weakest) and stress 4/12 (next). Five rules fire:
	// three in training (priority 10, 5, 3) and two in stress. Without the
	// cap the top three would all be training. With it, training keeps two
	// and the ranking carries on with the first stress rule.
	answers := session(t, q, map[string]questionnaire.Answer{
		"training_load": code("overreaching"), "training_soreness": code("severe"), "training_lighter": code("much"),
		"stress_level": code("high_stress"), "stress_sources": code("constant"), "stress_support": code("yes"),
	})
	got, err := scoring.Score(q, s, answers)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"training_deload", "training_soreness_rest", "stress_unwind"}
	if !reflect.DeepEqual(ids(got.Suggestions), want) {
		t.Fatalf("got %v, want %v", ids(got.Suggestions), want)
	}
}

func TestSuggestionPriorityWithinADomainAndTheCap(t *testing.T) {
	q, s := load(t)
	// Three sleep rules fire (priorities 20, 15, 10). Only two may be shown,
	// the two with the highest priority; nothing else fires, and two
	// suggestions are already enough, so no maintain rule is added.
	answers := session(t, q, map[string]questionnaire.Answer{
		"sleep_quality": code("poor"), "sleep_hours": num(5), "sleep_screen": code("lots"),
	})
	got, err := scoring.Score(q, s, answers)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"sleep_more_hours", "sleep_screen_rule"}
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

func TestSuggestionCarriesTheRulesEvidence(t *testing.T) {
	q, s := load(t)

	t.Run("a rule with evidence", func(t *testing.T) {
		answers := session(t, q, map[string]questionnaire.Answer{"sleep_quality": code("poor"), "sleep_hours": num(5), "sleep_screen": code("lots")})
		got, err := scoring.Score(q, s, answers)
		if err != nil {
			t.Fatal(err)
		}
		want := []string{"Synthetic fixture rule, not real advice."}
		if !reflect.DeepEqual(got.Suggestions[0].Evidence, want) {
			t.Fatalf("got %v, want %v", got.Suggestions[0].Evidence, want)
		}
	})

	t.Run("a rule without evidence gives an empty array, not null", func(t *testing.T) {
		answers := session(t, q, map[string]questionnaire.Answer{"sleep_regularity": code("irregular")})
		got, err := scoring.Score(q, s, answers)
		if err != nil {
			t.Fatal(err)
		}
		if got.Suggestions[0].RuleID != "sleep_fixed_times" || got.Suggestions[0].Evidence == nil || len(got.Suggestions[0].Evidence) != 0 {
			t.Fatalf("unexpected suggestion %+v", got.Suggestions[0])
		}
		raw, _ := json.Marshal(got.Suggestions[0])
		if !json.Valid(raw) || !contains(string(raw), `"evidence":[]`) {
			t.Fatalf("evidence must marshal as []: %s", raw)
		}
	})

	t.Run("the result does not alias the configuration", func(t *testing.T) {
		answers := session(t, q, map[string]questionnaire.Answer{"sleep_quality": code("poor"), "sleep_hours": num(5), "sleep_screen": code("lots")})
		got, _ := scoring.Score(q, s, answers)
		got.Suggestions[0].Evidence[0] = "changed"
		if s.Rules[1].Evidence[0] == "changed" {
			t.Fatal("changing a result changed the scoring configuration")
		}
	})
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

func TestSuggestionShowsOnlyTheConditionsThatFired(t *testing.T) {
	q, s := load(t)
	// sleep_wind_down is "any of: poor, fair". Only "fair" is true.
	answers := session(t, q, map[string]questionnaire.Answer{"sleep_quality": code("fair")})
	got, err := scoring.Score(q, s, answers)
	if err != nil {
		t.Fatal(err)
	}
	want := []scoring.TriggerAnswer{{LinkID: "sleep_quality", QuestionText: "How well have you slept recently?", AnswerDisplay: "Fairly well"}}
	if len(got.Suggestions) == 0 || got.Suggestions[0].RuleID != "sleep_wind_down" ||
		!reflect.DeepEqual(got.Suggestions[0].TriggeredBy, want) {
		t.Fatalf("unexpected suggestions %+v", got.Suggestions)
	}
}

func TestSuggestionAllBehaviourShowsEveryCondition(t *testing.T) {
	q, s := load(t)
	answers := session(t, q, map[string]questionnaire.Answer{
		"energy": code("low"), "wellbeing_mood": code("poor"), "wellbeing_social": code("isolated"),
	})
	got, err := scoring.Score(q, s, answers)
	if err != nil {
		t.Fatal(err)
	}
	if got.Suggestions[0].RuleID != "wellbeing_energy" {
		t.Fatalf("wellbeing is the weakest domain, want wellbeing_energy first, got %v", ids(got.Suggestions))
	}
	want := []scoring.TriggerAnswer{
		{LinkID: "energy", QuestionText: "How is your energy during the day?", AnswerDisplay: "Low"},
		{LinkID: "wellbeing_mood", QuestionText: "How would you describe your mood?", AnswerDisplay: "Poor"},
	}
	if !reflect.DeepEqual(got.Suggestions[0].TriggeredBy, want) {
		t.Fatalf("got %+v, want %+v", got.Suggestions[0].TriggeredBy, want)
	}
}

func TestMaintainRulesFillUpToTwo(t *testing.T) {
	q, s := load(t)

	t.Run("nothing fired: two maintain rules, ties in domain order", func(t *testing.T) {
		got, err := scoring.Score(q, s, session(t, q, nil))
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
			{LinkID: "sleep_bedtime", QuestionText: "How often do you go to bed later than you meant to?", AnswerDisplay: "Never"},
		}
		if !reflect.DeepEqual(got.Suggestions[0].TriggeredBy, want) {
			t.Fatalf("got %+v, want %+v", got.Suggestions[0].TriggeredBy, want)
		}
	})

	t.Run("one fired: one maintain rule from another domain, weakest first", func(t *testing.T) {
		// Only sleep_wind_down fires. Stress (11/12 = 91.7) is weaker than
		// training and wellbeing (100), so the maintain rule comes from
		// stress: not from sleep (already covered) and not from training.
		answers := session(t, q, map[string]questionnaire.Answer{"sleep_quality": code("fair"), "stress_level": code("manageable")})
		got, err := scoring.Score(q, s, answers)
		if err != nil {
			t.Fatal(err)
		}
		if want := []string{"sleep_wind_down", "maintain_stress"}; !reflect.DeepEqual(ids(got.Suggestions), want) {
			t.Fatalf("got %v, want %v", ids(got.Suggestions), want)
		}
	})
}

func TestSuggestionsAreDeterministic(t *testing.T) {
	q, s := load(t)
	answers := session(t, q, map[string]questionnaire.Answer{"sleep_quality": code("poor"), "sleep_hours": num(5), "sleep_screen": code("lots")})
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
