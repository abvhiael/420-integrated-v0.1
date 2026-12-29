# RUM-05 — Artificial intelligence opponents (ACTIVE)

RUM-04 is closed. Consume the qualified JavaScript engine and retro tabletop without creating a second rules engine. [Engine acceptance](RUM-03-ENGINES.md), [tabletop acceptance](RUM-04-TABLETOP.md), [frozen rules](rummy/v1/README.md). Preserve local human/hotseat behavior and artwork/customization. No production activation.

## Acceptance scope

- Implement computer-controlled opponents with distinct difficulty/strategy profiles and legal-action selection from the seat-specific projection only. No access to concealed opponents' cards or stock order; no special authority.
- Account for draw source, legal melds/layoffs, discarded-card risk, hand value, going-out/rummy opportunities and joker assignments under v1. Difficulty differences must be meaningful and deterministic when injected test randomness is used.
- Wire human-versus-computer seat setup, visible dynamic AI avatars/names, paced turns, legal gameplay transitions and safe handling of blocked hands, match completion and cancellation. Preserve existing cosmetic preferences and human accessibility controls.
- Execute focused AI legality, hidden-information noninterference, deterministic behavior, bounded performance/endurance, and actual tabletop interaction tests. Preserve existing RUM-03 engine and RUM-04 tabletop results where unchanged. Durable local save lifecycle remains RUM-06; authenticated service and multiplayer synchronization remain RUM-07/RUM-08.
- Retain evidence, merge and reconcile acceptance; no broad unrelated CI and no public release. RUM-01-F01 and artwork rights hold unchanged.
