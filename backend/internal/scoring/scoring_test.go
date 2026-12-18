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
		{"condition on unknown question", func(s *scoring.Scoring) { s.Rules[3].When[0].Question = "nope" }, "rules[3].when[0].question", questionnaire.CodeUnknownReference},
		{"operator that does not fit the question", func(s *scoring.Scoring) { s.Rules[3].When[0].Operator = ">" }, "rules[3].when[0].operator", questionnaire.CodeOperatorNotSupported},
		{"code that is not an option", func(s *scoring.Scoring) { s.Rules[3].When[0].AnswerCode = sp("x") }, "rules[3].when[0].answerCode", questionnaire.CodeAnswerMismatch},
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
		answers     map[string]questionnaire.Answer
		weights     map[string]int // nil keeps the fixture's equal weights
		wantDomains map[string]int
		wantOverall int
	}{
		{
			name:        "everything best",
			answers:     bestBase(),
			wantDomains: map[string]int{"sleep": 100, "training": 100, "wellbeing": 100, "stress": 100},
			wantOverall: 100,
		},
		{
			name: "everything worst",
			answers: with(bestBase(), map[string]questionnaire.Answer{
				"sleep_quality": code("very_poor"), "sleep_regularity": code("irregular"), "training_load": code("overreaching"),
				"energy": code("low"), "mood": code("poor"), "stress_level": code("high_stress"),
				"sleep_hours": num(5), "sleep_screen": code("lots"), "training_soreness": code("severe"),
				"wellbeing_social": code("isolated"), "stress_sources": code("constant"),
			}),
			wantDomains: map[string]int{"sleep": 0, "training": 0, "wellbeing": 0, "stress": 0},
			wantOverall: 0,
		},
		{
			// sleep is 5/8 = 62.5 exactly: half-up gives 63 (half-even would give 62).
			name: "a domain rounds half up",
			answers: with(bestBase(), map[string]questionnaire.Answer{
				"sleep_quality": code("fair"), "sleep_regularity": code("mixed"),
			}),
			wantDomains: map[string]int{"sleep": 63, "training": 100, "wellbeing": 100, "stress": 100},
			wantOverall: 91, // (62.5 + 300) / 4 = 90.625
		},
		{
			// sleep is 3/8 = 37.5; the overall is exactly (37.5+300)/4 = 84.375,
			// which rounds to 84. Averaging the already rounded 38 would give
			// 84.5 and then 85: the overall must come from the exact value.
			name: "the overall is rounded once from the exact value",
			answers: with(bestBase(), map[string]questionnaire.Answer{
				"sleep_quality": code("poor"), "sleep_regularity": code("mixed"),
			}),
			wantDomains: map[string]int{"sleep": 38, "training": 100, "wellbeing": 100, "stress": 100},
			wantOverall: 84,
		},
		{
			// Same answers, sleep weighted 3x: (3*37.5 + 300) / 6 = 68.75.
			name: "weights change the overall",
			answers: with(bestBase(), map[string]questionnaire.Answer{
				"sleep_quality": code("poor"), "sleep_regularity": code("mixed"),
			}),
			weights:     map[string]int{"sleep": 3, "training": 1, "wellbeing": 1, "stress": 1},
			wantDomains: map[string]int{"sleep": 38, "training": 100, "wellbeing": 100, "stress": 100},
			wantOverall: 69,
		},
		{
			// Follow-ups count in their domain. sleep 4/8 = 50; training
			// (0 + 2)/8 = 25; wellbeing 100; stress (0 + 2)/8 = 25. Overall 50.
			name: "answered follow-ups count in their domain",
			answers: with(bestBase(), map[string]questionnaire.Answer{
				"sleep_quality": code("very_poor"), "training_load": code("overreaching"), "stress_level": code("high_stress"),
				"training_soreness": code("moderate"), "stress_sources": code("frequent"),
			}),
			wantDomains: map[string]int{"sleep": 50, "training": 25, "wellbeing": 100, "stress": 25},
			wantOverall: 50,
		},
		{
			// An unscored integer follow-up plus a nested scored one:
			// sleep (0 + 4 + 0)/12 = 33.33 -> 33; overall (33.33+300)/4 = 83.33 -> 83.
			name: "an unscored question adds no points and no maximum",
			answers: with(bestBase(), map[string]questionnaire.Answer{
				"sleep_quality": code("very_poor"), "sleep_hours": num(5), "sleep_screen": code("lots"),
			}),
			wantDomains: map[string]int{"sleep": 33, "training": 100, "wellbeing": 100, "stress": 100},
			wantOverall: 83,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cfg := s
			if tc.weights != nil {
				cfg.Weights = tc.weights
			}
			got, err := scoring.Score(q, cfg, answerThrough(t, q, tc.answers))
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(domainScores(got), tc.wantDomains) {
				t.Fatalf("domains: got %v, want %v", domainScores(got), tc.wantDomains)
			}
			if got.Overall != tc.wantOverall {
				t.Fatalf("overall: got %d, want %d", got.Overall, tc.wantOverall)
			}
		})
	}
}

func TestScoreResultMetadataAndOrder(t *testing.T) {
	q, s := load(t)
	got, err := scoring.Score(q, s, bestBase())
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
	if len(got.Breakdown) != 6 || got.Breakdown[0].LinkID != "sleep_quality" || got.Breakdown[0].Points != 4 || got.Breakdown[0].MaxPoints != 4 {
		t.Fatalf("unexpected breakdown %+v", got.Breakdown)
	}
}

func TestScoreErrors(t *testing.T) {
	q, s := load(t)

	t.Run("incomplete answers", func(t *testing.T) {
		answers := bestBase()
		delete(answers, "mood")
		if _, err := scoring.Score(q, s, answers); !errors.Is(err, scoring.ErrIncomplete) {
			t.Fatalf("want ErrIncomplete, got %v", err)
		}
	})
	t.Run("an enabled follow-up still needs its answer", func(t *testing.T) {
		answers := with(bestBase(), map[string]questionnaire.Answer{"training_load": code("overreaching")})
		if _, err := scoring.Score(q, s, answers); !errors.Is(err, scoring.ErrIncomplete) {
			t.Fatalf("want ErrIncomplete, got %v", err)
		}
	})
	t.Run("another questionnaire version", func(t *testing.T) {
		other := s
		other.Questionnaire.Version = "9.9.9"
		if _, err := scoring.Score(q, other, bestBase()); !errors.Is(err, scoring.ErrMismatch) {
			t.Fatalf("want ErrMismatch, got %v", err)
		}
	})
	t.Run("weights that add up to zero", func(t *testing.T) {
		broken := s
		broken.Weights = map[string]int{}
		if _, err := scoring.Score(q, broken, bestBase()); !errors.Is(err, scoring.ErrInvalid) {
			t.Fatalf("want ErrInvalid, got %v", err)
		}
	})
	t.Run("an answer that is not an option", func(t *testing.T) {
		answers := with(bestBase(), map[string]questionnaire.Answer{"mood": code("ecstatic")})
		if _, err := scoring.Score(q, s, answers); !errors.Is(err, scoring.ErrInvalid) {
			t.Fatalf("want ErrInvalid, got %v", err)
		}
	})
}

func TestScoreIgnoresAnswersThatWereNotAsked(t *testing.T) {
	q, s := load(t)
	clean, err := scoring.Score(q, s, bestBase())
	if err != nil {
		t.Fatal(err)
	}
	// training_load is light, so soreness is not asked: its answer is noise.
	noisy := with(bestBase(), map[string]questionnaire.Answer{"training_soreness": code("severe"), "ghost": code("x")})
	got, err := scoring.Score(q, s, noisy)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, clean) {
		t.Fatalf("an unasked answer changed the result:\n%+v\n%+v", got, clean)
	}
}
