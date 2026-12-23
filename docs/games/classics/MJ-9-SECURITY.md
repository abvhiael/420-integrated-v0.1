# MJ-9 — Security, concurrency and repository qualification

**OPEN — final repository qualification pending.**

Base: `a92f375ae908ca724516845f63be97cbf1cb05a2` (MJ-8 closed). Ruleset: hong-kong-mahjong-bonggoggles-v1, revision 1.0.0, blob d93a159a74e08ced2f2595b3838f1f449df022a3. Retain the owner-authorized reference exception in MJ-3.1. No rule, scoring, economic, authorization, asset or production activation policy changes.

## Scope and acceptance

| Gate | Required result | Status |
| --- | --- | --- |
| Authenticated ingress | Deny guests, forged credentials, unauthorized room/start/action/history, fabricated commands, seat/score/wall/bonus/win impersonation, stale and conflicting requests | Pending |
| Private projections | Only actor rack, no concealed opponents or live wall IDs; immutable journal/settlement grants | Pending |
| PostgreSQL concurrency | Serial admission, competing commands, same-discard claims and expiry, bot/human races, exactly-once settlement, independent matches | Pending |
| Recovery | Interrupted and duplicate requests, transient PostgreSQL error, reconnect, durable state, cold process/database recovery and browser refresh retained from MJ-6/MJ-8 where applicable | Pending |
| Engine and frontend | Retain unchanged cross-language parity and scoring evidence; affected security regressions | Pending |
| Release checks | Scoped frontend audit, Go vulnerability scan, production frontend build and artwork publication checks | Pending |
| Permanent evidence | Pin prior closed archive contents and new artifacts; verify readback; reconcile register and merge | Pending |

No deployment or production activation claim. Identical idempotent retries may return the current authoritative projection; they must never append another mutation. Conflicting or stale requests must be rejected. Deterministic owner-only isolated database fixtures may exercise rare claim/terminal positions; no client snapshot or fixture path is added to production.
