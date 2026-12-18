# ADR 0003: API Gateway HTTP API in front of the Lambda, not a Function URL

Status: Accepted (18 Dec 2026)

## Context

The Lambda needs an HTTPS front door. It must offer throttling as abuse protection, structured access logs, and a path to authenticated users later.

## Decision

An API Gateway HTTP API with a catch-all route, default route throttling (50 requests per second, burst 100) and access logs that contain no paths and no client IPs (`infra/template.yaml`, `HttpApi`). CloudFront forwards `/v1/*` and `/healthz` to it ([ADR 0011](0011-cloudfront-single-domain-csp.md)).

## Alternatives considered

- Lambda Function URL. Rejected: it supports only IAM or no authentication, has no throttling settings of its own, and offers no JWT authorizer, which is the planned route to accounts ([README, evolution path](../../README.md#15-evolution-path)).
- REST API. Rejected: more features than needed at a higher request price (the API Gateway pricing page lists REST at $3.50 per million requests against $1.00 for HTTP APIs, first tier, US East list prices).

## Consequences

- The throttle is a cost and abuse cap, and it is also a ceiling: see the scalability section of the README for what it means for a campaign spike.
- The API's own `execute-api` URL also answers directly; the public path is CloudFront, and the throttle applies to both.
