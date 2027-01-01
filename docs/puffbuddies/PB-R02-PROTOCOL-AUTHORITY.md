# PB-R02 — Smart contract and protocol authority reconciliation

Status: focused repository consumer/interface qualification PASS; PB-R02 complete upon independently verified integration. Baseline `ab6be07b569b337e0fa15534a657917f0beb682b`; preceding inspected main `5915a69d7cf4576d3962dd3a372ab84eb243a137` differs only by unrelated BongGoggles artwork. No shared Solidity source, Genesis allocation, protocol policy, or deployed configuration is changed.

## Authority inventory and compatibility

| Dependency | Canonical owner/source | PuffBuddies interaction boundary |
| --- | --- | --- |
| Registry | ProtocolRegistry.sol; IProtocolRegistry420.sol; ServiceIds420.sol | Read approved discovery metadata; publication revision (uint32) is distinct from component semantic version and protocolVersion (Registry v4). |
| Identity | Identity420.sol v3; IIdentityCredential420.sol | Generic credential reads do not constitute an adult attestation. Approved private verifier supplies the minimum-disclosure result; no raw proof or chain subject linkage is retained in PuffBuddies. |
| Names | Names420.sol v3 | Optional name presentation; never membership, legal identity or eligibility authority. |
| Wallet | Wallet Core; SmartAccount420, SmartAccountFactory420, CapabilityRegistry420 | Canonical session/account authority only, through provider adapter; no app custody or signing authority. |
| Messenger | MessengerRouter420, MessengerEndpointRegistry420, MessengerBlockRegistry420, MessengerConversationRegistry420, MessengerEnvelopeRegistry420, MessengerReceiptRegistry420, MessengerAuthorization420, MessengerIds420 | Canonical conversation/endpoint/delivery authority; PuffBuddies separately owns consent and revocation. |
| Pay | MerchantRegistry420, InvoiceRegistry420, PaymentRegistry420, PaymentRouter420, SettlementRouter420, RefundManager420, GasSponsor420, AccountingCommitment420, CanonicalSettlementAdapter420, CanonicalSwapHealthAdapter420, PayIds420 | Read settlement/refund conclusions via approved Pay provider; no custody/signing or consent authority. |
| Notifications, AppStore, Analytics, Explorer, Search, Verify | Contract-free service/presentation projections in Genesis dApp map | Capability-limited, non-authoritative for protected decisions. |
| Indexer | Derived infrastructure | No fabricated Registry service ID. |

Current source-of-truth: `contracts/config/genesis-dapp-contract-map.json`, `contracts/src/libraries/ServiceIds420.sol`, `contracts/config/genesis-canonical-addresses.json`, `contracts/config/system-addresses.json`, `config/protocol.json`, Registry/Identity/Pay source and interface files, `contracts/config/420registry-genesis.json`, `contracts/config/420pay-genesis-wiring.json`, `contracts/config/pay/pay-audit-6-deployment-package.json`.

## Reconciliation and remediation

- PB-R02.01: inventory above; no PuffBuddies-specific contract or service ID introduced. Central contract inventory remains centrally owned.
- PB-R02.02: source-declared read interfaces reconciled: Registry current publication/version and component namespaces, Identity credential interface, Pay Payment read projection and enum semantics. Compiled ABI/deployed bytecode correspondence is not asserted from source alone.
- PB-R02.03: Registry, Names and Identity canonical anchor assignments agree between the frozen anchor and authoritative predeploy map. Pay residents are Registry-resolved, not hardcoded. Network chain ID in `config/protocol.json` is null at the baseline; no production chain ID invented. Consumer checks require a positive configured network ID.
- PB-R02.04: all twelve existing service preimages match ServiceIds420; Indexer remains unregistered in this app. New version-bound admission accepts an independently approved Registry publication revision and verifies network, active state and observation freshness using the existing policy. Retain original interface for historical callers; new provider composition in PB-R03 must use the strict path and verify deployed interface/provenance.
- PB-R02.05: approved private eligibility verifier release and scheme are explicitly compared in the new strict consumer path. A generic Identity credential or Identity contract protocol version is not evidence of adulthood. No unsupported issuer, verifier scheme or policy is invented; operational provider selection and actual attestation verification belong to the existing PB-R03/R06 and PB-17 gates.
- PB-R02.06: Pay status decoder binds canonical enum order (FINALIZED distinct from SETTLED). Transient snapshot now represents the canonical tip-inclusive refund accounting, retaining denial of refunded/non-settled entitlement grants. No tip or payer/payment linkage is added to persisted entitlement state.
- PB-R02.07: no public profile, preferences, relationship or consent records; no public dating Registry or contract. No chain write is added. Existing domain boundaries remain canonical.
- PB-R02.08: focused local tests for compatibility helpers passed (4 tests); independently matched Git blob hashes for module and tests. Integrated consumer and current-source regression tests completed successfully, together with affected retained regressions and the canonical service identity verifier. No direct deployed contract calls are claimed.

## Retained evidence and current limits

The PAY-AUDIT-6 package states repository-ready/live deployment pending. Current PaymentRegistry420 source blob `a01957a802f4ef3e1588042c6a1bf01d3e84b378` differs from the package's recorded source blob `2c57d344e36995d17154a1553fc7aac24dc0d7d3`; do not inherit its compiled artifact evidence as a current PaymentRegistry ABI proof. Relevant shared owners must supply current artifact/source correspondence; PuffBuddies does not rebuild or change the entire shared contract inventory merely for this milestone. Deployment binding is false in the retained Pay wiring record. Genesis network activation, live Registry versions, configured private eligibility verifier, provider transport and current deployed code/ABI verification remain explicit actual operational gates; not simulated as completed. Local container Git remote failed DNS resolution and Forge/solc/anvil were absent; focused repository qualification completed via a branch-only workflow. No additional infrastructure spend.

## Qualification scope

Run only affected consumer tests: PB-R02 helper, consumer and canonical-source tests, retained PB-13 cross-app/integration, PB-10 premium, PB-2.4 eligibility proofs; service identity verifier. Do not run unrelated ResourceProtocol, Resource 8A8, authentication, games, global Foundry, Genesis or runtime slice jobs. No deployed-network or complete current compiled-ABI pass is asserted.

## ABI correspondence and qualification receipt

- Retained compiler artifacts `contracts/artifacts/ProtocolRegistry.json`, `Identity420.json` and `Names420.json`: recorded source blob SHA equals each current source blob (respectively `9ab3d53a68b6533978f41e0202e5268f1d615c19`, `9d6bbfecf6cbb406312138acc735c5390513cd5a`, `4cb9b06b4a3febb3bf024c087f3ade1eebdcf31d`); read ABI inspected. This is retained artifact/source correspondence, not a new compilation.
- Current `packages/420-pay-sdk/src/abi.ts` (`c1f44e7b88e8af6d6838f45f8d65afa44281c997`) paymentView signature and all 13 output field names/types/order agree with current `PaymentRegistry420.sol` source, including canonical enum uint8. Older deployment package artifact correspondence remains explicitly unproven.
- Exact qualified implementation candidate: `ebfac2e277f1e8214fa8dfacd7e07ebea04ea76f`.
- [Focused workflow run 53072715270](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/53072715270), job 164343741232: SUCCESS; checkout SHA independently confirmed from log. 43 tests PASS, canonical service identity verifier PASS. No live contract calls or compiled Pay artifact claim.
- [Permanent qualification evidence](qualification/PB-R02-JOB-164343741232.log). Temporary branch-only workflow retired in closure candidate. No other push workflow returned for qualified implementation SHA. No manually dispatched, rerun or cancelled jobs.
- Remaining D09 scope: PB-R03 actual provider-backed integration using approved releases; canonical Pay owner current compiled artifact correspondence; PB-17 deployed network/addresses, code identities and approved eligibility provider. Preserve these open gates. PB-R03 follows PB-R02 integration.
