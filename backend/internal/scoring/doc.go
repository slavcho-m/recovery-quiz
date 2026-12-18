// Package scoring turns a completed set of answers into a recovery result: a
// 0-100 score per domain, a weighted overall score, and up to three
// suggestions that each say which answers triggered them.
//
// Everything is a pure function of (questionnaire, scoring config, answers).
// The arithmetic is exact (integers and math/big, no floating point) so the
// same answers give the same numbers on any machine, today and in a year.
//
// The package depends only on package questionnaire: suggestion rules reuse
// its condition evaluator, so branching and suggestions share one grammar.
package scoring
