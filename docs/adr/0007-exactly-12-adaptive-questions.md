# ADR 0007: Exactly 12 adaptive questions, proven by the validator

Status: Accepted (18 Dec 2026)

## Context

The first design (10 fixed questions plus up to 2 follow-ups) was rejected on review: 10 of 12 questions were identical for everyone, so the branching barely showed. The brief asks for 8 to 12 questions and at least one conditional. We want a fixed length for everyone, so scores stay fair.

## Decision

Four openers, one per domain (sleep, training, wellbeing, stress), then exactly two follow-ups in each domain, chosen by the answers. The deep-dives run weakest domain first, one domain finished before the next. The bank has 33 items (4 openers and 29 follow-ups). A follow-up may only read items of its own domain (validator code `cross_domain_condition`). Because of that, each domain's follow-ups depend only on that domain's answers, and the validator proves the length one domain at a time: it walks every answer path of the domain with the same planning code a live session uses and fails with `dead_end` if any path reaches fewer than 2 follow-ups; `followUps.perDomain` caps it at 2. The questionnaire also states `pathBounds` min 12 and max 12, which the validator checks against `4 + 2 x 4`.

## Alternatives considered

- Enumerate every path of the whole questionnaire. Rejected: millions of answer paths; the per-domain proof needs a few hundred.
- Keep v1 (10 base questions plus up to 2 follow-ups). Rejected for the reason above.
- A strict tree. Rejected: letting two branches share a question (a DAG) gives more variety from a smaller bank. A question is still asked at most once.

## Consequences

- Each domain has 6 possible question sequences, so there are 6^4 = 1,296 distinct sets of questions; `TestEveryCombinationOfQuestionsIsTwelveAndScores` (`backend/content/property_test.go`) checks every one of them.
- Adding a question means keeping the proof green: a new follow-up that creates a dead end is rejected before it can ship.
