# PB-R03 — Ecosystem provider composition

Status: repository implementation candidate; qualification and actual owner bindings pending. Baseline 3763ebe22987600f0a38200c28a1aba007d6da86.

## Implemented consumer paths

The composition loader in puffbuddies/integrations/configuration.py constructs native transports from server-only, operator-approved configuration. The example is intentionally unconfigured, not a deployment. TLS is mandatory outside an explicit local test harness. No browser-controlled origin, redirect, proxy, credential or RPC method is exposed. Runtime availability is not inferred from configuration. Approved Registry release revisions and contract identities are independent configuration, not derived from an untrusted provider response. Registry, Names, Pay and Messenger reads use a private operator RPC with expected chain ID, genesis hash, fresh finalized state, pinned runtime bytecode SHA-256 and EIP-1898 block-hash reads. Registry code hash, active state and release revision must agree with approved evidence. Pay component identity and Messenger router-to-resident bindings are checked. No transaction or public dating registry is introduced.

| Dependency | Executable consumer path | Native owner or limitation |
| --- | --- | --- |
| 420Wallet | SessionAuthenticator-compatible, current Registry release and independently injected owner authenticator | Approved app-specific wallet/session authority required; PuffBuddies absent from services/420id/app-gateway/catalogue.json. Do not reuse another app ID. |
| 420Identity | Strict proof reader and age-verification projection; private approved verifier version/scheme | No approved PuffBuddies age-verification owner implementation found; generic Identity420 credentials are not age evidence. |
| 420Names | Names420.resolve(bytes32), minimized selected public name conclusion | Private RPC; no reverse membership lookup. |
| 420Verify | GET /v1/verify/{chainID}/{address}/{runtimeCodeHash}; bounded deployment evidence | verify/api/api.go, approved protocol deployments only. |
| 420Messenger | Scoped endpoint/block/conversation reads, canonical router getters and resident code pins | contracts/src/messenger; no dating-context chain writes. Actual user-approved handoff/delivery remains PB-R10. |
| 420Notifications | Recipient-bound subscription selection port and exact ID check | notifications/api/service.go owns subscriptions; existing HTTP delivery API is 420Bet-specific, not a PuffBuddies endpoint. Independent recipient ownership and consent binding not established. |
| 420Pay | Scoped PaymentRegistry420.getPayment, Registry component binding and refund/tip projection | packages/420-pay-sdk/src/abi.ts, contracts/src/pay; no signing/custody. Actual checkout remains PB-R13. |
| ProtocolRegistry | getService(bytes32), approved revision and runtime binding | contracts/src/apps/ProtocolRegistry.sol; independent service endpoint pins. |
| 420AppStore | GET /v1/apps, compare selected public service with Registry | appstore/api/discovery.go; no authority from ranking/sponsorship. |
| 420Indexer | GET /v1/status?chainId=, versioned envelope, derived/fresh checkpoint | 420-indexer/src/http-transport.ts and operational-api.ts; no fabricated service ID. |
| 420Explorer | GET /v1/status, consistency/finality/freshness | explorer/api/server.go and explorer/service/service.go; derived only. |
| 420Search | GET /v1/capabilities and /v1/status; canonical checkpoint comparison | search/httpapi/handler.go; no member search or indexing. |
| 420Analytics | GET /v1/status and /v1/metrics; approved time-window public aggregate only | analytics/httpapi/server.go; never submit private dating data. |

## Configuration and operation

Use the example JSON as a schema skeleton; fill exact chain ID and genesis hash from approved deployment evidence, private RPC origin, canonical Registry pin, service revisions and pins, component pins and public service origins. Each contract pin contains address, canonical Registry code_hash and independently established runtime_sha256 of raw deployed bytecode. Service and component maps are explicit, not autodiscovered from URLs. Every supplied HTTPS host must be independently approved and protected against user control. A private RPC is required for scoped Messenger/Pay/Names reads: never submit profile IDs, raw proof or relationship identifiers to a public RPC. Use only backend-authorized account, payment and conversation references when constructing scoped readers. A configured service need not be active; missing/stale/wrong-chain/revision/runtime mismatch fails closed on use. PrivateOwnerPorts must be supplied by actual authenticated owner integrations; no positive default. Analytics metric names are server allowlisted and only public count/time-range values returned. Public status is not proof of underlying authorization. PB-R04 owns executable application gateway, PB-R06 login lifecycle and PB-R10/11/13 actual domain writes and handoffs.

## Qualification boundary and unresolved scope

The focused regression uses a real loopback HTTP listener with fixture responses derived from current owner contracts/routes, not a deployed blockchain node or actual provider services. This checks native socket transport, schema mapping, configuration, registry and scoped domain consumers, privacy and refusal paths. Actual approved Wallet/Identity/Notifications owner implementations, canonical provider-process composition, current Pay artifact evidence and testnet provider configuration are not claimed complete. D09 stays open. No deployed or live functionality is claimed. Do not close PB-R03.01/.04/.10 merely because injected fixture owners pass. No new commercial infrastructure requested.
