package scoring_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/slavcho-m/recovery-quiz/backend/internal/questionnaire"
	"github.com/slavcho-m/recovery-quiz/backend/internal/scoring"
)

func TestFixtureIsValid(t *testing.T) {
	q, s := load(t)
	if issues := questionnaire.Validate(q); len(issues) != 0 {
		t.Fatalf("questionnaire fixture: %v", issues)
	}
	if issues := scoring.ValidateAgainst(s, q); len(issues) != 0 {
		t.Fatalf("scoring fixture: %v", issues)
	}
}

func TestParseRejectsUnknownFields(t *testing.T) {
	if _, err := scoring.Parse([]byte(`{"version":"1.0.0","wieghts":{}}`)); err == nil {
		t.Fatal("want an error for an unknown field")
	}
}

func TestValidateAgainstReportsEachRule(t *testing.T) {
	tests := []struct {
		name     string
		mutate   func(s *scoring.Scoring)
		wantPath string
		wantCode string
	}{
		{"bad version", func(s *scoring.Scoring) { s.Version = "one" }, "version", questionnaire.CodeInvalidValue},
		{"other questionnaire url", func(s *scoring.Scoring) { s.Questionnaire.URL = "https://other.test" }, "questionnaire.url", questionnaire.CodeVersionMismatch},
		{"other questionnaire version", func(s *scoring.Scoring) { s.Questionnaire.Version = "2.0.0" }, "questionnaire.version", questionnaire.CodeVersionMismatch},
		{"no bands", func(s *scoring.Scoring) { s.Bands = nil }, "bands", questionnaire.CodeRequired},
		{"band without a label", func(s *scoring.Scoring) { s.Bands[1].Label = "" }, "bands[1].label", questionnaire.CodeRequired},
		{"bands in ascending order", func(s *scoring.Scoring) { s.Bands[1].Min = 90 }, "bands[1].min", questionnaire.CodeOutOfRange},
		{"two bands with the same min", func(s *scoring.Scoring) { s.Bands[2].Min = 60 }, "bands[2].min", questionnaire.CodeOutOfRange},
		{"last band does not start at 0", func(s *scoring.Scoring) { s.Bands[3].Min = 10 }, "bands[3].min", questionnaire.CodeOutOfRange},
		{"band above 100", func(s *scoring.Scoring) { s.Bands[0].Min = 101 }, "bands[0].min", questionnaire.CodeOutOfRange},
		{"missing weight", func(s *scoring.Scoring) { delete(s.Weights, "stress") }, "weights.stress", questionnaire.CodeRequired},
		{"zero weight", func(s *scoring.Scoring) { s.Weights["sleep"] = 0 }, "weights.sleep", questionnaire.CodeOutOfRange},
		{"negative weight", func(s *scoring.Scoring) { s.Weights["sleep"] = -1 }, "weights.sleep", questionnaire.CodeOutOfRange},
		{"weight for an unknown domain", func(s *scoring.Scoring) { s.Weights["diet"] = 1 }, "weights.diet", questionnaire.CodeInvalidValue},

		{"rule without id", func(s *scoring.Scoring) { s.Rules[0].ID = "" }, "rules[0].id", questionnaire.CodeRequired},
		{"duplicate rule id", func(s *scoring.Scoring) { s.Rules[1].ID = s.Rules[0].ID }, "rules[1].id", questionnaire.CodeDuplicate},
		{"maintain id reuses a rule id", func(s *scoring.Scoring) { s.MaintainRules[0].ID = s.Rules[0].ID }, "maintainRules[0].id", questionnaire.CodeDuplicate},
		{"rule with unknown domain", func(s *scoring.Scoring) { s.Rules[0].Domain = "diet" }, "rules[0].domain", questionnaire.CodeInvalidValue},
		{"rule without text", func(s *scoring.Scoring) { s.Rules[0].Text = "" }, "rules[0].text", questionnaire.CodeRequired},
		{"rule without conditions", func(s *scoring.Scoring) { s.Rules[0].When = nil }, "rules[0].when", questionnaire.CodeRequired},
		{"several conditions without behavior", func(s *scoring.Scoring) { s.Rules[0].Behavior = "" }, "rules[0].behavior", questionnaire.CodeRequired},
		{"unknown behavior", func(s *scoring.Scoring) { s.Rules[0].Behavior = "most" }, "rules[0].behavior", questionnaire.CodeInvalidValue},
		{"condition on unknown question", func(s *scoring.Scoring) { s.Rules[4].When[0].Question = "nope" }, "rules[4].when[0].question", questionnaire.CodeUnknownReference},
		{"operator that does not fit the question", func(s *scoring.Scoring) { s.Rules[4].When[0].Operator = ">" }, "rules[4].when[0].operator", questionnaire.CodeOperatorNotSupported},
		{"code that is not an option", func(s *scoring.Scoring) { s.Rules[4].When[0].AnswerCode = sp("x") }, "rules[4].when[0].answerCode", questionnaire.CodeAnswerMismatch},
		{"integer outside the question range", func(s *scoring.Scoring) { s.Rules[1].When[0].AnswerInteger = ip(99) }, "rules[1].when[0].answerInteger", questionnaire.CodeOutOfRange},

		{"maintain rule with conditions", func(s *scoring.Scoring) { s.MaintainRules[0].When = s.Rules[0].When }, "maintainRules[0].when", questionnaire.CodeNotAllowed},
		{"maintain rule with unknown domain", func(s *scoring.Scoring) { s.MaintainRules[0].Domain = "diet" }, "maintainRules[0].domain", questionnaire.CodeInvalidValue},
		{"domain without a maintain rule", func(s *scoring.Scoring) { s.MaintainRules = s.MaintainRules[:3] }, "maintainRules", questionnaire.CodeDomainUncovered},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			q, s := load(t)
			tc.mutate(&s)
			issues := scoring.ValidateAgainst(s, q)
			for _, issue := range issues {
				if issue.Path == tc.wantPath && issue.Code == tc.wantCode {
					return
				}
			}
			t.Fatalf("want issue %s %s, got %v", tc.wantPath, tc.wantCode, issues)
		})
	}
}

func TestScoreMaths(t *testing.T) {
	q, s := load(t)

	domainScores := func(r scoring.Result) map[string]int {
		out := map[string]int{}
		for _, d := range r.Domains {
			out[d.Domain] = d.Score
		}
		return out
	}

	tests := []struct {
		name        string
		overrides   map[string]questionnaire.Answer
		weights     map[string]int // nil keeps the fixture's equal weights
		wantDomains map[string]int
		wantOverall int
		wantBand    string
	}{
		{
			name:        "everything best",
			wantDomains: map[string]int{"sleep": 100, "training": 100, "wellbeing": 100, "stress": 100},
			wantOverall: 100,
			wantBand:    "Well recovered",
		},
		{
			name: "everything worst",
			overrides: map[string]questionnaire.Answer{
				"sleep_quality": code("poor"), "sleep_hours": num(5), "sleep_screen": code("lots"),
				"training_load": code("overreaching"), "training_soreness": code("severe"), "training_lighter": code("much"),
				"energy": code("low"), "wellbeing_mood": code("poor"), "wellbeing_social": code("isolated"),
				"stress_level": code("high_stress"), "stress_sources": code("constant"), "stress_support": code("not_really"),
			},
			wantDomains: map[string]int{"sleep": 0, "training": 0, "wellbeing": 0, "stress": 0},
			wantOverall: 0,
			wantBand:    "Recovery needs attention",
		},
		{
			// sleep is 5/8 = 62.5 exactly: half-up gives 63 (half-even would
			// give 62). Overall (62.5 + 300) / 4 = 90.625 -> 91.
			name:        "a domain rounds half up",
			overrides:   map[string]questionnaire.Answer{"sleep_quality": code("fair"), "sleep_hours": num(8), "sleep_caffeine": code("afternoon")},
			wantDomains: map[string]int{"sleep": 63, "training": 100, "wellbeing": 100, "stress": 100},
			wantOverall: 91,
			wantBand:    "Well recovered",
		},
		{
			// sleep is 3/8 = 37.5; the overall is exactly (37.5+300)/4 =
			// 84.375, which rounds to 84. Averaging the already rounded 38
			// would give 84.5 and then 85: the overall must come from the
			// exact value.
			name:        "the overall is rounded once from the exact value",
			overrides:   map[string]questionnaire.Answer{"sleep_quality": code("fair"), "sleep_hours": num(8), "sleep_caffeine": code("evening")},
			wantDomains: map[string]int{"sleep": 38, "training": 100, "wellbeing": 100, "stress": 100},
			wantOverall: 84,
			wantBand:    "Well recovered",
		},
		{
			// Same answers, sleep weighted 3x: (3*37.5 + 300) / 6 = 68.75.
			name:        "weights change the overall",
			overrides:   map[string]questionnaire.Answer{"sleep_quality": code("fair"), "sleep_hours": num(8), "sleep_caffeine": code("evening")},
			weights:     map[string]int{"sleep": 3, "training": 1, "wellbeing": 1, "stress": 1},
			wantDomains: map[string]int{"sleep": 38, "training": 100, "wellbeing": 100, "stress": 100},
			wantOverall: 69,
			wantBand:    "Mostly recovered",
		},
		{
			// Follow-ups count in their domain. sleep (0 + 2)/8 = 25;
			// training (0 + 2 + 2)/12 = 33.33; wellbeing 100;
			// stress (1 + 2 + 2)/12 = 41.67. The overall is exactly
			// (25 + 33.33 + 100 + 41.67) / 4 = 50.
			name: "answered follow-ups count in their domain",
			overrides: map[string]questionnaire.Answer{
				"sleep_quality": code("poor"), "sleep_hours": num(5), "sleep_screen": code("some"),
				"training_load": code("overreaching"), "training_soreness": code("moderate"), "training_lighter": code("bit"),
				"stress_level": code("elevated"), "stress_sources": code("frequent"), "stress_support": code("sometimes"),
			},
			wantDomains: map[string]int{"sleep": 25, "training": 33, "wellbeing": 100, "stress": 42},
			wantOverall: 50,
			wantBand:    "Under-recovered",
		},
		{
			// sleep_hours is an unscored integer: it adds no points and no
			// maximum. sleep is (0 + 4)/8 = 50; overall 350/4 = 87.5 -> 88.
			name:        "an unscored question adds no points and no maximum",
			overrides:   map[string]questionnaire.Answer{"sleep_quality": code("poor"), "sleep_hours": num(3), "sleep_screen": code("none")},
			wantDomains: map[string]int{"sleep": 50, "training": 100, "wellbeing": 100, "stress": 100},
			wantOverall: 88,
			wantBand:    "Well recovered",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cfg := s
			if tc.weights != nil {
				cfg.Weights = tc.weights
			}
			got, err := scoring.Score(q, cfg, session(t, q, tc.overrides))
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(domainScores(got), tc.wantDomains) {
				t.Fatalf("domains: got %v, want %v", domainScores(got), tc.wantDomains)
			}
			if got.Overall != tc.wantOverall {
				t.Fatalf("overall: got %d, want %d", got.Overall, tc.wantOverall)
			}
			if got.Band != tc.wantBand {
				t.Fatalf("band: got %q, want %q", got.Band, tc.wantBand)
			}
		})
	}
}

func TestBandIsTheFirstOneTheOverallReaches(t *testing.T) {
	q, s := load(t)
	// The overall of this session is 88.
	answers := session(t, q, map[string]questionnaire.Answer{"sleep_quality": code("poor"), "sleep_hours": num(3), "sleep_screen": code("none")})

	tests := []struct {
		name  string
		bands []scoring.Band
		want  string
	}{
		{"above the first min", []scoring.Band{{Min: 80, Label: "A"}, {Min: 0, Label: "B"}}, "A"},
		{"exactly on a min", []scoring.Band{{Min: 88, Label: "A"}, {Min: 0, Label: "B"}}, "A"},
		{"one below a min", []scoring.Band{{Min: 89, Label: "A"}, {Min: 0, Label: "B"}}, "B"},
		{"middle band", []scoring.Band{{Min: 95, Label: "A"}, {Min: 50, Label: "B"}, {Min: 0, Label: "C"}}, "B"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cfg := s
			cfg.Bands = tc.bands
			got, err := scoring.Score(q, cfg, answers)
			if err != nil {
				t.Fatal(err)
			}
			if got.Overall != 88 || got.Band != tc.want {
				t.Fatalf("overall %d, band %q, want band %q", got.Overall, got.Band, tc.want)
			}
		})
	}

	t.Run("no band covers the score", func(t *testing.T) {
		cfg := s
		cfg.Bands = []scoring.Band{{Min: 95, Label: "A"}}
		if _, err := scoring.Score(q, cfg, answers); !errors.Is(err, scoring.ErrInvalid) {
			t.Fatalf("want ErrInvalid, got %v", err)
		}
	})
}

func TestScoreResultMetadataAndOrder(t *testing.T) {
	q, s := load(t)
	got, err := scoring.Score(q, s, session(t, q, nil))
	if err != nil {
		t.Fatal(err)
	}
	if got.QuestionnaireURL != q.URL || got.QuestionnaireVersion != q.Version || got.ScoringVersion != s.Version {
		t.Fatalf("metadata not carried over: %+v", got)
	}
	var domains []string
	for _, d := range got.Domains {
		domains = append(domains, d.Domain)
	}
	if !reflect.DeepEqual(domains, q.Domains) {
		t.Fatalf("domains must follow the questionnaire order, got %v", domains)
	}
	// Twelve questions, all scored (the unscored integer sleep_hours is not
	// asked on the best path).
	if len(got.Breakdown) != 12 || got.Breakdown[0].LinkID != "sleep_quality" || got.Breakdown[0].Points != 4 || got.Breakdown[0].MaxPoints != 4 {
		t.Fatalf("unexpected breakdown %+v", got.Breakdown)
	}
}

func TestScoreErrors(t *testing.T) {
	q, s := load(t)

	t.Run("incomplete answers", func(t *testing.T) {
		answers := session(t, q, nil)
		delete(answers, "energy")
		if _, err := scoring.Score(q, s, answers); !errors.Is(err, scoring.ErrIncomplete) {
			t.Fatalf("want ErrIncomplete, got %v", err)
		}
	})
	t.Run("an enabled follow-up still needs its answer", func(t *testing.T) {
		answers := session(t, q, nil)
		delete(answers, "sleep_bedtime")
		if _, err := scoring.Score(q, s, answers); !errors.Is(err, scoring.ErrIncomplete) {
			t.Fatalf("want ErrIncomplete, got %v", err)
		}
	})
	t.Run("another questionnaire version", func(t *testing.T) {
		other := s
		other.Questionnaire.Version = "9.9.9"
		if _, err := scoring.Score(q, other, session(t, q, nil)); !errors.Is(err, scoring.ErrMismatch) {
			t.Fatalf("want ErrMismatch, got %v", err)
		}
	})
	t.Run("weights that add up to zero", func(t *testing.T) {
		broken := s
		broken.Weights = map[string]int{}
		if _, err := scoring.Score(q, broken, session(t, q, nil)); !errors.Is(err, scoring.ErrInvalid) {
			t.Fatalf("want ErrInvalid, got %v", err)
		}
	})
	t.Run("an answer that is not an option", func(t *testing.T) {
		answers := session(t, q, nil)
		answers["energy"] = code("ecstatic")
		if _, err := scoring.Score(q, s, answers); !errors.Is(err, scoring.ErrInvalid) {
			t.Fatalf("want ErrInvalid, got %v", err)
		}
	})
}

func TestScoreIgnoresAnswersThatWereNotAsked(t *testing.T) {
	q, s := load(t)
	asked := session(t, q, nil)
	clean, err := scoring.Score(q, s, asked)
	if err != nil {
		t.Fatal(err)
	}
	// training_load is light, so soreness is not asked: its answer is noise.
	noisy := with(asked, map[string]questionnaire.Answer{"training_soreness": code("severe"), "ghost": code("x")})
	got, err := scoring.Score(q, s, noisy)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, clean) {
		t.Fatalf("an unasked answer changed the result:\n%+v\n%+v", got, clean)
	}
}
