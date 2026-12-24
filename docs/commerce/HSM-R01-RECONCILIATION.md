# HSM-R01 — baseline reconciliation

**Status: CLOSED ON VERIFIED PR MERGE — historical evidence limitation formally dispositioned.**

Baseline `98ac0609a7e8a5968e36235c03f5b8481fcfd45f`, tree `686a192e6a526823af39bb0ff681f3ba054896c6`. Historical COM-7 `2648c0b6df52a375c2d6bdbd2839cdbc607ff113`, tree `f8368ce6462db0449256c34e65a5a57407f44b78`. PR [#594](https://github.com/abvhiael/420-integrated-v0.1/pull/594) was merged 2026-10-10 16:18:39 UTC at `df186868cb87b04ddda93bf2767a43fd4d1404fe`; original evidence is preserved as a point-in-time record. The historical COM-7 merge-candidate SHA is not the actual GitHub merge SHA. No new runtime changes or testnet claims.

## Inventory and evidence

Integration base advanced to `96834ca898f8a692ba1dfa1a8238812ff622c425`; 15 intervening commits were inspected with no overlap in the seven R01 documentation files. Original audited snapshot remains immutable.

Non-truncated Git subtree reads enumerate 74 Commerce files vs 68 at COM-7; 47 focused contract files vs 42, and 2 Commerce SDK files in each snapshot. Of 123 current entries, 84 blobs unchanged, 28 modified, 11 added, none removed within the selected paths. Exact identities are in [HSM-R01-INVENTORY.json](HSM-R01-INVENTORY.json). Shared dependency tree drift does not prove individual consumed interface drift; transitive closure belongs to R02. Deployment readiness remains unverified.

The historical register documents 10 artifacts, 34 workflow records and COM-T01–T16. It retains historical run IDs and SHA/digests; direct run reads returned 404 for seven selected historical runs; artifact-list reads returned 404 for three selected runs; individual artifact endpoints were rejected by the connector. No matching top-level Commerce archive directory was found in qualification or .qualification. Original artifacts were not recovered or independently hashed. Preserve historical claims, never promote them to current PASS or fabricate archival evidence. All ten recorded expiry dates are 2026-10-17. The owner explicitly authorized formal disposition in lieu of recovery. Historical-only evidence is preserved; original artifacts were not independently recovered or verified. HSM-AUD-015 is dispositioned for R01, with assertion-level independently verifiable evidence or narrowly scoped replacement qualification required under R15. No current PASS is granted.

## CI impact

Documentation plus narrow scheduler correction only. Commerce security readiness no longer triggers for docs/commerce-only changes. A workflow-only trigger correction is classified separately from runtime security work. ResourceProtocol and Resource 8A8 retain their existing substantive job bodies, with narrow isolation for High Street documentation and scheduler-only corrections; any ambiguous or mixed changes fail closed. Docs publication and applicable checks remain governed by existing workflow policy. No runtime, contract, SDK or deployment change is introduced.

## Closeout

Inventory, findings register and separate roadmaps completed and independently read back. Original artifacts formally dispositioned as unavailable; replacement acceptance remains mandatory under R15 where applicable. Closure takes effect upon verified integration into main. Next milestone: HSM-R02. Review [acceptance](HSM-ACCEPTANCE.json), [pre-testnet](HIGH-STREET-PRE-TESTNET-ROADMAP.md), and [testnet](HIGH-STREET-TESTNET-ROADMAP.md).
