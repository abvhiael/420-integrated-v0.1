# LIFTD-R01 — baseline qualification reconciliation

Date: 2026-12-20. Main: `0412d86d7a20ff06457bc0535c6244e5e7e45b91`. Git tree: `8055b629367e3ed1311b4b6597178bcf9a4e4a2a`.

## Historical evidence and current applicability

| Scope | Qualified source / historical recorded result | Current baseline disposition |
|---|---|---|
| L01.10 | f6989e22b55c7511466957f44d3fdfe7ffb3f496; [certificate](L01.10-LEVEL3-CERTIFICATE.md) | PR #661 merged d3310d153e7ccc71f5ded95639aadfd7a6f6e682; comparison ahead, behind 0; source, test, migration and scripts changed; retain historical result, not blanket current-head PASS |
| L02.13 | 833dc201f1cacca19eb23018c8a5f78da7d9b869 global; 6206af2487c6796d01bd15613d93ebbc2f551d5c app; [certificate](L02.13-LEVEL3-CERTIFICATE.md) | #679 merged 1e439a68641f083e5d923c0983aeeef9c16b175b; app qualified SHA ancestor (behind 0); historical scope only |
| L03.8 safeguards | 6658582f96a36239cb323e86937aba79625e5a2f; 106 pass recorded | [certificate](L03.8-REPOSITORY-SAFEGUARDS-EVIDENCE.md); independent operational NOT ACCEPTED |
| L03.8 SAFE execution | c428686f1af8d297641fb16e62d3abf7ef12b941; 111 pass recorded | ancestor (behind 0); source/tests/scripts/web changed; retain exact historical scope; all five external SAFE gates remain open |
| L03.9 | 6f3661f53247855bd5904177d14b628f5eac9c50; 114 pass recorded | [repository certificate](L03.9-REPOSITORY-LEVEL1-EVIDENCE.md); technical only, independent transport approval NOT ACCEPTED |
| Milestone C | c71a9a174b6c6b43c8eede31c3488ae26863938f; 209 pass recorded | #728 merged e9ba2239375df2ae2ff515af7ffdf7cb2ad99cec; src/test/scripts/web changed, deployment/mobile added |
| PT-11 | 0d62b5eaa93e43e27b83d6d574a1da5b3ef04978; 169 pass recorded | #730 merged ececfbafb16bf728c7ca5d23f9c33dfcd9df8602; src/deployment/scripts/migrations/SDK identical subtree IDs; test/web changed, mobile added |
| MBL-1–5 | [MBL-5 certificate](MBL-5-LEVEL1-EVIDENCE.md), 3b4236d2e65e74895287ecdcf25cedc6f9f9f509 | mobile and web changed since MBL-5; historical results only |
| MBL-6 / M-MBL-A | [PR #766](https://github.com/abvhiael/420-integrated-v0.1/pull/766), 1beca9dca09aa18c914eea5f6f8674b9ac59e62e | owner-authorized merge 56980c74f80b8d2ed64c5684d01e0bc7c100aa84 is ancestor; mobile subtree identical; PR records L1 PASS run 39685292645, iOS interactive PASS and Android emulator startup/ADB FAIL run 39685292571. Android L2 unqualified; no mobile release approval. |
 
Subtree comparisons were made via GitHub contents at each historical SHA and current main, not via the truncated 300-file repository compare listing. Identical subtree hashes establish Git content identity only, not equivalence of every shared dependency, configuration, or workflow. Changed scopes must be examined at package-level qualification; do not restart unchanged suites merely to get a current timestamp.

## Superseded PRs

GitHub metadata verified #633, #646, #649, #650, #651, #652, #653, #655, #656, #657, #658, #676, #717, #740, #742 are all closed and not merged. Preserve their dispositions in [Phase 4 consolidation](PHASE-4-CONSOLIDATION.md); no obsolete branch merge. #661, #664, #679, #728, #730 and #766 are merged; #766 is an owner-directed exception for the failed Android interactive qualification, not a waiver of release acceptance.

## Artifact integrity and limitations

Repository certificate files and their Git blob identities are inventoried in the baseline JSON. The original historical runs 39053428245, 39057740465, 39058648317, 39157730560, 39158745270, 39320730698, 38809310678, 38809360126, 38809400514, 38781491074, 39685292645, 39685292571 returned HTTP 404 from Actions run lookup. PT-11 job-list lookup and MBL-5 artifact-list lookup returned HTTP 404. APK artifact 12218764762 download returned HTTP 404. Exact MBL-5 and MBL-6 commit-run queries returned empty lists. Recent unrelated Actions runs are accessible, so do not claim historical run access was verified. No independently recomputed historical archive SHA-256 or artifact-byte verification is claimed. Preserve the certificates; retrieve the original archives or an independently verified permanent archive before satisfying that portion of R01. Do not rerun solely to replace a missing historical artifact. Git object identities are not archive checksums. No private data or secrets are to be archived in Git.

## CI ownership and preflight

- R01 changes only `docs/rideshare/` administrative registers. LIFTd runtime, web, native, PostgreSQL, contract and shared workflows have no modified executable input.
- Inspected ResourceProtocol and Resource 8A8 PR filters include contracts/execution/sdk/root scripts/workflows and selected architecture documents, not `docs/rideshare/`. Do not modify these workflows in R01.
- Integrated Qualification, Universal Qualification Guard and L02 Level 3 retained are dispatch-only. Content inheritance and retention workflows do not include this administrative path. MBL-A and L03.8 path filters target source/tests/workflow files.
- Docs qualification has a PR docs path filter; Docs Pages has a main-only docs push trigger. Use an administrative branch, no PR or main push, and a documentation-only skip-CI commit message to avoid implementation qualification; do not circumvent mandatory branch protection. Main branch protection GET returned 403; repository ruleset Mandatory Qualification Preflight is disabled, which is not evidence that other protections are absent. No merge authorized by this work package.
- R02/R04/R05/R06/R08/R11/R12: affected backend, explicit real PG suites and actual consumed interface owners only. R03/R07: actual changed ABI/SDK/Pay/Wallet/Treasury/vault dependencies; shared contract qualification only if shared contract/security inputs change or mandatory phase closeout requires it. R09/R10: affected Messenger/Notifications/Travel/Reputation/Arbitration adapters and relevant consumers. R13: native scoped tests, Android/iOS affected jobs; retain iOS historical PASS where equivalent and do not duplicate global suites. R14: affected deployment/recovery only. R15: mandatory exact-candidate integrated owners only after dependency preflight.
- No new qualification result, operational deployment, or official testnet acceptance is asserted. Further package-specific input comparison is required where historical source or shared dependencies changed.

## R01 follow-up — independently verified certificates and dependency drift

- [Historical certificate SHA-256 inventory](LIFTD-R01-CERTIFICATE-INTEGRITY.json): 9/9 selected certificate contents matched their exact Git blob SHA-1 after independent recomputation; SHA-256 recorded for each. These hashes authenticate retained repository text, not CI ZIP/APK/log bytes.
- Four exact Actions artifact-name searches returned zero matches. Recursive searches of eight repository archive/document roots found no original LIFTd archive path. Library search returned no matching archive. Original archive verification remains blocked; no fabricated digest or replacement run.
- [Shared dependency equivalence matrix](LIFTD-R01-SHARED-DEPENDENCY-EQUIVALENCE.json): seven historical revisions compared across 17 identified shared root inputs (119 comparisons). Only Location and Compliance root trees are identical across all seven; Go module/lock inputs changed. Wallet Keccak source, SDK lock and tsconfig match L01/MBL-6. SDK source/package entry point and build changed even though wallet.ts is unchanged; direct import through dist/index.js is affected. Pay contracts and compensation vault changed; 29 Genesis interface entries match, but manifests changed. This disproves blanket historical inheritance. Changed roots are not proof that all contained functions changed.
- R03/R04/R05/R07/R09/R10/R13 must qualify actual affected interface inputs, not repeat all historical/global suites. R01 remains PARTIAL: original archive bytes unavailable and complete transitive closure of every consumed service interface not proven. Deployed authorities remain NOT ACCEPTED.
