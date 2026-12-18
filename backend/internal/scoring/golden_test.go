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

// personas are complete answer sets for all eleven questions. The flow asks
// only the ones it needs; the rest are ignored, as in a real session.
var personas = map[string]map[string]questionnaire.Answer{
	"well_recovered": {
		"sleep_quality": code("good"), "sleep_regularity": code("regular"), "training_load": code("light"),
		"energy": code("high"), "mood": code("good"), "stress_level": code("low"),
		"sleep_hours": num(8), "sleep_screen": code("none"), "training_soreness": code("none"),
		"wellbeing_social": code("connected"), "stress_sources": code("rare"),
	},
	"short_sleeper": {
		"sleep_quality": code("very_poor"), "sleep_regularity": code("irregular"), "training_load": code("moderate"),
		"energy": code("medium"), "mood": code("okay"), "stress_level": code("manageable"),
		"sleep_hours": num(5), "sleep_screen": code("lots"), "training_soreness": code("moderate"),
		"wellbeing_social": code("some"), "stress_sources": code("frequent"),
	},
	"overloaded_trainee": {
		"sleep_quality": code("fair"), "sleep_regularity": code("mixed"), "training_load": code("overreaching"),
		"energy": code("low"), "mood": code("okay"), "stress_level": code("elevated"),
		"sleep_hours": num(7), "sleep_screen": code("some"), "training_soreness": code("severe"),
		"wellbeing_social": code("some"), "stress_sources": code("frequent"),
	},
	"stressed": {
		"sleep_quality": code("poor"), "sleep_regularity": code("mixed"), "training_load": code("moderate"),
		"energy": code("medium"), "mood": code("poor"), "stress_level": code("high_stress"),
		"sleep_hours": num(7), "sleep_screen": code("some"), "training_soreness": code("moderate"),
		"wellbeing_social": code("some"), "stress_sources": code("constant"),
	},
}

func TestGolden(t *testing.T) {
	q, s := load(t)
	for name, given := range personas {
		t.Run(name, func(t *testing.T) {
			result, err := scoring.Score(q, s, answerThrough(t, q, given))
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
