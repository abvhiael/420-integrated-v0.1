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
