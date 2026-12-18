package scoring_test

import (
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"testing"

	"github.com/slavcho-m/recovery-quiz/backend/internal/questionnaire"
	"github.com/slavcho-m/recovery-quiz/backend/internal/scoring"
)

// update regenerates the golden files: go test ./internal/scoring -update
var update = flag.Bool("update", false, "rewrite the golden files in testdata/golden")

// personas override the best-everything defaults. The flow asks only the
// questions each persona needs; the rest are ignored, as in a real session.
var personas = map[string]map[string]questionnaire.Answer{
	"well_recovered": {},
	"short_sleeper": {
		"sleep_quality": code("poor"), "sleep_hours": num(5), "sleep_screen": code("lots"),
		"training_load": code("moderate"), "training_rest": code("one"), "training_fuel": code("sometimes"),
		"energy": code("medium"), "wellbeing_mood": code("okay"), "wellbeing_hobbies": code("sometimes"),
		"stress_level": code("manageable"), "stress_switch_off": code("usually"), "stress_breaks": code("sometimes"),
	},
	"overloaded_trainee": {
		"sleep_quality": code("fair"), "sleep_hours": num(8), "sleep_caffeine": code("afternoon"),
		"training_load": code("overreaching"), "training_soreness": code("severe"), "training_lighter": code("much"),
		"energy": code("low"), "wellbeing_mood": code("okay"), "wellbeing_social": code("some"),
		"stress_level": code("elevated"), "stress_sources": code("frequent"), "stress_support": code("sometimes"),
	},
	"stressed": {
		"sleep_quality": code("fair"), "sleep_hours": num(7), "sleep_caffeine": code("evening"),
		"training_load": code("moderate"), "training_rest": code("one"), "training_fuel": code("sometimes"),
		"energy": code("medium"), "wellbeing_mood": code("poor"), "wellbeing_hobbies": code("rarely"),
		"stress_level": code("high_stress"), "stress_sources": code("constant"), "stress_support": code("not_really"),
	},
}

func TestGolden(t *testing.T) {
	q, s := load(t)
	for name, given := range personas {
		t.Run(name, func(t *testing.T) {
			result, err := scoring.Score(q, s, session(t, q, given))
			if err != nil {
				t.Fatal(err)
			}
			got, err := json.MarshalIndent(result, "", "  ")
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
