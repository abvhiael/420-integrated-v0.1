# RUM-02 — Rules specification and canonical game model (ACTIVE)

Predecessor RUM-01 is closed at merge `8ab0457d4726090a36b3b0844dfb96727c871586`; [closure receipt](../../../qualification/rum01/CLOSURE.json). Rummy remains planned, without a public play route.

## Scope

- Freeze versioned Straight/Basic Rummy rules and determine optional Joker Rummy variation, including 2–4 player configurations, dealing, dealer rotation, draw/discard, valid sets/runs and layoffs, ace handling, scoring, going out, going rummy, blocked hands, stock recycling, tie resolution and match completion.
- Specify canonical card identifiers, commands, state transitions, private/public/seat-specific projections, timeout and abandonment policy, and deterministic shared JSON qualification fixtures for JavaScript and Go.
- Preserve mandatory avatar selection (25 choices), six registered card back assets, four table colours, wallet-free local play, and customization documented in Rules and implemented in gameplay. Cosmetics must not affect scoring or authority.
- Record the proposed match lengths, initial hand sizes, scoring targets and joker behaviour as design proposals until frozen in the rules profile.
- No gameplay implementation or release activation in RUM-02. Retain RUM-01-F01 and artwork rights hold as separately tracked release findings; do not expand rules qualification into unrelated remediation.
- Scope CI to affected rules/model/fixture validation only; archive exact-source evidence and merge before closure.

## Acceptance

OPEN: complete machine-readable rules profile, command contracts, shared JSON fixture coverage, readable rules documentation, validation evidence and formal merge/acceptance reconciliation.
