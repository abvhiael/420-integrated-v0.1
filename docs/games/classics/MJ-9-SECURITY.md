# MJ-9 — Security, concurrency and repository qualification

**CLOSED — repository-qualified and permanently archived.**

Base: `a92f375ae908ca724516845f63be97cbf1cb05a2` (MJ-8 closed). Ruleset: hong-kong-mahjong-bonggoggles-v1, revision 1.0.0, blob d93a159a74e08ced2f2595b3838f1f449df022a3. Retain the owner-authorized reference exception in MJ-3.1. No rule, scoring, economic, authorization, asset or production activation policy changes.

## Scope and acceptance

| Gate | Required result | Status |
| --- | --- | --- |
| Authenticated ingress | Deny guests, forged credentials, unauthorized room/start/action/history, fabricated commands, seat/score/wall/bonus/win impersonation, stale and conflicting requests | PASS |
| Private projections | Only actor rack, no concealed opponents or live wall IDs; immutable journal/settlement grants | PASS |
| PostgreSQL concurrency | Serial admission, competing commands, same-discard claims and expiry, bot/human races, exactly-once settlement, independent matches | PASS |
| Recovery | Interrupted and duplicate requests, transient PostgreSQL error, reconnect, durable state, cold process/database recovery and browser refresh retained from MJ-6/MJ-8 where applicable | PASS |
| Engine and frontend | Retain unchanged cross-language parity and scoring evidence; affected security regressions | PASS |
| Release checks | Scoped frontend audit, Go vulnerability scan, production frontend build and artwork publication checks | PASS |
| Permanent evidence | Pin prior closed archive contents and new artifacts; verify readback; reconcile register and merge | PASS |

No deployment or production activation claim. Identical idempotent retries may return the current authoritative projection; they must never append another mutation. Conflicting or stale requests must be rejected. Deterministic owner-only isolated database fixtures may exercise rare claim/terminal positions; no client snapshot or fixture path is added to production.

## Final acceptance

Qualified candidate `ae235989ff4f907e58e2b73d0a8f2231f70f6320`. Retained authenticated security, PostgreSQL claim concurrency/recovery, frontend security regressions, frontend audit, production frontend build and artwork checks passed on the previous candidate. Reconciled main (ecosystem-share additions and migration 023) and qualified 96 independent authenticated actions across four simultaneous PostgreSQL matches with per-transition reference-engine comparison. Go 1.26.12 was pinned and the affected service build and vulnerability scan passed on the reconciled candidate. Prior security and frontend evidence applies to unchanged Mahjong-specific source; unrelated ecosystem frontend changes were not requalified by MJ-9. Unchanged MJ-3 engine parity (2,718 canonical states, 8,802 commands), special hands, settlement and prior MJ-6 through MJ-8 recovery/browser evidence retained. The isolated owner-only fixture setup is not a production client state path. Permanent [evidence](../../../qualification/mj9/) includes all three original artifact member sets, 20 new checksums and 256 retained evidence pins. Independently verified on repository readback. Production activation remains MJ-10.
