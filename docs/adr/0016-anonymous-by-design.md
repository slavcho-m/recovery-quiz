# ADR 0016: Anonymous by design: no identifiers, no longitudinal comparison

Status: Accepted (18 Dec 2026)

## Context

The product this models asks people to come back weekly. The take-home has no accounts, and the less personal data it holds, the smaller the privacy and compliance surface.

## Decision

The quiz collects no name, email, IP address (not logged) or any identifier. A session is identified by a random 128-bit ID that is its only credential. Consequently there is no "same person next week": results from different sessions cannot be compared as the same individual. Week-to-week comparability (anchor items, common-item comparison, path stability, IRT calibration) was considered and deliberately not built.

## Alternatives considered

- Accounts now. Rejected: it adds identity data and an authentication surface the brief does not ask for.
- Browser fingerprints or cookies to link visits. Rejected: that would be an identifier by another name.

## Consequences

- Fair comparison across people is preserved: everyone answers exactly 3 scored questions per domain.
- The path to accounts is documented: Cognito and the HTTP API JWT authorizer to claim an anonymous session ([README, evolution path](../../README.md#15-evolution-path)).
