# DT-R07 canonical indexing and finality

Media/Indexer boundary: Media supplies historical state transitions and explicit complete block coverage; Indexer supplies exact chain/block/transaction/log identities and finalized checkpoint. The consumer must never derive historical rights from today's asset state. The new private history endpoints require an independent read-only credential, never browser access. Historical history is unavailable until the Media owner supplies a complete historically authorized transition source. Public feed uses currently authorized Media ListAssets and GetAsset, with bounded persistent membership snapshots, not historical publication authority. Snapshot order is observed height then ID; not a consensus snapshot. Cursor expires after 120 seconds, is scoped to chain/network/route/page size and fails on a withdrawn prior or current page asset. Requests fail closed on owner outage or unstable enumeration. This intentionally bounds enumeration to 2,000 assets and 32 pages; larger catalogues require an owner-native stable cursor contract.

Schema v4 adds a complete ordered event journal, projection generation and persistent feed snapshots. Migration withdraws unprovable v3 feed rows, retaining finalized block anchors; authoritative rebuild required. Canonical rollback reconstructs affected assets from surviving event history. Rebuild publication and durable job completion share a transaction; read-only acquisition occurs before fenced publication. Sync uses database generation checks and finalized anchor checks, bounded reorg recovery. No new public write or signing authority. Local historical projection is not a public discovery authority.

## Owner journal

The Media API now provides a durable immutable per-block history journal and explicit server composition with the canonical Indexer store. The trusted Media history producer records complete historically authorized transitions and the exact complete canonical log digest. Missing blocks fail closed, forks use distinct hashes, and conflicting rewrites are denied. The repository has no deployed Media API composition or authoritative historical Media/Rights/Storage transition producer (the Media node command only validates operator configuration). The journal is an actual owner-side persistence and resolver implementation, not evidence that historical authority has been provisioned. A complete owner-supplied history and dedicated credential are required before release; do not populate it from current assets, fixtures, or guessed contract logs.

## Trusted owner deployment and import

The owner may integrate directly using `ConfigureJournalProjection` with its current canonical Indexer instance, or use the narrow file-backed operator command. The standalone history listener exposes only the two authenticated read-only endpoints on literal 127.0.0.1. The approved Media ingress must mount those paths at its already-pinned Media origin. It never exposes history writes or supplies a new service identity. In file mode, a fresh existing canonical Indexer snapshot is reopened per bounded request (128 MiB maximum); use in-process composition with the authoritative Indexer for other storage modes or larger history.

```
420media-node projection-history record -indexer-file /var/lib/indexer/canonical.json -journal-dir /var/lib/media/history -chain-id 420 -network testnet -input /secure/owner-complete-block.json
420media-node projection-history serve -indexer-file /var/lib/indexer/canonical.json -journal-dir /var/lib/media/history -chain-id 420 -network testnet -bind 127.0.0.1:8421
```

The record input must come from the trusted Media owner, not a browser or DoobTube. It contains exact chain_id, network, height, hash, complete=true, and events (explicit [] only for genuinely empty complete coverage). Each event has the same fields as the history API. The importer verifies the actual Indexer checkpoint, block hash, full log digest and each transaction/log identity, and denies incomplete coverage and conflicting rewrites. It cannot infer historical Rights/Storage/Media decisions from current assets or certify an untrusted producer. MEDIA_HISTORY_TOKEN is the independent owner read credential; the corresponding DOOBTUBE_MEDIA_HISTORY_TOKEN is supplied only to the private projector. No live owner history, credentials or ingress have been supplied in this repository qualification.

## Qualification

Runs 52652684091, 52653043985, 52653613289: 80 distinct passing tests, owner executable compiled; five independently verified original evidence archives in `qualification/doobtube-dt-r07/RECEIPT.json`. Initial aborted qualification retained, corrected on the targeted source. No live deployment, no historical records fabricated.
