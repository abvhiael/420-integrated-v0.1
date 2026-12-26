# GROW-R02 — Protocol contracts and authority isolation

**Status:** qualification PASS; integration pending. **Decision retained:** CONSUMER_ONLY / NO_NEW_PROTOCOL_SERVICE_ID and NO_GROW_AUTHORITY_BEARING_CONTRACT_REQUIRED.

Grow has no protocol ID, no deployed contract, no ABI client or chain transaction authority. The public directory reads only GEN-SVC-2 Places and presents upstream Registry references as provenance, never ownership or verification. The private HTTPS dashboard mounts only application-local SQL actions. Membership OWNER is a tenant role, not a blockchain owner, token entitlement, Wallet capability or settlement authorization. Inventory transfer and export remain private records, not asset transfers, title claims or legal certification.

## Corrective implementation

- The private HTTP adapter independently enforces the ten local operation names; rejects unsupported actions even in overbroad session grants, invalid/expired sessions, trailing JSON and unknown authority-bearing fields. Existing SQL authorization remains in force.
- Notification dispatch revalidates the event kind after persistence and before adapter invocation; queue acceptance is not public publication or payment.
- Advisory projection must match its source kind and use finite, explicitly allowed plant states or telemetry metric/unit pairs. Free-form values and mixed/private metadata are rejected before provider invocation.
- Browser-private transport rejects unsupported path, operation and payload fields before fetch; public discovery remains anonymous read-only; 420ID remains display-only.
- `scripts/grow-authority/verify.py` checks frozen Genesis inventories, Registry address and ABI/interface correspondence, Wallet marker and service IDs, actual Go dependency closure and separation of public/private executables. It does not qualify unrelated Solidity or deploy contracts.

## Qualification boundary

Run only directly affected Go interface and negative tests, private-dashboard PostgreSQL integration where needed, and targeted browser-client tests. Preserve R01 evidence and historical decision checks. No new protocol, address, payment, chain deployment or public data sharing is authorized. Live adapter and testnet acceptance remain separate milestones.

## GROW-R02 qualification result — December 26, 2026

**PASS — integration pending.** Exact candidate `eae5c3b7ed414789886a8f8e056efbe9cc076cf3` passed [run 51996675276](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51996675276): 76 Go tests/subtests across seven packages, one real PostgreSQL private HTTP/SQL integration test (13 migrations), 16 browser-interface tests; zero failures or skips in these test counts. Consumer-only architecture retained: 22 Genesis apps, 14 consumer services, 44 canonical service IDs, 29 fixed namespace assignments, 18 pinned authority artifacts, 15 Grow production packages, zero Grow-owned contracts and zero unauthorized production dependencies. The initial verifier-only failure (Go cgo pseudo-import C) was corrected; both historical guards from the initial run passed and are retained with verified unchanged inputs.

[Exact qualification evidence](https://github.com/abvhiael/420-integrated-v0.1/tree/2ff11be745dc4c52ad3d09d162f02aeb1f1be0d3/qualification/eae5c3b7ed414789886a8f8e056efbe9cc076cf3/grow-r02-authority) (14/14), [original receipts](https://github.com/abvhiael/420-integrated-v0.1/tree/66d062632dea0f6ba140842e9c3d4e70e30c33f5/qualification/eae5c3b7ed414789886a8f8e056efbe9cc076cf3/grow-r02-receipts) (6/6), [first-attempt evidence](https://github.com/abvhiael/420-integrated-v0.1/tree/a5e26f32f2fe2b9c1daa9bf4c18256a5b09bc5de/qualification/0583d92c381641668e721cdf72b7e4c1102e44a3/grow-r02-first-attempt) (5/5): 25/25 manifest entries independently verified. Main reconciliation to `2c6a3287412458ae10e22c0a0665337200e5943d` compared complete trees: 303 concurrent changed paths, zero overlap and zero changes to Grow, canonical authority or relevant dependency paths. Qualified candidate retained. PR scheduler isolation and merge remain outstanding. No live adapter or deployment qualification is claimed; release remains NO_GO.
