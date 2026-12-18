// Package fhir maps the quiz to FHIR R4 JSON: a Questionnaire for the
// definition and a QuestionnaireResponse for a session's answers. It is a
// pure mapping (no I/O, no clock), so the output depends only on its input.
//
// Only the parts of FHIR the quiz uses are modelled. Fields of ours that FHIR
// has no place for (domain, role) travel as extensions under ExtensionBase.
package fhir

import (
	"time"

	"github.com/slavcho-m/recovery-quiz/backend/internal/questionnaire"
	"github.com/slavcho-m/recovery-quiz/backend/internal/session"
)

const (
	// ExtensionBase is where our own extension URLs live.
	ExtensionBase = "https://quiz.mickovski.com/fhir/StructureDefinition/"
	// OrdinalValueURL is the standard extension that gives a coded answer its
	// score.
	OrdinalValueURL = "http://hl7.org/fhir/StructureDefinition/ordinalValue"
	minValueURL     = "http://hl7.org/fhir/StructureDefinition/minValue"
	maxValueURL     = "http://hl7.org/fhir/StructureDefinition/maxValue"
)

// Extension is a FHIR extension carrying one value.
type Extension struct {
	URL          string   `json:"url"`
	ValueString  *string  `json:"valueString,omitempty"`
	ValueDecimal *float64 `json:"valueDecimal,omitempty"`
	ValueInteger *int     `json:"valueInteger,omitempty"`
}

// Coding is a code from a code system.
type Coding struct {
	System    string      `json:"system"`
	Code      string      `json:"code"`
	Display   string      `json:"display,omitempty"`
	Extension []Extension `json:"extension,omitempty"`
}

// AnswerOption is one selectable answer.
type AnswerOption struct {
	ValueCoding Coding `json:"valueCoding"`
}

// EnableWhen is one condition on an earlier answer.
type EnableWhen struct {
	Question     string  `json:"question"`
	Operator     string  `json:"operator"`
	AnswerCoding *Coding `json:"answerCoding,omitempty"`
	AnswerInt    *int    `json:"answerInteger,omitempty"`
	AnswerBool   *bool   `json:"answerBoolean,omitempty"`
}

// QuestionnaireItem is one question.
type QuestionnaireItem struct {
	LinkID         string         `json:"linkId"`
	Text           string         `json:"text"`
	Type           string         `json:"type"`
	Required       bool           `json:"required"`
	Extension      []Extension    `json:"extension,omitempty"`
	AnswerOption   []AnswerOption `json:"answerOption,omitempty"`
	EnableWhen     []EnableWhen   `json:"enableWhen,omitempty"`
	EnableBehavior string         `json:"enableBehavior,omitempty"`
}

// FHIRQuestionnaire is a FHIR R4 Questionnaire.
type FHIRQuestionnaire struct {
	ResourceType string              `json:"resourceType"`
	URL          string              `json:"url"`
	Version      string              `json:"version"`
	Name         string              `json:"name"`
	Title        string              `json:"title"`
	Status       string              `json:"status"`
	Item         []QuestionnaireItem `json:"item"`
}

// Questionnaire maps the definition to a FHIR Questionnaire.
func Questionnaire(q questionnaire.Questionnaire) FHIRQuestionnaire {
	out := FHIRQuestionnaire{
		ResourceType: "Questionnaire",
		URL:          q.URL,
		Version:      q.Version,
		Name:         q.Name,
		Title:        q.Title,
		Status:       q.Status,
		Item:         make([]QuestionnaireItem, 0, len(q.Items)),
	}
	system := codeSystem(q.URL)
	for _, item := range q.Items {
		fi := QuestionnaireItem{
			LinkID:   item.LinkID,
			Text:     item.Text,
			Type:     item.Type,
			Required: true, // the flow treats every planned question as required
			Extension: []Extension{
				{URL: ExtensionBase + "domain", ValueString: str(item.Domain)},
				{URL: ExtensionBase + "role", ValueString: str(item.Role)},
			},
			EnableBehavior: item.EnableBehavior,
		}
		if item.MinValue != nil {
			fi.Extension = append(fi.Extension, Extension{URL: minValueURL, ValueInteger: item.MinValue})
		}
		if item.MaxValue != nil {
			fi.Extension = append(fi.Extension, Extension{URL: maxValueURL, ValueInteger: item.MaxValue})
		}
		for _, option := range item.AnswerOptions {
			coding := Coding{System: system, Code: option.Code, Display: option.Display}
			if option.OrdinalValue != nil {
				score := float64(*option.OrdinalValue)
				coding.Extension = []Extension{{URL: OrdinalValueURL, ValueDecimal: &score}}
			}
			fi.AnswerOption = append(fi.AnswerOption, AnswerOption{ValueCoding: coding})
		}
		for _, w := range item.EnableWhen {
			fw := EnableWhen{Question: w.Question, Operator: w.Operator, AnswerInt: w.AnswerInteger, AnswerBool: w.AnswerBoolean}
			if w.AnswerCode != nil {
				fw.AnswerCoding = &Coding{System: system, Code: *w.AnswerCode}
			}
			fi.EnableWhen = append(fi.EnableWhen, fw)
		}
		out.Item = append(out.Item, fi)
	}
	return out
}

// Answer is one answer value.
type Answer struct {
	ValueCoding  *Coding `json:"valueCoding,omitempty"`
	ValueInteger *int    `json:"valueInteger,omitempty"`
}

// ResponseItem is the answer to one question.
type ResponseItem struct {
	LinkID string   `json:"linkId"`
	Text   string   `json:"text"`
	Answer []Answer `json:"answer"`
}

// FHIRQuestionnaireResponse is a FHIR R4 QuestionnaireResponse. It has no
// subject and no identifier: the quiz is anonymous.
type FHIRQuestionnaireResponse struct {
	ResourceType  string         `json:"resourceType"`
	Questionnaire string         `json:"questionnaire"`
	Status        string         `json:"status"`
	Authored      string         `json:"authored"`
	Item          []ResponseItem `json:"item"`
}

// QuestionnaireResponse maps a session's answers to a FHIR
// QuestionnaireResponse. Only answers on the plan appear, so an answer that
// was pruned by an edit is never exported. Items follow the order of the
// questionnaire definition, not the order the person met them in: FHIR
// requires response items in questionnaire order (the HL7 validator rejects
// anything else), and the plan order differs because the flow is per domain.
func QuestionnaireResponse(q questionnaire.Questionnaire, s session.Session) FHIRQuestionnaireResponse {
	out := FHIRQuestionnaireResponse{
		ResourceType:  "QuestionnaireResponse",
		Questionnaire: s.QuestionnaireURL + "|" + s.QuestionnaireVersion,
		Status:        "in-progress",
		Authored:      s.UpdatedAt.UTC().Format(time.RFC3339),
		Item:          []ResponseItem{},
	}
	if s.Status == session.StatusCompleted {
		out.Status = "completed"
		if s.CompletedAt != nil {
			out.Authored = s.CompletedAt.UTC().Format(time.RFC3339)
		}
	}
	system := codeSystem(s.QuestionnaireURL)
	onPlan := map[string]bool{}
	for _, id := range questionnaire.Plan(q, s.Answers) {
		onPlan[id] = true
	}
	for _, item := range q.Items {
		id := item.LinkID
		a, answered := s.Answers[id]
		if !answered || !onPlan[id] {
			continue
		}
		ri := ResponseItem{LinkID: id, Text: item.Text}
		switch {
		case a.Code != nil:
			ri.Answer = []Answer{{ValueCoding: &Coding{System: system, Code: *a.Code, Display: item.Display(a)}}}
		case a.Integer != nil:
			ri.Answer = []Answer{{ValueInteger: a.Integer}}
		default:
			continue
		}
		out.Item = append(out.Item, ri)
	}
	return out
}

func codeSystem(url string) string { return url + "/codes" }

func str(s string) *string { return &s }
