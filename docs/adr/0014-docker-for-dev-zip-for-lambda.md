# ADR 0014: Docker for development and CI, a zip for Lambda

Status: Accepted (18 Dec 2026)

## Context

Developers and CI need a repeatable environment with a real DynamoDB engine. Production needs the smallest, fastest-starting package.

## Decision

`docker compose up` (`make up`) runs DynamoDB Local, a one-shot table setup (including TTL) and the API from a multi-stage image: Go build, then a distroless non-root runtime. CI uses the `amazon/dynamodb-local` service container for the integration tests. The Lambda is not a container: `sam build` runs `backend/Makefile` (`build-ApiFunction`, `build-ExporterFunction`) to produce a static arm64 `bootstrap` binary, zipped for `provided.al2023`.

## Alternatives considered

- Container-image Lambda. Rejected: larger package, a registry to run, no faster cold start.
- No Docker. Rejected: the transaction and conditional-write behaviour cannot be proven against an in-memory fake.

## Consequences

- The image and the zip share the same Go code and the same handler.
- Docker never runs against AWS; the compose table is in memory and is lost on restart.
