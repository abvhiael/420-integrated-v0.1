# ANALYTICS-9 — testnet qualification

The testnet launch scope is the Network Overview. Release qualification binds the deployed Analytics binary to the approved Git SHA, published testnet manifest, Indexer endpoint, genesis block, and one fresh Indexer checkpoint. The [Analytics roadmap](420ANALYTICS-ROADMAP.md) defines the launch scope, retention policy, and manifest and receipt fields.

Run the validator against a stable checkpoint after reviewing the deployment and operational receipts.

```sh
ANALYTICS_RELEASE_MANIFEST=./release/deployment.json \
  go run ./analytics/cmd/analyticslivevalidate > live-report.json
```

The repository defaults to `developer-hub/manifests/testnet.json` for network identity. The live validator checks Indexer directly before and after fetching the public Analytics API. It verifies the same qualified checkpoint, the snapshot content hash, published numeric values and methodology records, the advertised scope, and explicit rejection of deferred routes. A release PASS uses schema `420-analytics-release-v1`, mode `release`, and `qualified: true`.

Retain the approved deployment manifest, original JSON report, and the named operational receipts under `testnet/public-services/analytics/evidence/`. The repository verifier checks the manifest, checksums, unique check IDs, and deployment-bound contents before accepting `LIVE_QUALIFIED`.

Operational acceptance covers restart and deterministic rebuild, nonfinalized replacement, finalized regression rejection, outage recovery, and dashboard load. Repository fixtures exercise these behaviors without provisioning a live testnet. The official manifest currently remains absent.
