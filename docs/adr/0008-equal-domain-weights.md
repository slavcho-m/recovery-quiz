# ADR 0008: Equal weights for the four domains

Status: Accepted (17-18 Dec 2026)

## Context

A single score needs the four domains to be combined. No published study defines how to weight sleep, training, wellbeing and stress into one score, and the commercial scores (WHOOP, Oura) do not publish theirs. A second, targeted search confirmed it.

## Decision

The four domains weigh the same. The weights are data (`weights` in `scoring.v1.json`, all 1), so changing them is a new scoring version, not a code change. Sleep gets prominence through the suggestions instead: the weakest domain's tips come first and, on a tie, the domain listed first (sleep) wins.

## Alternatives considered

- Evidence-weighted domains. Rejected: there is no evidence to derive weights from, and made-up weights would look more precise than they are.
- Sleep weighted higher. Rejected for the same reason; the README states plainly that the weights are a design choice, not an evidence-derived formula.

## Consequences

- Research instruments (the Hooper Index, RESTQ) also sum with equal weights, so the choice follows existing practice.
- The score is not validated against injury or performance (README, limits).
