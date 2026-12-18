# ADR 0010: FHIR only at the boundaries, plus an exporter to S3

Status: Accepted (17-18 Dec 2026)

## Context

The product this models hands intake answers to an EMR, and FHIR R4 is the common language. The Go FHIR libraries available are stale or pre-1.0, and the internal model should not depend on FHIR's generality.

## Decision

The app's own API is a simple step-by-step contract; FHIR appears at three edges, all built from the same mapping (`backend/internal/fhir`): `GET /v1/questionnaire` serves the definition as a FHIR R4 Questionnaire (with the standard `ordinalValue` extension); `GET /v1/sessions/{id}/fhir` downloads a completed session as a QuestionnaireResponse; and an exporter Lambda writes the same QuestionnaireResponse for every completed session to an encrypted S3 bucket. The structs are hand-rolled (a handful, using `encoding/json`). The official HL7 validator checks the golden files in CI. The exporter is triggered by the table's DynamoDB stream with an event filter on completed `SESSION#` items, uses partial batch responses (only failed records are retried), bisects failing batches, retries 3 times, drops records older than an hour to a dead-letter queue, and an alarm rings when the queue is not empty. The object key is `responses/<2 hex>/<sha256(session id)>.json`, so the same session always writes the same object and the credential never appears in a key.

## Alternatives considered

- A FHIR library. Rejected: the available ones are unmaintained or early-stage, and the service only touches two resources.
- FHIR as the internal model. Rejected: it would leak optional, generic structure into code that wants a closed, checkable shape.
- Describe the hand-off only. Rejected: a working exporter is a stronger demonstration than a diagram.

## Consequences

- The export is at-least-once but idempotent (same key). It is a file drop standing in for the real hand-off; a real EMR needs an adapter ([README, evolution path](../../README.md#15-evolution-path)).
- The pipeline's deploy role cannot read the export bucket on purpose, so the smoke test does not check exports.
- The HL7 validator checks golden files produced by the same mapping code the exporter calls; it does not read the live bucket.
