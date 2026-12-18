# ADR 0001: One monorepo for backend, web, infrastructure and the API contract

Status: Accepted (18 Dec 2026)

## Context

The system has a Go backend, a React web app, a typed API client, the infrastructure as code, a contract (`api/openapi.yaml`) and, later, a mobile client. The brief asks for one repository link. The web and mobile clients must stay in step with the backend through one contract, and one pipeline deploys everything.

## Decision

One repository, `slavcho-m/recovery-quiz`, under the personal GitHub account (not an organisation). Folders: `backend/` (Go module), `web/` and `packages/api-client/` (npm workspace), `infra/` (SAM template and bootstrap stack), `api/` (OpenAPI contract), `docs/`.

## Alternatives considered

- Several repositories (backend, web, infra). Rejected: a contract change would need coordinated pull requests, and the brief asks for one link.
- A GitHub organisation. Rejected: nothing here needs team permissions yet.

## Consequences

- One change can touch the contract, the server and the client, and one CI run checks all three (the `web` job fails if the generated API types differ from `api/openapi.yaml`).
- Every push runs every job; there are no path filters. That is simple and slightly wasteful.
- The folders map one-to-one to separate repositories if different teams ever own them.
