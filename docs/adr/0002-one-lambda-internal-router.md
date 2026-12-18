# ADR 0002: Go on Lambda: one function with an internal router

Status: Accepted (18 Dec 2026)

## Context

The brief fixes Go on AWS Lambda. The API has eight routes. We need low cold-start cost, simple infrastructure, and code that runs the same locally and deployed.

## Decision

One API Lambda (`backend/cmd/api`, runtime `provided.al2023`, arm64, 256 MB) behind an API Gateway HTTP API with a catch-all route `ANY /{proxy+}`. Routing is Go's standard-library `http.ServeMux` with method patterns (`httpapi.New`). The AWS Lambda adapter (`httpadapter.NewV2`) turns API Gateway events into `http.Handler` calls, so the same handler also runs as a plain HTTP server locally (`make dev`). No web framework.

## Alternatives considered

- One function per route. Rejected: eight cold-start pools instead of one shared pool of warm instances, eight roles and eight infrastructure entries for a single small service.
- A web framework (chi, gin). Rejected: the standard library covers method routing, and every line stays explainable.

## Consequences

- A shared pool of warm instances; adding an endpoint never needs an infrastructure change.
- All routes share one execution role. That role is already minimal (`GetItem`, `PutItem`, `ConditionCheckItem` on the one table, the key through DynamoDB only, its own log group, X-Ray).
- Split only when a part scales or needs different permissions. The FHIR exporter is already its own function for that reason ([ADR 0010](0010-fhir-at-the-boundaries-and-exporter.md)).
