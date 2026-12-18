package questionnaire_test

import (
	"reflect"
	"testing"

	"github.com/slavcho-m/recovery-quiz/backend/internal/questionnaire"
)

// followUpsOf returns the plan with the six base ids stripped, so the cases below
// read as "which follow-ups were chosen, in order".
func followUpsOf(t *testing.T, q questionnaire.Questionnaire, answers map[string]questionnaire.Answer) []string {
	t.Helper()
	plan := questionnaire.Plan(q, answers)
	if !reflect.DeepEqual(plan[:len(baseIDs)], baseIDs) {
		t.Fatalf("plan must start with the base items in order, got %v", plan)
	}
	return plan[len(baseIDs):]
}

func TestPlanBaseOnlyWhenNothingIsEnabled(t *testing.T) {
	q := load(t)
	if got := followUpsOf(t, q, bestBase()); len(got) != 0 {
		t.Fatalf("want no follow-ups, got %v", got)
	}
}

func TestPlanWithNoAnswersIsJustTheBaseItems(t *testing.T) {
	q := load(t)
	if got := questionnaire.Plan(q, nil); !reflect.DeepEqual(got, baseIDs) {
		t.Fatalf("got %v", got)
	}
}

// weakest: three domains have an enabled follow-up, but only two slots exist.
// Strengths (base only): training 0/4, stress 0/4, sleep 4/8, wellbeing 8/8.
var weakestBase = with(bestBase(), map[string]questionnaire.Answer{
	"sleep_quality": code("very_poor"),
	"training_load": code("overreaching"),
	"stress_level":  code("high_stress"),
})

func TestPlanRoundRobinsWeakestDomainFirstAndTiesByDomainOrder(t *testing.T) {
	q := load(t)
	got := followUpsOf(t, q, weakestBase)
	// training and stress tie at 0, training comes first in Domains. sleep is
	// next weakest but loses the cap of 2.
	want := []string{"training_soreness", "stress_sources"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestPlanKeepsAnsweredFollowUpsPinned(t *testing.T) {
	q := load(t)
	// sleep_hours is answered, so it keeps its slot even though sleep is not
	// the weakest domain; the other slot goes to the weakest candidate.
	answers := with(weakestBase, map[string]questionnaire.Answer{"sleep_hours": num(8)})
	got := followUpsOf(t, q, answers)
	want := []string{"sleep_hours", "training_soreness"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestPlanDropsAFollowUpWhenAnEditDisablesIt(t *testing.T) {
	q := load(t)
	answers := with(weakestBase, map[string]questionnaire.Answer{
		"training_soreness": code("severe"),
		"stress_sources":    code("constant"),
	})
	answers["training_load"] = code("light") // soreness no longer enabled
	got := followUpsOf(t, q, answers)
	// stress_sources stays pinned; the freed slot goes to sleep_hours.
	want := []string{"stress_sources", "sleep_hours"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestPlanNestedFollowUpAppearsOnceItsParentIsAnswered(t *testing.T) {
	q := load(t)
	// Only sleep follow-ups are enabled here.
	base := with(bestBase(), map[string]questionnaire.Answer{"sleep_quality": code("very_poor")})

	if got := followUpsOf(t, q, base); !reflect.DeepEqual(got, []string{"sleep_hours"}) {
		t.Fatalf("before the parent is answered: got %v", got)
	}

	short := with(base, map[string]questionnaire.Answer{"sleep_hours": num(5)})
	if got := followUpsOf(t, q, short); !reflect.DeepEqual(got, []string{"sleep_hours", "sleep_screen"}) {
		t.Fatalf("short sleeper: got %v", got)
	}

	long := with(base, map[string]questionnaire.Answer{"sleep_hours": num(8)})
	if got := followUpsOf(t, q, long); !reflect.DeepEqual(got, []string{"sleep_hours"}) {
		t.Fatalf("enough sleep: got %v", got)
	}
}

func TestPlanNeverExceedsTheFollowUpCap(t *testing.T) {
	q := load(t)
	// Every follow-up is answered and enabled: the cap still wins.
	answers := with(weakestBase, map[string]questionnaire.Answer{
		"energy":            code("low"),
		"mood":              code("poor"),
		"sleep_hours":       num(5),
		"sleep_screen":      code("lots"),
		"training_soreness": code("severe"),
		"wellbeing_social":  code("isolated"),
		"stress_sources":    code("constant"),
	})
	if got := followUpsOf(t, q, answers); len(got) != q.FollowUps.Max {
		t.Fatalf("got %d follow-ups (%v), want %d", len(got), got, q.FollowUps.Max)
	}
}

func TestPlanIsDeterministic(t *testing.T) {
	q := load(t)
	first := questionnaire.Plan(q, weakestBase)
	for i := 0; i < 20; i++ {
		if got := questionnaire.Plan(q, weakestBase); !reflect.DeepEqual(got, first) {
			t.Fatalf("plan changed between calls: %v vs %v", first, got)
		}
	}
}

func TestNext(t *testing.T) {
	q := load(t)

	if id, done := questionnaire.Next(q, nil); id != "sleep_quality" || done {
		t.Fatalf("empty answers: got %q, %v", id, done)
	}

	partial := map[string]questionnaire.Answer{"sleep_quality": code("good"), "sleep_regularity": code("regular")}
	if id, done := questionnaire.Next(q, partial); id != "training_load" || done {
		t.Fatalf("partial: got %q, %v", id, done)
	}

	if id, done := questionnaire.Next(q, weakestBase); id != "training_soreness" || done {
		t.Fatalf("after base: got %q, %v", id, done)
	}

	if id, done := questionnaire.Next(q, bestBase()); id != "" || !done {
		t.Fatalf("complete: got %q, %v", id, done)
	}
}

func TestPrune(t *testing.T) {
	q := load(t)

	t.Run("removes answers to questions that are not planned", func(t *testing.T) {
		answers := with(bestBase(), map[string]questionnaire.Answer{
			"training_soreness": code("severe"), // training_load is light: not enabled
			"ghost":             code("x"),
			"energy":            {}, // empty counts as unanswered
		})
		got := questionnaire.Prune(q, answers)
		want := with(bestBase(), nil)
		delete(want, "energy")
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("got %v, want %v", got, want)
		}
	})

	t.Run("does not modify its input", func(t *testing.T) {
		answers := with(bestBase(), map[string]questionnaire.Answer{"ghost": code("x")})
		before := len(answers)
		questionnaire.Prune(q, answers)
		if len(answers) != before {
			t.Fatal("Prune mutated the input map")
		}
	})

	t.Run("a disabled parent takes its children with it", func(t *testing.T) {
		// sleep_screen only exists because sleep_hours < 6, which only exists
		// because of the poor sleep answers. With both base answers fixed,
		// neither follow-up may survive.
		answers := with(bestBase(), map[string]questionnaire.Answer{
			"sleep_hours":  num(5),
			"sleep_screen": code("lots"),
		})
		got := questionnaire.Prune(q, answers)
		if _, ok := got["sleep_hours"]; ok {
			t.Fatal("sleep_hours should be pruned")
		}
		if _, ok := got["sleep_screen"]; ok {
			t.Fatal("sleep_screen should be pruned together with its parent")
		}
	})
}
