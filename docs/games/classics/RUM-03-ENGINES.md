# RUM-03 — JavaScript and Go gameplay engines (ACTIVE)

RUM-02 is closed. Consume the immutable [v1 rules](rummy/v1/profile.json), [command/state contract](rummy/v1/contract.json) and [81 shared vectors](rummy/v1/fixtures.json). Do not alter v1 behavior in place; any required incompatible change requires a versioned decision.

## Open acceptance

- Implement local JavaScript and authoritative Go rules engines against the same canonical state and card identities.
- Implement authority-only shuffle, deterministic injected test permutations, deal, draw, meld, layoff, discard, finite recycling and blocked-hand, rummy and match settlement semantics.
- Enforce atomic command validation, card conservation, revisions, replay/idempotency, privacy projections and lifecycle rules.
- Run all shared JSON vectors in both production engines, with full-state command traces, legal/illegal cases, randomized conservation and normalized parity. Specification oracle results are not engine qualification.
- Retain prior artwork evidence; scope CI to affected Rummy engine modules and demonstrably required integration boundaries. No production activation, artwork rights waiver or unrelated Backgammon remediation.

Closure requires actual engines, matching fixtures and states, retained qualification evidence, merge and formal acceptance reconciliation.
