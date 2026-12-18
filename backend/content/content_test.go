package content_test

import (
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/slavcho-m/recovery-quiz/backend/content"
	"github.com/slavcho-m/recovery-quiz/backend/internal/questionnaire"
	"github.com/slavcho-m/recovery-quiz/backend/internal/scoring"
)

// update regenerates the golden files: go test ./content -update
var update = flag.Bool("update", false, "rewrite the golden files in testdata/golden")

func code(s string) questionnaire.Answer { return questionnaire.Answer{Code: &s} }

func load(t testing.TB) (questionnaire.Questionnaire, scoring.Scoring) {
	t.Helper()
	q, s, err := content.Load()
	if err != nil {
		t.Fatal(err)
	}
	return q, s
}

func TestLoadSucceedsOnTheRealFiles(t *testing.T) {
	q, s := load(t)
	if len(q.Items) != 33 {
		t.Fatalf("want 33 items (4 openers + 29 follow-ups), got %d", len(q.Items))
	}
	if q.URL != "https://quiz.mickovski.com/fhir/Questionnaire/recovery" || q.Version != "1.0.0" || q.Name != "RecoveryQuiz" ||
		q.Title != "Recovery Quiz" || q.Status != questionnaire.StatusActive {
		t.Fatalf("unexpected header: %+v", q)
	}
	if !reflect.DeepEqual(q.Domains, []string{"sleep", "training", "wellbeing", "stress"}) {
		t.Fatalf("domains: %v", q.Domains)
	}
	if q.FollowUps.PerDomain != 2 || q.PathBounds != (questionnaire.PathBounds{Min: 12, Max: 12}) {
		t.Fatalf("flow: %+v %+v", q.FollowUps, q.PathBounds)
	}
	if s.Version != "1.0.0" || len(s.Rules) != 33 || len(s.MaintainRules) != 4 || len(s.Bands) != 4 {
		t.Fatalf("scoring: version %s, %d rules, %d maintain rules, %d bands", s.Version, len(s.Rules), len(s.MaintainRules), len(s.Bands))
	}
	for domain, weight := range s.Weights {
		if weight != 1 {
			t.Fatalf("weight of %s is %d, want equal weights of 1", domain, weight)
		}
	}
}

func TestEveryOpenerIsScoredAndEveryItemIsScoredOutOfFour(t *testing.T) {
	q, _ := load(t)
	for _, item := range q.Items {
		if !item.Scored || item.MaxPoints() != 4 {
			t.Errorf("%s: want a scored item with a best option worth 4, got scored=%v max=%d", item.LinkID, item.Scored, item.MaxPoints())
		}
		if item.Type != questionnaire.TypeChoice {
			t.Errorf("%s: want a choice item", item.LinkID)
		}
	}
}

// bestAnswers gives the best option (the first one with the top points) of
// every item, so a persona only overrides what makes it different.
func bestAnswers(q questionnaire.Questionnaire) map[string]questionnaire.Answer {
	out := map[string]questionnaire.Answer{}
	for _, item := range q.Items {
		best := item.AnswerOptions[0]
		for _, option := range item.AnswerOptions {
			if *option.OrdinalValue > *best.OrdinalValue {
				best = option
			}
		}
		out[item.LinkID] = code(best.Code)
	}
	return out
}

// play answers whatever the flow asks, from given, and returns the answers
// and the order the questions were asked in.
func play(t testing.TB, q questionnaire.Questionnaire, given map[string]questionnaire.Answer) (map[string]questionnaire.Answer, []string) {
	t.Helper()
	answers := map[string]questionnaire.Answer{}
	var asked []string
	for {
		id, done := questionnaire.Next(q, answers)
		if done {
			return answers, asked
		}
		a, ok := given[id]
		if !ok {
			t.Fatalf("the flow asked %q but the test gave no answer for it (asked so far: %v)", id, asked)
		}
		var err error
		if answers, err = questionnaire.Apply(q, answers, id, a); err != nil {
			t.Fatal(err)
		}
		asked = append(asked, id)
		if len(asked) > 100 {
			t.Fatal("the flow never finishes")
		}
	}
}

// personas override the best answer of a few questions. Whatever else the
// flow asks is answered with the best option.
var personas = map[string]map[string]string{
	"well_recovered": {},
	"short_sleeper": {
		"sleep_duration": "under_6", "sleep_onset": "most_nights", "sleep_caffeine": "under_6_hours",
	},
	"overloaded_trainee": {
		"sleep_duration": "6_to_7", "sleep_late_bedtime": "often", "sleep_screens": "most_nights",
		"training_vs_usual": "much_harder", "training_rest_days": "none", "training_lighter_week": "no",
		"wellbeing_energy": "okay", "wellbeing_focus": "poorly", "wellbeing_daytime_tired": "often",
		"stress_level": "moderately", "stress_switch_off": "rarely", "stress_breaks": "rarely",
	},
	"low_energy": {
		"wellbeing_energy": "very_low", "wellbeing_motivation": "much_lower", "wellbeing_outside": "rarely",
		"sleep_duration": "7_to_9", "sleep_rested": "slightly", "sleep_night_waking": "often",
	},
	"high_stress": {
		"stress_level": "very", "stress_on_top": "hardly_ever", "stress_training_adjust": "rarely",
		"wellbeing_energy": "low", "wellbeing_motivation": "lower", "wellbeing_outside": "now_and_then",
	},
}

// golden is what a golden file holds: the questions in the order they were
// asked, and the result. The order proves the domain-by-domain flow.
type golden struct {
	Asked  []string       `json:"asked"`
	Result scoring.Result `json:"result"`
}

func TestGolden(t *testing.T) {
	q, s := load(t)
	for name, overrides := range personas {
		t.Run(name, func(t *testing.T) {
			given := bestAnswers(q)
			for id, c := range overrides {
				given[id] = code(c)
			}
			answers, asked := play(t, q, given)
			result, err := scoring.Score(q, s, answers)
			if err != nil {
				t.Fatal(err)
			}
			got, err := json.MarshalIndent(golden{Asked: asked, Result: result}, "", "  ")
			if err != nil {
				t.Fatal(err)
			}
			got = append(got, '\n')

			path := filepath.Join("testdata", "golden", name+".json")
			if *update {
				if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, got, 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}
			want, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("%v (run with -update to create the golden files)", err)
			}
			if string(got) != string(want) {
				t.Fatalf("result differs from %s (run with -update if the change is intended):\n%s", path, got)
			}
		})
	}
}
