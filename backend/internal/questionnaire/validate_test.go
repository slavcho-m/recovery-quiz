package questionnaire_test

import (
	"strings"
	"testing"

	"github.com/slavcho-m/recovery-quiz/backend/internal/questionnaire"
)

func TestParseRejectsUnknownFields(t *testing.T) {
	_, err := questionnaire.Parse([]byte(`{"resourceType":"Questionnaire","enableWen":[]}`))
	if err == nil || !strings.Contains(err.Error(), "unknown field") {
		t.Fatalf("want unknown field error, got %v", err)
	}
}

func TestParseRejectsTrailingData(t *testing.T) {
	if _, err := questionnaire.Parse([]byte(`{} {}`)); err == nil {
		t.Fatal("want error for trailing JSON, got nil")
	}
}

func TestFixtureIsValid(t *testing.T) {
	if issues := questionnaire.Validate(load(t)); len(issues) != 0 {
		t.Fatalf("fixture should be valid, got %v", issues)
	}
}

// Item indexes in the fixture, used by the cases below.
const (
	iSleepQuality = 0
	iSleepHours   = 4
	iSleepScreen  = 5
	iRegularity   = 7
	iSoreness     = 9
	iLighter      = 11
)

func TestValidateReportsEachRule(t *testing.T) {
	tests := []struct {
		name     string
		mutate   func(q *questionnaire.Questionnaire)
		wantPath string
		wantCode string
	}{
		{"wrong resourceType", func(q *questionnaire.Questionnaire) { q.ResourceType = "Form" }, "resourceType", questionnaire.CodeInvalidValue},
		{"missing url", func(q *questionnaire.Questionnaire) { q.URL = "" }, "url", questionnaire.CodeRequired},
		{"bad semver", func(q *questionnaire.Questionnaire) { q.Version = "1.0" }, "version", questionnaire.CodeInvalidValue},
		{"leading zero semver", func(q *questionnaire.Questionnaire) { q.Version = "1.02.0" }, "version", questionnaire.CodeInvalidValue},
		{"missing name", func(q *questionnaire.Questionnaire) { q.Name = "" }, "name", questionnaire.CodeRequired},
		{"missing title", func(q *questionnaire.Questionnaire) { q.Title = "" }, "title", questionnaire.CodeRequired},
		{"unknown status", func(q *questionnaire.Questionnaire) { q.Status = "live" }, "status", questionnaire.CodeInvalidValue},
		{"no domains", func(q *questionnaire.Questionnaire) { q.Domains = nil }, "domains", questionnaire.CodeRequired},
		{"duplicate domain", func(q *questionnaire.Questionnaire) { q.Domains[1] = "sleep" }, "domains[1]", questionnaire.CodeDuplicate},
		{"negative per-domain allocation", func(q *questionnaire.Questionnaire) { q.FollowUps.PerDomain = -1 }, "followUps.perDomain", questionnaire.CodeOutOfRange},
		{"path max below min", func(q *questionnaire.Questionnaire) { q.PathBounds.Max = 3 }, "pathBounds.max", questionnaire.CodeOutOfRange},

		{"unknown type", func(q *questionnaire.Questionnaire) { q.Items[iSleepQuality].Type = "text" }, "items[0].type", questionnaire.CodeInvalidValue},
		{"unknown role", func(q *questionnaire.Questionnaire) { q.Items[iSleepQuality].Role = "extra" }, "items[0].role", questionnaire.CodeInvalidValue},
		{"unlisted domain", func(q *questionnaire.Questionnaire) { q.Items[iSleepQuality].Domain = "diet" }, "items[0].domain", questionnaire.CodeInvalidValue},
		{"missing text", func(q *questionnaire.Questionnaire) { q.Items[iSleepQuality].Text = "" }, "items[0].text", questionnaire.CodeRequired},
		{"missing linkId", func(q *questionnaire.Questionnaire) { q.Items[iSleepQuality].LinkID = "" }, "items[0].linkId", questionnaire.CodeRequired},
		{"duplicate linkId", func(q *questionnaire.Questionnaire) { q.Items[1].LinkID = "sleep_quality" }, "items[1].linkId", questionnaire.CodeDuplicate},

		{"one option only", func(q *questionnaire.Questionnaire) {
			q.Items[iSleepQuality].AnswerOptions = q.Items[iSleepQuality].AnswerOptions[:1]
		}, "items[0].answerOption", questionnaire.CodeTooFew},
		{"duplicate option code", func(q *questionnaire.Questionnaire) { q.Items[iSleepQuality].AnswerOptions[1].Code = "poor" }, "items[0].answerOption[1].code", questionnaire.CodeDuplicate},
		{"option without display", func(q *questionnaire.Questionnaire) { q.Items[iSleepQuality].AnswerOptions[1].Display = "" }, "items[0].answerOption[1].display", questionnaire.CodeRequired},
		{"choice with range", func(q *questionnaire.Questionnaire) { q.Items[iSleepQuality].MinValue = ip(1) }, "items[0]", questionnaire.CodeNotAllowed},
		{"scored option without points", func(q *questionnaire.Questionnaire) { q.Items[iSleepQuality].AnswerOptions[0].OrdinalValue = nil }, "items[0].answerOption[0].ordinalValue", questionnaire.CodeRequired},
		{"points above the cap", func(q *questionnaire.Questionnaire) { q.Items[iSleepQuality].AnswerOptions[2].OrdinalValue = ip(5) }, "items[0].answerOption[2].ordinalValue", questionnaire.CodeOutOfRange},
		{"negative points", func(q *questionnaire.Questionnaire) { q.Items[iSleepQuality].AnswerOptions[0].OrdinalValue = ip(-1) }, "items[0].answerOption[0].ordinalValue", questionnaire.CodeOutOfRange},
		{"all options worth zero", func(q *questionnaire.Questionnaire) {
			for i := range q.Items[iSleepQuality].AnswerOptions {
				q.Items[iSleepQuality].AnswerOptions[i].OrdinalValue = ip(0)
			}
		}, "items[0].answerOption", questionnaire.CodeOutOfRange},
		{"integer min above max", func(q *questionnaire.Questionnaire) { q.Items[iSleepHours].MinValue = ip(20) }, "items[4].minValue", questionnaire.CodeOutOfRange},
		{"integer without min", func(q *questionnaire.Questionnaire) { q.Items[iSleepHours].MinValue = nil }, "items[4].minValue", questionnaire.CodeRequired},
		{"integer without max", func(q *questionnaire.Questionnaire) { q.Items[iSleepHours].MaxValue = nil }, "items[4].maxValue", questionnaire.CodeRequired},
		{"integer with options", func(q *questionnaire.Questionnaire) {
			q.Items[iSleepHours].AnswerOptions = q.Items[iSleepQuality].AnswerOptions
		}, "items[4].answerOption", questionnaire.CodeNotAllowed},
		{"scored integer", func(q *questionnaire.Questionnaire) { q.Items[iSleepHours].Scored = true }, "items[4].scored", questionnaire.CodeNotAllowed},

		{"base with enableWhen", func(q *questionnaire.Questionnaire) {
			q.Items[iSleepQuality].EnableWhen = q.Items[iSoreness].EnableWhen
		}, "items[0].enableWhen", questionnaire.CodeNotAllowed},
		{"follow-up without enableWhen", func(q *questionnaire.Questionnaire) { q.Items[iSoreness].EnableWhen = nil }, "items[9].enableWhen", questionnaire.CodeRequired},
		{"several conditions without behavior", func(q *questionnaire.Questionnaire) { q.Items[iSoreness].EnableBehavior = "" }, "items[9].enableBehavior", questionnaire.CodeRequired},
		{"unknown behavior", func(q *questionnaire.Questionnaire) { q.Items[iSoreness].EnableBehavior = "most" }, "items[9].enableBehavior", questionnaire.CodeInvalidValue},

		{"condition on a later item", func(q *questionnaire.Questionnaire) {
			q.Items[iSleepHours].EnableWhen[0].Question = "sleep_screen"
		}, "items[4].enableWhen[0].question", questionnaire.CodeUnknownReference},
		{"condition on itself", func(q *questionnaire.Questionnaire) {
			q.Items[iSoreness].EnableWhen[0].Question = "training_soreness"
		}, "items[9].enableWhen[0].question", questionnaire.CodeUnknownReference},
		{"condition on missing item", func(q *questionnaire.Questionnaire) {
			q.Items[iSoreness].EnableWhen[0].Question = "nope"
		}, "items[9].enableWhen[0].question", questionnaire.CodeUnknownReference},
		{"condition without question", func(q *questionnaire.Questionnaire) {
			q.Items[iSoreness].EnableWhen[0].Question = ""
		}, "items[9].enableWhen[0].question", questionnaire.CodeRequired},
		{"unknown operator", func(q *questionnaire.Questionnaire) {
			q.Items[iSoreness].EnableWhen[0].Operator = "~"
		}, "items[9].enableWhen[0].operator", questionnaire.CodeInvalidValue},
		{"ordering operator on a choice", func(q *questionnaire.Questionnaire) {
			q.Items[iSoreness].EnableWhen[0].Operator = ">"
		}, "items[9].enableWhen[0].operator", questionnaire.CodeOperatorNotSupported},
		{"code that is not an option", func(q *questionnaire.Questionnaire) {
			q.Items[iSoreness].EnableWhen[0].AnswerCode = sp("exhausted")
		}, "items[9].enableWhen[0].answerCode", questionnaire.CodeAnswerMismatch},
		{"integer compared to a choice", func(q *questionnaire.Questionnaire) {
			q.Items[iSoreness].EnableWhen[0].AnswerCode = nil
			q.Items[iSoreness].EnableWhen[0].AnswerInteger = ip(1)
		}, "items[9].enableWhen[0].answerCode", questionnaire.CodeAnswerMismatch},
		{"code compared to an integer", func(q *questionnaire.Questionnaire) {
			q.Items[iSleepScreen].EnableWhen[0].AnswerInteger = nil
			q.Items[iSleepScreen].EnableWhen[0].AnswerCode = sp("x")
		}, "items[5].enableWhen[0].answerInteger", questionnaire.CodeAnswerMismatch},
		{"integer outside the item range", func(q *questionnaire.Questionnaire) {
			q.Items[iSleepScreen].EnableWhen[0].AnswerInteger = ip(99)
		}, "items[5].enableWhen[0].answerInteger", questionnaire.CodeOutOfRange},
		{"two answer fields set", func(q *questionnaire.Questionnaire) {
			q.Items[iSoreness].EnableWhen[0].AnswerInteger = ip(1)
		}, "items[9].enableWhen[0]", questionnaire.CodeAnswerMismatch},
		{"no answer field set", func(q *questionnaire.Questionnaire) {
			q.Items[iSoreness].EnableWhen[0].AnswerCode = nil
		}, "items[9].enableWhen[0]", questionnaire.CodeAnswerMismatch},
		{"exists without boolean", func(q *questionnaire.Questionnaire) {
			q.Items[iSoreness].EnableWhen[0].Operator = questionnaire.OpExists
		}, "items[9].enableWhen[0].answerBoolean", questionnaire.CodeAnswerMismatch},

		{"paths shorter than the minimum", func(q *questionnaire.Questionnaire) { q.PathBounds.Min = 13 }, "pathBounds.min", questionnaire.CodePathBounds},
		{"paths longer than the maximum", func(q *questionnaire.Questionnaire) { q.FollowUps.PerDomain = 3 }, "pathBounds.max", questionnaire.CodePathBounds},
		{"domain with no scored base item", func(q *questionnaire.Questionnaire) { q.Items[3].Scored = false }, "domains[3]", questionnaire.CodeDomainUncovered},

		{"follow-up reading another domain", func(q *questionnaire.Questionnaire) {
			q.Items[iSoreness].EnableWhen[0] = questionnaire.EnableWhen{Question: "sleep_quality", Operator: "=", AnswerCode: sp("poor")}
		}, "items[9].enableWhen[0].question", questionnaire.CodeCrossDomainCondition},
		{"follow-up reading another domain's follow-up", func(q *questionnaire.Questionnaire) {
			q.Items[iLighter].EnableWhen[0] = questionnaire.EnableWhen{Question: "sleep_hours", Operator: "exists", AnswerBoolean: bp(true)}
		}, "items[11].enableWhen[0].question", questionnaire.CodeCrossDomainCondition},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			q := load(t)
			tc.mutate(&q)
			issues := questionnaire.Validate(q)
			for _, issue := range issues {
				if issue.Path == tc.wantPath && issue.Code == tc.wantCode {
					return
				}
			}
			t.Fatalf("want issue %s %s, got %v", tc.wantPath, tc.wantCode, issues)
		})
	}
}

func TestValidateAcceptsExistsAndIntegerOperators(t *testing.T) {
	q := load(t)
	// exists on an integer item is legal (same domain: sleep_hours is sleep).
	q.Items[iSleepScreen].EnableWhen = []questionnaire.EnableWhen{
		{Question: "sleep_hours", Operator: questionnaire.OpExists, AnswerBoolean: bp(true)},
	}
	if issues := questionnaire.Validate(q); len(issues) != 0 {
		t.Fatalf("want no issues, got %v", issues)
	}
	// Every operator is accepted on an integer item. Some of them make the
	// follow-up unreachable for the values the proof tries, so the only issue
	// allowed here is dead_end: no operator may be rejected as unsupported.
	for _, op := range []string{"=", "!=", ">", "<", ">=", "<="} {
		q := load(t)
		q.Items[iSleepScreen].EnableWhen[0].Operator = op
		for _, issue := range questionnaire.Validate(q) {
			if issue.Code != questionnaire.CodeDeadEnd {
				t.Fatalf("operator %q on an integer should be valid, got %v", op, issue)
			}
		}
	}
}

func TestValidateReportsEveryIssue(t *testing.T) {
	q := load(t)
	q.URL = ""
	q.Items[iSleepQuality].Text = ""
	q.Items[iSoreness].EnableWhen = nil
	issues := questionnaire.Validate(q)
	if len(issues) != 3 {
		t.Fatalf("want 3 issues, got %d: %v", len(issues), issues)
	}
}

func TestIssueString(t *testing.T) {
	issue := questionnaire.Issue{Path: "items[4].enableWhen[0].question", Code: "unknown_reference", Message: `"x" appears later`}
	want := `items[4].enableWhen[0].question: unknown_reference: "x" appears later`
	if got := issue.String(); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestValidateConditions(t *testing.T) {
	q := load(t)
	good := []questionnaire.EnableWhen{{Question: "sleep_screen", Operator: "=", AnswerCode: sp("lots")}}
	if issues := questionnaire.ValidateConditions(q, "rules[0].when", good); len(issues) != 0 {
		t.Fatalf("want none (rules may read any item), got %v", issues)
	}
	bad := []questionnaire.EnableWhen{{Question: "nope", Operator: "=", AnswerCode: sp("x")}}
	issues := questionnaire.ValidateConditions(q, "rules[0].when", bad)
	if len(issues) != 1 || issues[0].Path != "rules[0].when[0].question" || issues[0].Code != questionnaire.CodeUnknownReference {
		t.Fatalf("unexpected issues %v", issues)
	}
}

func TestValidateFindsDeadEnds(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(q *questionnaire.Questionnaire)
		wantMsg string
	}{
		{
			// Only "fair" now enables sleep_regularity, so a user who sleeps
			// well has no first follow-up.
			name: "an option of the base question leads nowhere",
			mutate: func(q *questionnaire.Questionnaire) {
				q.Items[iRegularity].EnableWhen[0].AnswerCode = sp("fair")
			},
			wantMsg: "domain sleep: after sleep_quality=good no follow-up is enabled",
		},
		{
			// training_lighter now needs severe soreness: moderate soreness is
			// answered and nothing follows it.
			name: "an option of a follow-up leads nowhere",
			mutate: func(q *questionnaire.Questionnaire) {
				q.Items[iLighter].EnableWhen = []questionnaire.EnableWhen{{Question: "training_soreness", Operator: "=", AnswerCode: sp("severe")}}
			},
			wantMsg: "domain training: after training_load=overreaching, training_soreness=moderate no follow-up is enabled",
		},
		{
			// Integer items are tried at their minimum, middle and maximum:
			// nothing is enabled when sleep_hours is 3 (the minimum).
			name: "an integer value leads nowhere",
			mutate: func(q *questionnaire.Questionnaire) {
				q.Items[iSleepScreen].EnableWhen[0].AnswerInteger = ip(3) // "< 3": unreachable
			},
			wantMsg: "domain sleep: after sleep_quality=poor, sleep_hours=3 no follow-up is enabled",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			q := load(t)
			tc.mutate(&q)
			for _, issue := range questionnaire.Validate(q) {
				if issue.Code == questionnaire.CodeDeadEnd && issue.Message == tc.wantMsg {
					return
				}
			}
			t.Fatalf("want a dead_end issue %q, got %v", tc.wantMsg, questionnaire.Validate(q))
		})
	}
}

func TestValidateDoesNotReportDeadEndsOnAValidQuestionnaire(t *testing.T) {
	for _, issue := range questionnaire.Validate(load(t)) {
		t.Fatalf("unexpected issue %v", issue)
	}
}
