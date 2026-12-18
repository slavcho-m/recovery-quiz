package questionnaire_test

import (
	"reflect"
	"testing"

	"github.com/slavcho-m/recovery-quiz/backend/internal/questionnaire"
)

// followUpsOf returns the plan with the base ids stripped, so the cases below
// read as "which follow-ups were chosen, in order".
func followUpsOf(t *testing.T, q questionnaire.Questionnaire, answers map[string]questionnaire.Answer) []string {
	t.Helper()
	plan := questionnaire.Plan(q, answers)
	if !reflect.DeepEqual(plan[:len(baseIDs)], baseIDs) {
		t.Fatalf("plan must start with the base items in order, got %v", plan)
	}
	return plan[len(baseIDs):]
}

// inDomain keeps the ids that belong to the domain, in their order.
func inDomain(t *testing.T, q questionnaire.Questionnaire, ids []string, domain string) []string {
	t.Helper()
	out := []string{}
	for _, id := range ids {
		item, ok := q.Item(id)
		if !ok {
			t.Fatalf("plan contains unknown item %q", id)
		}
		if item.Domain == domain {
			out = append(out, id)
		}
	}
	return out
}

func TestPlanWithNoAnswersIsJustTheBaseItemsAndOneFollowUpPerDomain(t *testing.T) {
	q := load(t)
	// Nothing answered: every domain counts as full marks, so the domain
	// order is the Domains order. Only first-level follow-ups can be enabled
	// by an answered base item, and none is answered, so the plan is the
	// base items alone.
	if got := questionnaire.Plan(q, nil); !reflect.DeepEqual(got, baseIDs) {
		t.Fatalf("got %v", got)
	}
}

func TestPlanAfterTheBaseAnswersFollowsDomainOrderWhenAllAreEqual(t *testing.T) {
	q := load(t)
	// Every domain is at full marks: ties keep the Domains order. Each domain
	// has only its first follow-up enabled, because the second one needs the
	// first to be answered.
	want := []string{"sleep_regularity", "training_rest", "wellbeing_mood", "stress_switch_off"}
	if got := followUpsOf(t, q, bestBase()); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

// stressWeakest: stress 0/4, sleep 2/4, the other two full marks. Weakest
// first: stress, sleep, training, wellbeing.
var stressWeakest = with(bestBase(), map[string]questionnaire.Answer{
	"sleep_quality": code("fair"),
	"stress_level":  code("high_stress"),
})

func TestPlanIsDomainMajorWeakestFirst(t *testing.T) {
	q := load(t)

	tests := []struct {
		name    string
		answers map[string]questionnaire.Answer
		want    []string
	}{
		{
			name:    "nothing answered past the base",
			answers: stressWeakest,
			want:    []string{"stress_sources", "sleep_hours", "training_rest", "wellbeing_mood"},
		},
		{
			// The second question of the weakest domain comes right after its
			// first, before the next domain starts.
			name:    "the weakest domain's second question comes before the next domain",
			answers: with(stressWeakest, map[string]questionnaire.Answer{"stress_sources": code("frequent")}),
			want:    []string{"stress_sources", "stress_support", "sleep_hours", "training_rest", "wellbeing_mood"},
		},
		{
			name: "the next domain follows once the weakest is complete",
			answers: with(stressWeakest, map[string]questionnaire.Answer{
				"stress_sources": code("frequent"), "stress_support": code("sometimes"), "sleep_hours": num(5),
			}),
			want: []string{"stress_sources", "stress_support", "sleep_hours", "sleep_screen", "training_rest", "wellbeing_mood"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := followUpsOf(t, q, tc.answers); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestPlanBreaksTiesByDomainOrder(t *testing.T) {
	q := load(t)
	// sleep and training are both at 0/4: sleep comes first in Domains.
	answers := with(bestBase(), map[string]questionnaire.Answer{
		"sleep_quality": code("poor"), "training_load": code("overreaching"),
	})
	want := []string{"sleep_hours", "training_soreness", "wellbeing_mood", "stress_switch_off"}
	if got := followUpsOf(t, q, answers); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestPlanRanksFromBaseAnswersOnly(t *testing.T) {
	q := load(t)
	// Answering follow-ups with the worst answers must not move the ranking:
	// stress stays first even though sleep's follow-up answers are terrible.
	answers := with(stressWeakest, map[string]questionnaire.Answer{
		"sleep_hours": num(5), "sleep_screen": code("lots"),
	})
	got := followUpsOf(t, q, answers)
	if got[0] != "stress_sources" {
		t.Fatalf("the ranking moved after follow-up answers: %v", got)
	}
}

func TestPlanKeepsAnsweredFollowUpsPinnedAcrossDomains(t *testing.T) {
	q := load(t)
	// Answers in two domains: each stays pinned in its own domain's block,
	// and the blocks follow the domain ranking (stress, then sleep).
	answers := with(stressWeakest, map[string]questionnaire.Answer{
		"sleep_hours": num(5), "stress_sources": code("constant"),
	})
	want := []string{"stress_sources", "stress_support", "sleep_hours", "sleep_screen", "training_rest", "wellbeing_mood"}
	if got := followUpsOf(t, q, answers); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}

	// An answered later-defined follow-up keeps its slot ahead of a fill: in
	// sleep, sleep_caffeine (answered) is pinned first, then the fill picks.
	pinned := with(bestBase(), map[string]questionnaire.Answer{
		"sleep_quality": code("fair"), "sleep_hours": num(8), "sleep_caffeine": code("evening"),
	})
	if got := inDomain(t, q, followUpsOf(t, q, pinned), "sleep"); !reflect.DeepEqual(got, []string{"sleep_hours", "sleep_caffeine"}) {
		t.Fatalf("got %v", got)
	}
}

func TestPlanDropsAFollowUpWhenAnEditDisablesIt(t *testing.T) {
	q := load(t)
	answers := with(stressWeakest, map[string]questionnaire.Answer{
		"stress_sources": code("constant"), "stress_support": code("yes"),
	})
	if got := inDomain(t, q, followUpsOf(t, q, answers), "stress"); !reflect.DeepEqual(got, []string{"stress_sources", "stress_support"}) {
		t.Fatalf("before the edit: got %v", got)
	}

	// stress_level becomes low: both answered follow-ups are disabled (the
	// child went with its parent) and the slots refill from the new state.
	answers["stress_level"] = code("low")
	got := followUpsOf(t, q, answers)
	want := []string{"sleep_hours", "training_rest", "wellbeing_mood", "stress_switch_off"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("after the edit: got %v, want %v", got, want)
	}
}

func TestPlanNestedFollowUpAppearsOnceItsParentIsAnswered(t *testing.T) {
	q := load(t)
	base := with(bestBase(), map[string]questionnaire.Answer{"sleep_quality": code("poor")})
	sleep := func(extra map[string]questionnaire.Answer) []string {
		return inDomain(t, q, followUpsOf(t, q, with(base, extra)), "sleep")
	}

	if got := sleep(nil); !reflect.DeepEqual(got, []string{"sleep_hours"}) {
		t.Fatalf("before the parent is answered: got %v", got)
	}
	if got := sleep(map[string]questionnaire.Answer{"sleep_hours": num(5)}); !reflect.DeepEqual(got, []string{"sleep_hours", "sleep_screen"}) {
		t.Fatalf("short sleeper: got %v", got)
	}
	if got := sleep(map[string]questionnaire.Answer{"sleep_hours": num(8)}); !reflect.DeepEqual(got, []string{"sleep_hours", "sleep_caffeine"}) {
		t.Fatalf("enough sleep: got %v", got)
	}
}

func TestPlanNeverExceedsPerDomain(t *testing.T) {
	q := load(t)
	// Every follow-up the answers could enable is answered: the per-domain
	// allocation still wins, in every domain.
	answers := with(bestBase(), map[string]questionnaire.Answer{
		"energy": code("low"), "sleep_quality": code("poor"), "training_load": code("heavy"), "stress_level": code("elevated"),
		"sleep_hours": num(5), "sleep_screen": code("lots"),
		"training_soreness": code("severe"), "training_lighter": code("much"),
		"wellbeing_mood": code("poor"), "wellbeing_social": code("isolated"), "wellbeing_hobbies": code("rarely"),
		"stress_sources": code("constant"), "stress_support": code("yes"),
	})
	got := followUpsOf(t, q, answers)
	if len(got) != q.FollowUps.PerDomain*len(q.Domains) {
		t.Fatalf("got %d follow-ups (%v), want %d", len(got), got, q.FollowUps.PerDomain*len(q.Domains))
	}
	// wellbeing has three enabled and answered; definition order keeps the first two.
	if got := inDomain(t, q, got, "wellbeing"); !reflect.DeepEqual(got, []string{"wellbeing_mood", "wellbeing_social"}) {
		t.Fatalf("got %v", got)
	}
}

func TestPlanIsDeterministic(t *testing.T) {
	q := load(t)
	first := questionnaire.Plan(q, stressWeakest)
	for i := 0; i < 20; i++ {
		if got := questionnaire.Plan(q, stressWeakest); !reflect.DeepEqual(got, first) {
			t.Fatalf("plan changed between calls: %v vs %v", first, got)
		}
	}
}

func TestNext(t *testing.T) {
	q := load(t)

	if id, done := questionnaire.Next(q, nil); id != "sleep_quality" || done {
		t.Fatalf("empty answers: got %q, %v", id, done)
	}

	partial := map[string]questionnaire.Answer{"sleep_quality": code("good"), "training_load": code("light")}
	if id, done := questionnaire.Next(q, partial); id != "energy" || done {
		t.Fatalf("partial: got %q, %v", id, done)
	}

	if id, done := questionnaire.Next(q, stressWeakest); id != "stress_sources" || done {
		t.Fatalf("after base: got %q, %v", id, done)
	}

	if id, done := questionnaire.Next(q, bestFull()); id != "" || !done {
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
		// because sleep_quality is not good. With sleep_quality good, neither
		// follow-up may survive.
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
