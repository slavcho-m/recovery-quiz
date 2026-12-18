# ADR 0012: A customer-managed KMS key for the data

Status: Accepted (18 Dec 2026)

## Context

Answers are health-adjacent. Access to them should be a decision we control, can audit in CloudTrail and can revoke.

## Decision

One customer-managed key (`DataKey`) with yearly rotation, an alias `alias/recovery-quiz`, and `DeletionPolicy: Retain`. It encrypts the sessions table and the FHIR export bucket (with an S3 bucket key to cut KMS calls). The key policy lets identities of this account use it only through DynamoDB or through S3 (`kms:ViaService`), never directly. The public site bucket uses SSE-S3: its content is public static files.

## Alternatives considered

- The AWS-owned default key. Rejected: no key policy, no audit trail, no revocation.
- An AWS managed key. Rejected: we cannot edit its policy.

## Consequences

- The key costs about $1 per month while idle (`infra/README.md`).
- A deleted key makes the table unreadable, hence Retain and a scheduled-deletion wait period in the teardown notes.
