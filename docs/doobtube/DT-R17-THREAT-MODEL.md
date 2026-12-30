# DT-R17 — Application threat model and qualification scope

Baseline: DT-R16 formal closure `1d9e90a5918df0eebf9d93bfdcf2782eee616dde`. DoobTube is a replaceable application, not a protocol, financial, storage or Rights authority. No direct app-owned Solidity contract. The canonical contract/ABI graph remains in DT-R02. This is a repository security qualification, not a live penetration test or a testnet release.

## Boundary inventory and acceptance

| Boundary | Required defensive properties | Existing evidence / current action |
|---|---|---|
| Browser and public relay | Same-origin destinations, text-only untrusted metadata, no ambient secrets, bounded JSON streaming, route and locator validation | DT-R10/15/16 retained; DT-R17 CSP, response limits and config admission implemented; regression pending |
| Account/Wallet and private edge | Explicit application session, scoped chain/network/capabilities, origin checks, HttpOnly secure cookies, no financial authority, signed request binding and nonce ledger | DT-R04/06 actual gateway and replay tests retained; inspect and qualify affected integration |
| Native owner transport | Signed Registry, independent exact origin/IP pins, TLS identity, no redirects/ambient proxy, bounded response, cancellation | DT-R03/05 native qualification; DT-R17 tighter endpoint admission; affected regressions pending |
| Owner records | Canonical Media/Notifications/Rights authority; owner-bound IDs, revisions, session and consent, deny private/withdrawn publication | DT-R08/10/11/12/13/14/15 retained; new relay abuse admission must not substitute for owner checks |
| Abuse | Shared actor and aggregate limits, separate admission and transfer budgets, bounded ledger and no raw credentials | Schema v5 and authenticated relay implementation committed; SQLite and PostgreSQL concurrent, migration, restore and actual relay checks pending |
| Media content and compute | No arbitrary commands or URLs; static processing profiles, constrained worker, scanner verdict and verified canonical input/output; fail closed on unavailable scanner | Prior DT-R08/09/10/11 actual owner evidence; inspect applicable owner security and isolation implementation; remaining production network policy and actual credentials are release gates |
| Provider, events and reconciliation | Exact canonical placement and evidence identity; idempotent recoverable operations, verified owner event provenance; authenticated webhooks where actually wired | DT-R06/07/08/09/14 evidence retained; determine applicable webhook consumer and replay persistence; do not claim unused verifier deployment |
| Persistence | Least-privilege runtime role, transactional writes, bounded admission, protected backup and restore | DT-R06/07 retained; schema v5 migration, backup and restore required |
| Dependencies and release | Scoped language analysis; current advisory and secret scans; dependency/SBOM inventory with exact source and tools; pinned deployment identities | DT-R17 analysis pending; OCI digest selection and actual deployment materialization remain release gates |

## Qualification boundaries

The application uses a same-origin browser relay; native service endpoints are independently configured and pinned server-side. Provider, codec and scanner execution belongs to canonical Media, not a new DoobTube-owned implementation. Validate applicable dependencies only. Do not launch unrelated protocol, game, auth or infrastructure suites. Existing passing evidence must be reused when the covered source is unchanged. A static analysis result does not by itself certify a runtime boundary. No live target testing, raw credentials, or offensive reproduction is part of this milestone.

Current status: repository remediations qualified; DT-R17 remains active. The detailed verified evidence and outstanding acceptance boundaries are recorded in DT-R17-PROGRESS.json and qualification/doobtube-dt-r17/RECEIPT.json. No deployment or full milestone closure asserted.

