# HSM-R13 — Security, adversarial and supply-chain qualification
Baseline: cba541247c0e92a3b03626e7bfcb1e2c74679bd5 (HSM-R12 merged). Priority P0. Status: qualification pending; this is a threat-to-evidence plan, not a claim of PASS.

| Threat | Current qualification / retained evidence |
| --- | --- |
| COM-T01 forged or nonfinal payment | R04 canonical settlement and R08 checkout; current service forged receipt negative regression. |
| COM-T02 unrelated or replayed payment binding | R03/R04 governed reporter and payment identity evidence; no contract source change. |
| COM-T03 merchant/payout takeover | R07 canonical controller/payout; current IDOR, controller revocation, signed route and Wallet review qualification. |
| COM-T04 inventory and revision race | R03/R08 canonical reservation; current revision and concurrent prepare regressions. |
| COM-T05 replay / duplicate financial events | R05 refund concurrency, R10 projection and R12 outbox; current signed HTTP and EIP-1271 race/expiry regressions. |
| COM-T06 forged swap route | R08 native checkout and explicit disabled optional Swap; current native Wallet forged quote/route regression. |
| COM-T07 partial refund / stock release | R04/R05 proof-bound refund and stock invariants; current exact refund-proof and budget regressions. |
| COM-T08 reorg / stale finality | R10 projection rollback, R11 policy/authority, R12 recovery; current halted-source and finalized authority checks. |
| COM-T09 IDOR and impersonation | Current signed buyer/merchant routes, SQL parameterization, role revocation and administrative-field rejection. |
| COM-T10 malicious uploads / XSS | Current media parser and HTTP content security tests; prior browser XSS evidence retained for unchanged rendering. |
| COM-T11 PII disclosure | R12 key rotation, retention/restore; current private delivery route, ciphertext and audit redaction. |
| COM-T12 manifest/contract substitution | R02/R07 approved canonical bindings; current finalized RPC and Wallet substitution checks without ABI compilation. |
| COM-T13 replay, CSRF and session abuse | Current signature/nonce/origin/chain/body/path and asynchronous contract-wallet checks; signed GET host/site regressions. |
| COM-T14 resource exhaustion | Current bounded body admission, chunk size and rate/concurrency tests; local single-process only. |
| COM-T15 dispute authority forgery | R06 governed arbitration; current finalized remedy, origin drift and HTTP party isolation checks. |
| COM-T16 supply-chain / secrets | Locked dependency audit of Commerce backend/web and SDK, redacted pinned secret scanner, source and build hashes, no unapproved manifest. |

## New findings corrected
- R13-F01: contract-wallet adapter previously accepted any truthy result; require boolean true and validate nonce format before lookup. Exercise actual RequestAuth asynchronous race, expiry, malformed nonce, and actual HTTP signed replay.
- R13-F02: fragmented body admission repeatedly concatenated buffers; no explicit handler-level wall-clock deadline. Use bounded geometric growth, absolute body timeout and safe response handling after disconnect.
- R13-F03: rate table swept on every request; replace with per-window reset, preserving rate limits and ignoring forwarded client identity.

## Qualification boundary
No contract source, SDK source, frontend rendering source or financial authority change. Retain R01–R12 archives; compare protected paths on exact checkout before reuse. No live-provider, distributed capacity, external penetration-test or production approval claim. R14 packaging and R16 release freeze remain separate. 
