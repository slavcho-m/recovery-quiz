package scoring

import (
	"errors"
	"fmt"
	"math/big"

	"github.com/slavcho-m/recovery-quiz/backend/internal/questionnaire"
)

// Errors returned by Score. Wrap-checked with errors.Is.
var (
	// ErrIncomplete means a question in the plan has no answer yet.
	ErrIncomplete = errors.New("incomplete")
	// ErrMismatch means the scoring config belongs to another questionnaire.
	ErrMismatch = errors.New("scoring does not match the questionnaire")
	// ErrInvalid means an answer or the config cannot be scored.
	ErrInvalid = errors.New("invalid")
)

// Score computes the result for a complete set of answers.
//
// Precondition: every question in questionnaire.Plan has an answer; otherwise
// the error wraps ErrIncomplete. Answers to questions outside the plan are
// ignored, so a skipped question never changes a score.
//
// Why exact arithmetic: float64 sums can differ in the last bit between
// platforms or summation orders, and rounding then flips a displayed number.
// Here points are integers, domain scores are exact fractions (math/big.Rat),
// and each displayed number is rounded exactly once, half up, from its exact
// value. The same answers therefore give the same result on any machine.
func Score(q questionnaire.Questionnaire, s Scoring, answers map[string]questionnaire.Answer) (Result, error) {
	if s.Questionnaire.URL != q.URL || s.Questionnaire.Version != q.Version {
		return Result{}, fmt.Errorf("%w: scoring is for %s@%s, questionnaire is %s@%s",
			ErrMismatch, s.Questionnaire.URL, s.Questionnaire.Version, q.URL, q.Version)
	}

	plan := questionnaire.Plan(q, answers)
	asked := make(map[string]questionnaire.Answer, len(plan))
	for _, id := range plan {
		a, ok := answers[id]
		if !ok || a.IsEmpty() {
			return Result{}, fmt.Errorf("%w: no answer for %q", ErrIncomplete, id)
		}
		asked[id] = a
	}

	// Points per domain, over the scored questions that were actually asked.
	type tally struct{ points, max int }
	tallies := map[string]tally{}
	var breakdown []BreakdownEntry
	for _, id := range plan {
		item, _ := q.Item(id)
		if !item.Scored {
			continue
		}
		points, ok := item.PointsFor(asked[id])
		if !ok {
			return Result{}, fmt.Errorf("%w: answer to %q is not one of its options", ErrInvalid, id)
		}
		t := tallies[item.Domain]
		t.points += points
		t.max += item.MaxPoints()
		tallies[item.Domain] = t
		breakdown = append(breakdown, BreakdownEntry{LinkID: id, Domain: item.Domain, Points: points, MaxPoints: item.MaxPoints()})
	}

	// Exact domain scores: 100 * points / max points.
	exact := make(map[string]*big.Rat, len(q.Domains))
	domains := make([]DomainScore, 0, len(q.Domains))
	for _, domain := range q.Domains {
		t := tallies[domain]
		value := new(big.Rat)
		if t.max > 0 {
			value.SetFrac64(int64(100*t.points), int64(t.max))
		}
		exact[domain] = value
		domains = append(domains, DomainScore{Domain: domain, Score: roundHalfUp(value)})
	}

	overall, err := weightedMean(q.Domains, s.Weights, exact)
	if err != nil {
		return Result{}, err
	}

	band, err := bandFor(s.Bands, roundHalfUp(overall))
	if err != nil {
		return Result{}, err
	}

	return Result{
		QuestionnaireURL:     q.URL,
		QuestionnaireVersion: q.Version,
		ScoringVersion:       s.Version,
		Overall:              roundHalfUp(overall),
		Band:                 band,
		Domains:              domains,
		Suggestions:          suggest(q, s, asked, plan, exact),
		Breakdown:            breakdown,
	}, nil
}

// bandFor returns the label of the first band (bands run from the highest
// min down) whose min the overall score reaches.
func bandFor(bands []Band, overall int) (string, error) {
	for _, band := range bands {
		if overall >= band.Min {
			return band.Label, nil
		}
	}
	return "", fmt.Errorf("%w: no band covers an overall score of %d", ErrInvalid, overall)
}

// weightedMean is sum(weight * score) / sum(weight) over the domains, using
// the exact (unrounded) domain scores. Rounding the domain scores first would
// let rounding errors pile up in the overall score.
func weightedMean(domains []string, weights map[string]int, exact map[string]*big.Rat) (*big.Rat, error) {
	sum := new(big.Rat)
	totalWeight := new(big.Rat)
	for _, domain := range domains {
		weight := new(big.Rat).SetInt64(int64(weights[domain]))
		totalWeight.Add(totalWeight, weight)
		sum.Add(sum, new(big.Rat).Mul(weight, exact[domain]))
	}
	if totalWeight.Sign() <= 0 {
		return nil, fmt.Errorf("%w: the domain weights add up to %s", ErrInvalid, totalWeight.RatString())
	}
	return sum.Quo(sum, totalWeight), nil
}

// roundHalfUp rounds a non-negative exact value to the nearest integer, with
// exact halves going up: floor(x + 1/2) = floor((2n + d) / 2d) for x = n/d.
func roundHalfUp(x *big.Rat) int {
	twice := new(big.Int).Mul(x.Num(), big.NewInt(2))
	twice.Add(twice, x.Denom())
	rounded := twice.Quo(twice, new(big.Int).Mul(x.Denom(), big.NewInt(2)))
	return int(rounded.Int64())
}
