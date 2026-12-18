# ADR 0006: The questionnaire is versioned, FHIR-shaped data checked by a validator

Status: Accepted (17-18 Dec 2026)

## Context

Questions, branching and scoring will change over time, and old results must stay reproducible. A change to wording should be a data change, not a code change.

## Decision

The questionnaire (`backend/content/questionnaire.v1.json`) and the scoring configuration (`scoring.v1.json`) are JSON files embedded in the binary with `go:embed`. Items use FHIR vocabulary: `linkId`, `type`, `answerOption` with an `ordinalValue`, `enableWhen`, `enableBehavior`. A published version is immutable: a change is a new file and a new version number, and every session records the questionnaire and scoring versions it started on. `content.Load` runs the validator and the service refuses to start on invalid content. The same validator runs in tests and in CI (`go run ./cmd/validate`, also `make validate`).

## Alternatives considered

- Questions in Go code. Rejected: wording changes would need a code change and a review of logic.
- Questions in a database. Rejected: it adds a moving part, and content that gates scoring should be reviewed in git and tested.
- Storing a literal FHIR Questionnaire. Rejected: the content needs extra fields (domain, role, scored, answer codes); the literal FHIR resource is generated from it at the boundary ([ADR 0010](0010-fhir-at-the-boundaries-and-exporter.md)).

## Consequences

- Content is reviewed and tested like code, and an invalid definition cannot reach production.
- The validator is part of the product: it enforces that conditions only point at earlier items (so cycles cannot be written) and proves the question count ([ADR 0007](0007-exactly-12-adaptive-questions.md)).
