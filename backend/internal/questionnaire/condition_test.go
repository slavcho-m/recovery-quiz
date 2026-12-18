package questionnaire_test

import (
	"testing"

	"github.com/slavcho-m/recovery-quiz/backend/internal/questionnaire"
)

func TestHolds(t *testing.T) {
	answers := map[string]questionnaire.Answer{
		"choice": code("a"),
		"int":    num(5),
		"empty":  {},
	}
	cond := func(question, op string, c *string, n *int, b *bool) questionnaire.EnableWhen {
		return questionnaire.EnableWhen{Question: question, Operator: op, AnswerCode: c, AnswerInteger: n, AnswerBoolean: b}
	}

	tests := []struct {
		name string
		c    questionnaire.EnableWhen
		want bool
	}{
		{"= matches", cond("choice", "=", sp("a"), nil, nil), true},
		{"= differs", cond("choice", "=", sp("b"), nil, nil), false},
		{"!= differs", cond("choice", "!=", sp("b"), nil, nil), true},
		{"!= matches", cond("choice", "!=", sp("a"), nil, nil), false},
		{"= unanswered", cond("missing", "=", sp("a"), nil, nil), false},
		{"!= unanswered is false", cond("missing", "!=", sp("a"), nil, nil), false},
		{"empty answer counts as unanswered", cond("empty", "=", sp("a"), nil, nil), false},
		{"int =", cond("int", "=", nil, ip(5), nil), true},
		{"int = no", cond("int", "=", nil, ip(4), nil), false},
		{"int !=", cond("int", "!=", nil, ip(4), nil), true},
		{"int > equal", cond("int", ">", nil, ip(5), nil), false},
		{"int > below", cond("int", ">", nil, ip(4), nil), true},
		{"int < equal", cond("int", "<", nil, ip(5), nil), false},
		{"int < above", cond("int", "<", nil, ip(6), nil), true},
		{"int >= equal", cond("int", ">=", nil, ip(5), nil), true},
		{"int >= above", cond("int", ">=", nil, ip(6), nil), false},
		{"int <= equal", cond("int", "<=", nil, ip(5), nil), true},
		{"int <= below", cond("int", "<=", nil, ip(4), nil), false},
		{"int unanswered", cond("missing", ">", nil, ip(1), nil), false},
		{"exists true when answered", cond("choice", "exists", nil, nil, bp(true)), true},
		{"exists true when unanswered", cond("missing", "exists", nil, nil, bp(true)), false},
		{"exists false when unanswered", cond("missing", "exists", nil, nil, bp(false)), true},
		{"exists false when answered", cond("choice", "exists", nil, nil, bp(false)), false},
		{"exists false on empty answer", cond("empty", "exists", nil, nil, bp(false)), true},
		{"exists without boolean", cond("choice", "exists", nil, nil, nil), false},
		{"code compared to an integer answer", cond("int", "=", sp("a"), nil, nil), false},
		{"integer compared to a code answer", cond("choice", "=", nil, ip(1), nil), false},
		{"ordering operator on a code", cond("choice", ">", sp("a"), nil, nil), false},
		{"unknown operator", cond("int", "~", nil, ip(5), nil), false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := questionnaire.Holds(tc.c, answers); got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestEvaluate(t *testing.T) {
	answers := map[string]questionnaire.Answer{"a": code("x")}
	yes := questionnaire.EnableWhen{Question: "a", Operator: "=", AnswerCode: sp("x")}
	no := questionnaire.EnableWhen{Question: "a", Operator: "=", AnswerCode: sp("y")}

	tests := []struct {
		name     string
		conds    []questionnaire.EnableWhen
		behavior string
		want     bool
	}{
		{"no conditions", nil, "", true},
		{"single true", []questionnaire.EnableWhen{yes}, "", true},
		{"single false", []questionnaire.EnableWhen{no}, "", false},
		{"all true", []questionnaire.EnableWhen{yes, yes}, "all", true},
		{"all with one false", []questionnaire.EnableWhen{yes, no}, "all", false},
		{"any with one true", []questionnaire.EnableWhen{no, yes}, "any", true},
		{"any all false", []questionnaire.EnableWhen{no, no}, "any", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := questionnaire.Evaluate(tc.conds, tc.behavior, answers); got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestEnabledUsesTheItemsOwnConditions(t *testing.T) {
	q := load(t)
	social, _ := q.Item("wellbeing_social") // energy = low AND mood != good
	tests := []struct {
		name    string
		answers map[string]questionnaire.Answer
		want    bool
	}{
		{"both hold", map[string]questionnaire.Answer{"energy": code("low"), "wellbeing_mood": code("poor")}, true},
		{"mood is good", map[string]questionnaire.Answer{"energy": code("low"), "wellbeing_mood": code("good")}, false},
		{"energy is high", map[string]questionnaire.Answer{"energy": code("high"), "wellbeing_mood": code("poor")}, false},
		{"nothing answered", nil, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := questionnaire.Enabled(social, tc.answers); got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
	base, _ := q.Item("sleep_quality")
	if !questionnaire.Enabled(base, nil) {
		t.Fatal("a base item must always be enabled")
	}
}
