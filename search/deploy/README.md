# 420Search runtime deployment — SEARCH-8

`search420` is the genesis 420Search runtime. It serves the versioned Search API at `/v1/*` and the embedded 420Search web application at `/` from one process.

## Authority boundary

420Search is a rebuildable discovery projection, not canonical protocol authority. The runtime:

- requires a qualified 420Indexer HTTP endpoint;
- never connects directly to node420 JSON-RPC;
- never owns chain ingestion, finality or reorg processing;
- fails closed when the Indexer is wrong-chain, stale, not ready or violates the non-authoritative consumer contract;
- exposes only the frozen public Search domains;
- does not index private Messenger, private Commons, private Identity, encrypted Resource payloads or raw Attention telemetry.

## Environment

| Variable | Required | Default | Purpose |
| --- | --- | --- | --- |
| `SEARCH_INDEXER_URL` | yes | — | Qualified 420Indexer base URL. |
| `SEARCH_LISTEN_ADDR` | no | `:8421` | HTTP listen address. |
| `SEARCH_CHAIN_ID` | no | `420` | Required chain ID. |
| `SEARCH_STALE_AFTER` | no | `2m` | Maximum accepted Indexer head age. |
| `SEARCH_INDEXER_TIMEOUT` | no | `10s` | Timeout for Indexer HTTP calls. |
| `SEARCH_SHUTDOWN_TIMEOUT` | no | `10s` | Graceful shutdown deadline. |
| `SEARCH_PUBLIC_COMMONS_VISIBILITY` | no | `public` | Canonical public Commons classification. Accepts `public` or the Commons V1 PUBLIC bytes32 ID. Private or restricted values prevent startup. |

`SEARCH_INDEXER_URL` must be an HTTP(S) URL for 420Indexer. There is intentionally no `SEARCH_RPC_URL` or node420 endpoint.

## Endpoints

- `/v1/search`
- `/v1/suggest`
- `/v1/resolve`
- `/v1/capabilities`
- `/v1/health`
- `/v1/readiness`
- `/v1/status`
- `/` embedded 420Search UI

Health/readiness/status are Search operational views derived from the qualified Indexer consumer boundary. They are not consensus or canonical chain authority.

## Container

Build from the repository root:

```sh
docker build -f search/deploy/Dockerfile -t 420search:search-8 .
```

Run:

```sh
docker run --rm -p 8421:8421 \
  -e SEARCH_INDEXER_URL=http://indexer420:8420 \
  -e SEARCH_CHAIN_ID=420 \
  420search:search-8
```

The process logs one JSON startup record that states the chain requirement and explicitly records `canonicalAuthority:false` and `directRpc:false`.

## Production expectations

Run behind the ecosystem ingress/TLS layer. Apply external request-rate controls in addition to SEARCH-6.3's in-process admission hooks. Probe `/v1/health` for liveness and `/v1/readiness` for traffic admission. Do not route production traffic when readiness is `503`.

The Search database/index, when introduced by deployment infrastructure, is disposable/rebuildable state. Operators must never treat Search storage as a source of canonical protocol truth.

### Search checkpoints and pagination

The Search API reports the chain ID, indexed height, indexed block hash, and Indexer finality policy. In confirmation-depth mode it reports a safe height and the confirmation depth. In finalized mode it reports the finalized and safe heights. Head mode reports the indexed checkpoint alone.

Cursor v2 binds the query and ranker to that checkpoint and finality context. A changed checkpoint or an older cursor returns HTTP 409 with `snapshot_changed`. Restart from page one without the cursor. The browser clears stale results and offers that restart.

Search verifies Indexer status before collection, at adapter status reads, and after collection. The Indexer serves these reads over separate HTTP requests, so the guard detects observed changes and conflicting tip provenance. The Indexer API does not provide a multi-request database snapshot.

### Release discovery qualification

Build the Search image with the full SHA of the checked-out release. Release qualification verifies this SHA against Search API responses.

```sh
docker build -f search/deploy/Dockerfile --build-arg SEARCH_RELEASE_SHA="$(git rev-parse HEAD)" -t 420search:release .
```

Copy `testnet-validation-manifest.example.json` and replace the illustrative deployment and seed values with approved records. Use the same Indexer base URL in the manifest and in the deployed Search configuration. Run the validator from a host that can reach both services. It verifies the Search build SHA and configured Indexer endpoint identity, reads genesis directly from the Indexer, and compares the recorded chain ID, indexed block hash, and finality context with live observations.

```sh
SEARCH_LIVE_MANIFEST=./release-qualification.json searchlivevalidate > search-live-report.json
```

Release mode is the default. Retain the manifest and the JSON report for the candidate. A release PASS requires `mode: "release"`, `qualified: true`, and one passing, unambiguous seed record per approved domain. Each probe uses an exact typed query and checks the returned canonical source key and authority at the manifest checkpoint. Run while the deployment checkpoint is stable. If the Indexer advances, record a newly approved checkpoint and rerun the complete qualification.

For operational diagnostics, use `SEARCH_LIVE_MODE=diagnostic SEARCH_LIVE_URL=https://search.testnet.example searchlivevalidate`. Diagnostic reports always carry `qualified: false`.

### Repository release gate and retained evidence

The audit distinguishes `MANIFEST_ABSENT`, `NETWORK_PUBLISHED_SEARCH_PENDING`, and `LIVE_QUALIFIED`. Publication is recorded by the official `developer-hub/manifests/testnet.json` file. Publishing it changes Search readiness to pending until evidence for an approved Search deployment is available.

For a live readiness declaration, commit the reviewed originals under `testnet/public-services/search/evidence/`:

- `deployment.json` is the approved release manifest passed to `searchlivevalidate`.
- `search-live-report.json` and `search-smoke.json` are the original JSON reports from the deployed services.
- `operations.json` uses schema `420-search-live-operations-v1`. Its `deployment` object repeats the manifest's `releaseSha`, `searchUrl`, `indexerUrl`, `chainId`, `genesisHash`, and `checkpoint`. Its `checks` array contains unique `name`, `passed`, and `sha256` records for `wrong_chain`, `stale`, `unavailable`, `invalid_provenance`, `restart`, `rebuild`, `bounded_reorg`, and `recovery`. Each record hashes `receipts/<name>.json`, which carries the same deployment binding, check name, pass result, and recorded `observations`.
- `index.json` uses schema `420-search-live-evidence-v1`. Set `networkManifestSha256` to the published manifest's file digest. Its `sha256` object maps the four top-level evidence filenames above to their file digests.

Set the readiness backend URL to the verified Search URL and the integration status to `INDEXER_V1_CONSUMER_LIVE_QUALIFIED` when declaring a live pass. Evidence review establishes approval of the retained originals. The repository verifier checks their digests, identity binding, and required results offline.

Pull requests, affected changes merged to main, and manual runs qualify the exact checked-out SHA. Each run publishes a checksummed artifact with the candidate SHA, attempt, test output, tool versions, and container identity. The workflow requests 90 days of retention, subject to the repository cap. Archive release-candidate results on the qualification-evidence branch before the actual expiry shown by GitHub.
