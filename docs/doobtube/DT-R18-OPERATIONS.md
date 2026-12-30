# DT-R18 — Operational objectives and incident runbook

Repository qualification targets, not measured production commitments. DoobTube is a private relay and control plane; canonical Media/Storage/Compute own media bytes, processing and financial/resource admission. Measure production objectives on authorized, provisioned testnet services before release.

| SLI | Proposed objective (rolling 30 days) | Measurement boundary |
|---|---|---|
| Public availability | 99.9% successful eligible public requests | Independent edge synthetic health, readiness and actual public feed/playback; intentional suspension separately reported |
| Public feed | p95 <= 1 s | Edge request to completed bounded response, excluding client cancellations |
| Playback | p95 first usable bytes <= 2 s; >=99% eligible successful range responses | Client player measurements; backend route latency is relay duration, not time-to-first-frame |
| Upload | >=99% valid chunk submissions accepted or recoverably reconciled; p95 <= 2 s for a 48 KiB chunk | Owner-confirmed chunk state; exclude deliberate quotas and invalid authorization, measure admission separately |
| Processing | >=99% admitted supported clips reach terminal verified outcome within 5 min for a 60 s input | Canonical Media worker admission-to-confirmed receipt; not inferred from relay counters |
| Live | >=99% authorized clip admissions within expiry, reconnect to current confirmed clip <= 10 s | Actual owner clip sequence and player reconnect; no low-latency continuous broadcast claim |
| Recovery | RTO <= 30 min, RPO <= 15 min for app-owned database | Verified scheduled encrypted snapshot/recovery exercise; canonical owners have independent RPO/RTO |

## Limits and accounting

Default private service: 24 connections, 12 s request budget, 15 s drain, bounded 64 connection maximum, 16 PostgreSQL pool maximum, 128 KiB request envelope. Playback uses at most four concurrent whole-object relay buffers (64 MiB payload ceiling; shared with live clips); lower connection counts reduce the playback limit to preserve control capacity. Compose declares 512 MiB and two CPU cores for the app container; deployment must verify actual enforcement. Canonical staging is limited to 256 MiB and 4096 records, with 16 MiB per upload. Fixed route counters, eight cumulative latency buckets and <=10 log events per second per process. Preserve canonical quotas, DT-R17 durable admission windows and owner resource/Storage authority. No new capacity or Compute spending is authorized by this document. Establish a daily spend limit and owner quota with the operator before enabling live upload/processing; monitor actual bytes, processing seconds and paid-resource receipts on the canonical owner. Set a deployment-specific approved ceiling and suspend new admissions at 80% of it; reject unapproved allocation rather than creating an app-side financial ledger.

## Alerts and response

The checked-in evaluator `doobtube.ops.alerts.evaluate` consumes adjacent protected-metrics snapshots, readiness-failure count, consecutive 30-second capacity samples and backup age; alert routing and collection remain operator deployment configuration. Poll private /v1/health (liveness), /v1/readiness (dependencies, schema, suspension), and /v1/metrics with an independent operator credential. Do not send the credential to browsers. Collect per-replica counter deltas; resets indicate restart. Aggregate cumulative latency buckets, not averages of replica percentiles. Probe real public playback separately. Alert on three consecutive readiness failures (30 s cadence); >1% observed 5xx/incomplete (including cancelled requests) over 5 min with >=100 requests; sustained admission saturation (>80% capacity for 5 min); worker failure growth and owner dead-letter growth; owner capacity/exhaustion or quota alerts; stale backup beyond RPO. Low sample counts require synthetic evidence, not percentage alarms. Escalate confirmed loss of data integrity or authority immediately. Assign an incident owner, record UTC times and affected operation classes, preserve redacted metrics and owner receipts, never log credentials or raw locators.

## Suspension and rollback

Configure limits.suspensionFile to an operator-owned absolute path inside the read-only mounted configuration directory. Provision suspension.example.json with an empty list. Atomically replace the JSON file with selected flags (upload, broadcast, rebuild). Configured invalid/missing state suspends all new admissions. No browser or network mutation endpoint exists. Existing upload resume/chunk/finish/abandon, playback, owner reads and broadcast stop remain available; a suspension is not withdrawal of already-authorized publications and does not revoke in-flight requests. Verify readiness flags and protected metrics, then confirm owner queues/custody before restoring an empty list. Existing live streams can be stopped through their canonical owner. Roll back the exact previously approved image/config with compatible database schema; never downgrade a database blindly. If schema is incompatible, keep admissions suspended and restore the verified compatible snapshot into an isolated instance, reconcile owner receipts, then switch ingress. Rehearse before production use.

## Qualification boundaries

Use bounded local HTTP and disposable owner fixtures for app regression, retained actual canonical owner evidence for unchanged processing/Storage/fencing, and scoped actual owner integration where relevant. Do not label fixture timing as a live SLO measurement. Alert delivery, production budgets, actual deployment rollback and owner availability require provisioned runtime/monitoring configuration. Track them as release gates rather than asserting deployment.
