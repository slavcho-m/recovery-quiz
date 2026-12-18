# ADR 0009: Exact arithmetic with one rounding step

Status: Accepted (18 Dec 2026)

## Context

A score is displayed as a whole number. With floating point, sums can differ in the last bit between platforms or summation orders and a rounded number can flip. The result must be reproducible for audit.

## Decision

Answer points are integers. A domain score is the exact fraction `100 x points / max points` (`math/big.Rat`). The overall score is the weighted mean of the exact domain scores (not of the rounded ones). Each displayed number (each domain score and the overall) is rounded once, half up, from its exact value. The band comes from the rounded overall score. The result is stored with the questionnaire and scoring versions and a per-question breakdown, so it can be recomputed.

## Alternatives considered

- `float64`. Rejected: platform-dependent last bits.
- Rounding domain scores first and averaging them. Rejected: rounding errors would pile up in the overall score.

## Consequences

- The same answers give the same result on any machine, which golden tests (`backend/content/testdata/golden/`) and property tests rely on.
- Slightly more code than float arithmetic; contained in one file (`internal/scoring/score.go`).
