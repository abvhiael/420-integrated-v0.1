# RUM-05 — Artificial intelligence opponents (ACTIVE)

RUM-04 is closed. Consume the qualified JavaScript engine and retro tabletop without creating a second rules engine. [Engine acceptance](RUM-03-ENGINES.md), [tabletop acceptance](RUM-04-TABLETOP.md), [frozen rules](rummy/v1/README.md). Preserve local human/hotseat behavior and artwork/customization. No production activation.

## Acceptance scope

- Implement computer-controlled opponents with distinct difficulty/strategy profiles and legal-action selection from the seat-specific projection only. No access to concealed opponents' cards or stock order; no special authority.
- Account for draw source, legal melds/layoffs, discarded-card risk, hand value, going-out/rummy opportunities and joker assignments under v1. Difficulty differences must be meaningful and deterministic when injected test randomness is used.
- Wire human-versus-computer seat setup, visible dynamic AI avatars/names, paced turns, legal gameplay transitions and safe handling of blocked hands, match completion and cancellation. Preserve existing cosmetic preferences and human accessibility controls.
- Execute focused AI legality, hidden-information noninterference, deterministic behavior, bounded performance/endurance, and actual tabletop interaction tests. Preserve existing RUM-03 engine and RUM-04 tabletop results where unchanged. Durable local save lifecycle remains RUM-06; authenticated service and multiplayer synchronization remain RUM-07/RUM-08.
- Retain evidence, merge and reconcile acceptance; no broad unrelated CI and no public release. RUM-01-F01 and artwork rights hold unchanged.

## Implementation

`packages/rummy/ai.mjs` uses only a filtered active-seat observation and public discard/take/meld/recycle history. Easy uses basic related-card and meld heuristics; Medium uses deadwood/potential, limited recent public history and probability-weighted discard risk, plus limited hypothetical draws; Hard uses full bounded hand history, opponent known pickups and inferred likelihoods, strategic retention, joker assignment valuation and bounded hypothetical-draw lookahead (six shortlisted play candidates, four sampled draws; eight samples for draw choice). None receives private state or real stock order. A module worker is terminated per decision; 900 ms default timeout, deterministic legal fallback on failure, cancellation on reset/pause/destroy, and revision revalidation before application. Tabletop supports per-seat Human/Easy/Medium/Hard, deterministic unused AI avatars, public feedback and selectable 250/500/1000/1500 ms pacing. All-human setup remains available. No public release or persistence of active match.

Qualification pending: focused AI corpus, 12 mixed-difficulty endurance hands, worker lifecycle, controller boundary, actual browser workers and affected human tabletop regression. Prior engine and artwork source identities must remain unchanged.

## Corrective qualification

Original run #52563516885 passed four strategy/worker tests, exact-source verification, internal publication and release-lock checks; endurance exposed an empty legal-action set. A real-engine regression demonstrates that the frozen engine can permit a meld leaving only the protected discard. AI strategies, fallback, worker validation and tabletop now filter that stranded-card action; the underlying RUM-03 engine is unchanged. Corrective qualification retains the original evidence, reruns affected AI/controller/browser paths and compares artwork publication identities; no standalone release-lock or engine suite rerun. Direct engine callers outside this tabletop must account for the pre-existing protected-discard edge case before future integration.
