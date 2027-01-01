# PB-R04 — Executable backend and application composition

Status: executable backend, exact-source focused qualification PASS; repository milestone complete upon verified integration. Live deployment remains separate.

## Start the independent service

Install the runtime dependency with Python 3.12:
python -m pip install -r puffbuddies/requirements.txt

Copy runtime-config.example.json to a private operator-controlled absolute path
outside the repository, fill actual approved values, and supply PB_RUNTIME_CONFIG
with that path. Supply distinct PB_WALLET_READ_KEY, PB_IDENTITY_READ_KEY and
PB_NOTIFICATIONS_READ_KEY environment secrets. Never include owner control
credentials, issuer keys or live secrets in this app. The provider_config
references the existing PB-R03 operator configuration; actual canonical
chain, Registry release and contract runtime pins remain required. The private
owner bindings use the qualified PB-R03 TLS read endpoints and approved
420identity-pb-v1 / ed25519-minimum-disclosure-v1 release. Configure trust
for the actual private CA in the Python trust store. No dev/test bypass is
accepted by the executable.

Create a private 0700 state directory, provision the server certificate and
private TLS key, configure a literal private/loopback bind and explicit HTTPS
Host allowlist. Run:

    python -m puffbuddies

The listener uses TLS 1.2+, bounded socket reads, a private bind and no
forwarded-header trust. This is a single-process pre-testnet service, not a
public hosting topology. PB-R17 owns reverse-proxy, production WSGI server,
deployment and operational infrastructure. The command has graceful SIGTERM
and SIGINT shutdown, minimal startup failure reporting and no request logs
containing authorization or payloads.

## Runtime ownership

The existing PB-14 transport and WSGI adapter are retained. The adapter now
uses server time rather than a zero/default request timestamp; query strings
are not discarded and multipart content-type metadata reaches the gateway.
The transport continues to authenticate, enforce effective HTTPS/host/origin,
rate, replay and bounded request schema. Nonfinite and deeply malformed JSON
fail closed. The gateway owns the application transactions, canonical state
machine transitions and domain authority. Its route table is checked against
the existing transport's exact 18 route IDs.

The local RuntimeStore uses stdlib SQLite with a private 0600 database,
transactions, compare-and-set canonical records, independent local
revocation generation, opaque per-subject random profile ID (only a scoped
hash of upstream subject is indexed), persistent replay reservation and rate
state. No raw bearer or wallet/profile map is exposed. SQLite is a useful
single-instance pre-network implementation, not the PB-R05 PostgreSQL physical
schema, backup or production migration qualification. Those gates remain.
Protected data is filesystem-private, not claimed encrypted at rest; production
key-management and access-controlled media/evidence retention are later gates.

## Route/function reconciliation

| Transport route | Actual gateway path |
|---|---|
| session | Wallet owner authentication, local opaque subject mapping/current lifecycle |
| eligibility | Fresh Identity verifier challenge, canonical minimum-disclosure projection, initial lifecycle |
| profile GET/PUT | Domain profile load/create/edit, explicit field bounds, preferences/coarse approved cell, generation |
| profile/media | One bounded multipart photo, Pillow format-limited full decode and metadata-stripping JPEG re-encode, private storage and domain media reference |
| discovery | Current eligibility, lifecycle, canonical pair state, approved same-cell proximity, preferences and visibility through PB-4 |
| relationships/action | PB-5 LIKE/PASS, current reciprocal intent and generation, atomic match formation |
| matches | Current PB-2.9/relationship authorization and field visibility |
| messenger/entry | Matched-pair authorization, transient trusted bindings, PB-6 native endpoint/block reader and owner handoff adapter |
| notifications | Current participant and approved owner feed adapter; minimized labels only |
| notifications/device POST/DELETE | Recipient-scoped PB-R03 subscription ownership, current consent for registration, approved device owner adapter |
| safety/action | PB-8 block, PB-5 unmatch, private report evidence and canonical case metadata |
| profile/visibility | PB-3 visibility version/generation; private defaults, explicit discoverability |
| lifecycle | PB-3 activation/reactivation, deactivation, deletion request and generation |
| deletion/status | Actual canonical lifecycle, not fabricated completed purge |
| verification | PB-9 current bounded indicators; no reputation score |
| premium/entitlements | PB-10 feature evaluation, actual current Pay reconciliation required for existing paid entitlements |

HandoffPorts is an explicit dependency injection interface for trusted
Messenger binding/entry, Notifications feed/device, and Pay reconciliation.
These operations perform the current canonical checks before owner calls and
never synthesize successful handoffs. The existing owners do not provide the
complete authorized account-binding/entry, notification delivery/device or
checkout reconciliation contracts yet; unconfigured operations return 503
(or 403 for denied authority). PB-R10/11/13 retain the actual operational
owner handoffs, not a mock-only production transport. No browser-supplied
profile/identity/wallet binding is trusted. PB-R06 owns the normal login
journey and issuer enrollment, PB-R07 owns private photo serving and full
profile/preference management, PB-R08 owns richer approved coarse proximity,
PB-R12 owns complete moderation, evidence retention and deletion processor.
Do not claim physical account deletion, real notification delivery, public
media access, payment completion or live testnet deployment here.

The web's existing payload names and response envelopes are preserved.
About/prompt lengths now match canonical 500/300 limits, and coarse area is an
operator-approved opaque cell code, not free-form location. Same-cell discovery
is enabled only if both subjects supplied a configured cell; unknown
cross-cell distance is never guessed. All new fields default private and
media references are self-only. Existing visibility and match gates remain.

## Scheduled maintenance, health and recovery

A bounded worker removes expired replay/rate/audit records, persists
eligibility expiry with a generation advance, and probes actual configured
owner dependencies with synthetic nonmember/invalid-token references. It never
creates an account, match, paid feature or notification delivery. Healthz
reports process liveness; readyz reports recent successful probes of the
required Wallet/Identity/Notifications read authorities and local store.
Both are minimal TLS/Host-bound responses. Optional operational handoffs are
route-specific unavailable gates, not covered by core readiness.

Each protected ordinary request obtains fresh eligibility; upstream outage,
wrong chain, stale release, unknown, expiry or revocation cannot be converted
into cached positive authority. Transactions rollback on domain denial or
dependency failure, while replay reservation stays consumed. Privacy-reducing
actions (hide, deactivate, block, unmatch, request deletion) do not require a
positive eligibility result. Worker recovery requires fresh successful probes.
The full PostgreSQL, distributed idempotency, atomic external delivery and
disaster recovery requirements remain explicitly scoped to their later
milestones.

## Qualification

One temporary branch-only focused job compiles the source, installs the pinned
Pillow runtime dependency, generates a test-only TLS certificate, invokes
the independent executable in a separate process using real configured TLS
provider transports, exercises the actual domain gateway and storage over
HTTPS, verifies restart/replay, worker expiry and failure/recovery, and runs
only the changed PB-14 transport and PB-16 source/privacy regressions plus
the affected web static schema check. Canonical chain and owner responses in
this test are local fixtures; PB-R03's real owner-side TLS qualification is
retained unchanged. No live infrastructure or additional spend is required.

## Qualification and closure receipt

Exact source commit 966bfe5dfc79b32746fa33cfafb358ebd15af50e; [run 53159251378](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/53159251378), job 164615824853: 20/20 tests passed (3 executable runtime integration/recovery tests, 11 changed PB-14 transport checks, 6 PB-16 security/privacy checks). Source compilation, Pillow dependency installation, independent TLS backend process, invalid-configuration CLI exit, and affected web static schema checks passed. Actual runtime gateway, SQLite transactions, HTTPS socket path, two-profile eligibility/profile/media/visibility/matching/safety/lifecycle flow, private report storage, restart, replay and worker expiry were exercised. Canonical RPC and external provider responses were controlled TLS qualification fixtures; PB-R03's actual local owner-process qualification is retained. No live hosting, actual issuer enrollment, operational Messenger/Notifications/Pay handoffs, or production PostgreSQL is claimed. The independent local service uses configured native provider transports; optional operational routes deny unavailable owners. The branch-only temporary workflow is retired in the evidence commit with no runtime changes after passing qualification. No manual dispatch, duplicate run, unrelated workflow or expenditure. [Retained log](qualification/PB-R04-JOB-164615824853.log) and [qualification receipt](qualification/PB-R04-QUALIFICATION-RECEIPT.json). Repository PB-R04 exit satisfied upon verified integration; next PB-R05.
