// Package questionnaire is the pure domain core of the recovery quiz: the
// questionnaire definition, its validation, and the flow engine that decides
// which question comes next.
//
// A questionnaire is data, not code. It is shaped after the FHIR R4
// Questionnaire resource (linkId, answerOption, enableWhen, ...) so the
// vocabulary is familiar and the definition can be reviewed without reading Go.
//
// The package does no I/O, keeps no state between calls, and imports nothing
// from the rest of the project: every function is a plain function of its
// arguments, which is what makes the quiz reproducible and easy to test.
package questionnaire
