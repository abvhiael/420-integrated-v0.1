# PT-11 restricted acceptance runtime (not production activation)
The existing BongGoggles account-social handler owns authentication, same-origin CSRF checks and subject-keyed rate limits. Potopoly uses dedicated 2–8 seat PostgreSQL rooms and a revision-serialized, append-only event journal. Apply migration 026 as the existing migration operator and apply runtime-grants.sql to the restricted role. Install Node 22 and the exact read-only repository source tree; configure SOCIAL420_POTOPOLY_MODE=restricted-acceptance, SOCIAL420_POTOPOLY_NODE=<absolute Node executable>, SOCIAL420_POTOPOLY_RUNNER=<absolute repo>/services/bong-goggles-account-social/potopoly-engine-runner.mjs. The service must be unable to modify the runner or imported canonical modules. The child receives only JSON over stdin, a minimal environment, a bounded heap, bounded output and a three-second deadline. No arbitrary command arguments from clients. Production enablement is not authorized here. The online page is a separate public-state interface; local PT-10 remains six seats. A timed-out human receives conservative canonical fallback actions (roll, pass, auction, reject trade, settle/liquidate, end); a bot receives the public-state policy. Reconnect by retrieving the committed room revision. Rematch requires all human seats ready, starts a fresh match ID, and retains the immutable prior journal. No wallet or rewards.

## PT-12 social extension
Apply migration 027 and the updated restricted runtime grants before enabling Potopoly. Facts and completed results are appended atomically with canonical room transitions, including worker actions; the result survives rematch. History and achievements are account-private; rankings require consent, five public all-human completions and block filtering. Room chat requires an occupied human seat; private negotiations require active match membership and only the sender and target can read them. Reports are immutable operator-review records; hiding is personal except the sender may hide their message globally and the host may moderate public room messages. The existing platform block endpoint is used. Explicit sharing of a player's own completed result uses the existing contribution post policy if enabled, not a gameplay reward. No wallet, wager, token, on-chain XP or redeemable value. No historical PT-11 statistics are fabricated: facts are recorded from PT-12 forward; existing incomplete matches, if any, have only observed PT-12 facts. Production remains gated.

## PT-13 durable recovery
Apply migration 029 (after Canasta migration 028) while the Potopoly worker is stopped, then grant SELECT/INSERT only on checkpoints. Every accepted revision atomically appends a compressed exact private room snapshot and opening/closing financial receipt alongside the event, room update and PT-12 facts. The event digest anchors exact snapshot bytes. A damaged mutable document can be read from its verified checkpoint; inconsistent checkpoint/event/metadata fails closed. Room discovery uses the checkpoint roster and active memberships are prioritized. Prior match snapshots remain after rematch. Existing rooms receive a current-revision anchor only. Checkpoints are server-only; storage grows with accepted revisions, so monitor capacity and maintain PostgreSQL backups. Player bill breakdowns are derived deterministically from balances; the jackpot's actual bill inventory is preserved exactly. Browser pending commands survive reload in tab-scoped session storage; server checks expected subject, revision and request ID. Device switching restores committed state, not unsent drafts. The established 90-second human timeout remains; a human deadline overdue by over 15 seconds receives a fresh recovery window rather than an immediate timeout action. Ordinary legal timeout actions remain. Production activation is not authorized here.

## PT-16 production activation (operational gate)

The production mode is opt-in, with SOCIAL420_POTOPOLY_MODE=production,
SOCIAL420_POTOPOLY_RELEASE_AUTHORIZATION=pt16:c04b7e17737366debafa4b6d61ea9193c98761a5:52018137729,
Go 1.26.12, Node 22 and the absolute read-only runner path described above. This
authorization identifier is an evidence pin, not a secret or a substitute for
production readiness. Before enabling: confirm the live database identity and
backup, apply canonical migrations 026–030 in order through the migration operator,
apply the exact restricted grants, verify the runtime role and Node probe, deploy
the exact qualified backend, and exercise distinct real authenticated accounts
through the canonical proxy. Roll back to disabled if readiness or live acceptance
fails. Never grant schema ownership to the runtime role. Do not enable other games
or change shared account configuration to release Potopoly.

On 2026-12-26 Neon rejected the production schema inspection with HTTP 402
(account or project exceeded quota); Render auto-deploy is off and its last live
social deployment is 9db4f0635ddf6402c4eb8d74c554c203220012f9. No production
database mutation, backend deployment or multiplayer activation is asserted.
Wallet-free publication can proceed separately. PT-15 AI ordering and seat
fairness findings remain documented; no balance changes are included.
