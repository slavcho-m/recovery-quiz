# Go on Lambda: one function with an internal router

## Decision

The brief fixes Go on AWS Lambda. The API has eight routes. We need low cold-start cost, simple infrastructure, and code that runs the same locally and deployed.

One API Lambda (`backend/cmd/api`, runtime `provided.al2023`, arm64, 128 MB after measurement, see [scalability and cost](../SCALABILITY.md#function-size)) behind an API Gateway HTTP API with a catch-all route `ANY /{proxy+}`. Routing is Go's standard-library `http.ServeMux` with method patterns (`httpapi.New`). The AWS Lambda adapter (`httpadapter.NewV2`) turns API Gateway events into `http.Handler` calls, so the same handler also runs as a plain HTTP server locally (`make dev`). No web framework.

## Alternatives considered

- One function per route. Rejected: eight cold-start pools instead of one shared pool of warm instances, eight roles and eight infrastructure entries for a single small service.
- A web framework (chi, gin). Rejected: the standard library covers method routing, and every line stays explainable.

## Consequences

- A shared pool of warm instances; adding an endpoint never needs an infrastructure change.
- All routes share one execution role. That role is already minimal (`GetItem`, `PutItem`, `ConditionCheckItem` on the one table, the key through DynamoDB only, its own log group, X-Ray).
- Split only when a part scales or needs different permissions. The FHIR exporter is already its own function for that reason ([ADR: FHIR at the boundaries](fhir-at-the-boundaries-and-exporter.md)).
