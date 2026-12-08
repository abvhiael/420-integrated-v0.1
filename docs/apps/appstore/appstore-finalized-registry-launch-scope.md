# 420AppStore launch scope

The supported source is the first-party Go 420Indexer in `indexer/cmd/indexer420`. AppStore reads `GET /v1/registry/finalized-snapshot` and independently verifies the snapshot against its configured execution RPC. AppStore remains a rebuildable catalogue and requires no AppStore contract.

| Integration | Launch requirement |
| --- | --- |
| ProtocolRegistry, execution RPC, Go 420Indexer and durable catalogue | Required to start and refresh the Registry-backed public catalogue. |
| 420Wallet | Required when a user carries out a Wallet action. Browse and detail pages require no wallet. Wallet retains signing, capability approval and confirmation. |
| 420Search | Optional external discovery. AppStore supports local catalogue search. |
| 420Explorer and 420Verify | Optional provenance links and verification evidence. The 420Verify readiness probe controls live verification evidence. |
| 420Identity and 420Trust | Optional public publisher and trust signals. |
| Other Genesis apps | May appear as catalogue entries when admitted. Private app data and integration credentials are outside the catalogue input. |

The public Registry-backed API presents the latest finalized version per service when its on-chain registration profile is `APPLICATION`. Legacy publications with no classification and other component types stay in the rebuildable history. Inactive application entries remain readable with launch actions removed. A configured Wallet handoff requires an active admitted record and valid launch metadata. The separate curated Genesis route presents product scope and expression status. Its entries give users no direct launch or Wallet authorization, including when the corresponding service appears under its hashed Registry ID.

## Release binding

Set `INDEXER_EXPECTED_GENESIS_HASH` and `INDEXER_REGISTRY_RUNTIME_HASH` from the approved release deployment in the Go Indexer runtime. Configure AppStore with the same values via `APPSTORE_EXPECTED_GENESIS_HASH` and `APPSTORE_REGISTRY_RUNTIME_HASH`. Set `APPSTORE_CHAIN_ID=420` and `APPSTORE_REGISTRY_ADDRESS=0x0000000000000000000000000000000000000434`. Each process must use a release-approved RPC that supports the `finalized` block tag and canonical block-hash selectors for `eth_getCode`.

The Indexer copies the finalized checkpoint and its Registry event history under the ingestion lock. It verifies chain ID, genesis, finalized height and block hash, and the Keccak-256 hash of the Registry bytecode at the canonical checkpoint before persisting the anchor. AppStore requires the same identity and finality mode, verifies event block hashes and the checkpoint with RPC, and atomically saves the sorted catalogue with the anchor. If an earlier AppStore file has no anchor, bootstrap rebuilds from the verified feed and checks the previously retained finalized records before replacing the file. Subsequent starts also verify the retained finalized block against RPC.

## Local qualification

Run `APPSTORE_QUALIFY_REGISTRY=1 go test -race -count=1 -v ./appstore/qualification` with Anvil and Cast v1.10.0. The test installs the current materialized ProtocolRegistry Genesis runtime at its canonical address, publishes application and infrastructure records, ingests the real blocks and receipts with the Go Indexer, and rebuilds the AppStore catalogue. It reopens both stores, compares catalogue bytes, and exercises mismatched genesis, runtime, checkpoint and block-hash responses. This test exercises the execution RPC, Indexer ingestion and HTTP API, and AppStore catalogue lifecycle. Live network configuration and service endpoint qualification belong to the testnet roadmap.

## Reproducible qualification and deployment readiness

The AppStore Audit workflow uses one exact candidate checkout and pinned Go 1.23.12, Node 22.16.0, Python 3.12.11, Foundry 1.10.0, Solidity 0.8.24 and lockfile-pinned Playwright Chromium. The workflow stages the AppStore and Verify Registry contract tests with their import closure, runs AppStore, Indexer and Verify consumer tests, exercises restart and Wallet resolution against local Anvil, and drives the production AppStore and Wallet pages in Chromium against deterministic responses. Run the same gates with `bash scripts/qualify-appstore.sh "$(git rev-parse HEAD)" /path/to/new-evidence-directory` after installing the pinned toolchain and browser. The workflow publishes the original per-gate logs, candidate identity, tool versions and SHA-256 manifest. Retain the published evidence on `qualification-evidence` and verify it again from the archive commit.

| Readiness state | Evidence required |
| --- | --- |
| `DEPLOYMENT_ABSENT` | AppStore deployment publication is absent and endpoint fields retain their placeholders. |
| `DEPLOYMENT_PUBLISHED_QUALIFICATION_PENDING` | An authorized official public network and matching AppStore deployment record exist. Live qualification remains pending. |
| `LIVE_QUALIFIED` | The deployment has release-signed live evidence with a valid archive and a passing receipt for each of Registry, Indexer, Wallet, Verify, browser and recovery. |

For public testnet publication, the reviewed `testnet/public-services/appstore/deployment.json` declares schema `420-appstore-testnet-deployment-v1`, `candidate_sha`, `network_manifest_sha256`, `genesis_hash`, `registry_address`, `registry_runtime_hash`, `qualification_signer_sha256` and an `endpoints` object containing `appstore_backend`, `appstore_frontend`, `rpc`, `indexer`, `wallet` and `verify`. The authorized Ed25519 public key is published separately as `qualification-signer.pem` alongside the deployment record. The signer attests to the results of the live checks for that release.

Retain `live-qualification.zip` and its raw detached Ed25519 signature `live-qualification.sig` in the evidence archive. The ZIP contains `SHA256SUMS`, the six original check logs named by check ID, and a `manifest.json` with schema `420-appstore-live-qualification-v1`, the exact deployment record as `identity`, and one `{id, status, receipt}` record per required check. Set `live_evidence_sha256` in readiness to the ZIP digest and run `python3 scripts/verify-420appstore-audit.py --live-evidence-dir /path/to/read-back-live-evidence`. Repository qualification artifacts have a distinct schema and scope. Testnet deployment and execution of the live checks remain on the testnet roadmap.
