# HSM-R01 — baseline reconciliation

**Status: PARTIAL — independent historical artifact recovery outstanding.**

Baseline `98ac0609a7e8a5968e36235c03f5b8481fcfd45f`, tree `686a192e6a526823af39bb0ff681f3ba054896c6`. Historical COM-7 `2648c0b6df52a375c2d6bdbd2839cdbc607ff113`, tree `f8368ce6462db0449256c34e65a5a57407f44b78`. PR [#594](https://github.com/abvhiael/420-integrated-v0.1/pull/594) was merged 2026-10-10 16:18:39 UTC at `df186868cb87b04ddda93bf2767a43fd4d1404fe`; original evidence is preserved as a point-in-time record. The historical COM-7 merge-candidate SHA is not the actual GitHub merge SHA. No new runtime changes or testnet claims.

## Inventory and evidence

Non-truncated Git subtree reads enumerate 74 Commerce files vs 68 at COM-7; 47 focused contract files vs 42, and 2 Commerce SDK files in each snapshot. Of 123 current entries, 84 blobs unchanged, 28 modified, 11 added, none removed within the selected paths. Exact identities are in [HSM-R01-INVENTORY.json](HSM-R01-INVENTORY.json). Shared dependency tree drift does not prove individual consumed interface drift; transitive closure belongs to R02. Deployment readiness remains unverified.

The historical register documents 10 artifacts, 34 workflow records and COM-T01–T16. It retains historical run IDs and SHA/digests; direct run reads returned 404 for seven selected historical runs; artifact-list reads returned 404 for three selected runs; individual artifact endpoints were rejected by the connector. No matching top-level Commerce archive directory was found in qualification or .qualification. Original artifacts were not recovered or independently hashed. Preserve historical claims, never promote them to current PASS or fabricate archival evidence. Recover elsewhere if available; otherwise require explicit evidence limitation disposition and narrowly scoped replacement qualification where needed.

## CI impact

Documentation-only path. Existing Commerce service/builder/contract/refund triggers exclude these paths; ResourceProtocol Audit and Resource 8A8 filters do not select docs/commerce. Global Solidity and Integrated Qualification are manual. Commerce security readiness includes docs/commerce/** on pull_request and would run broad security checks; do not open a PR until safe trigger isolation or relevant mandatory authorization is established. Docs qualification is PR-triggered and Docs Pages is main-push-triggered; neither is invoked by publishing a dedicated non-main documentation branch. No workflow dispatch, merge or deployment performed.

## Closeout

Inventory, findings register and separate roadmaps prepared; independent archive recovery and merge remain open. Review [acceptance](HSM-ACCEPTANCE.json), [pre-testnet](HIGH-STREET-PRE-TESTNET-ROADMAP.md), and [testnet](HIGH-STREET-TESTNET-ROADMAP.md).
