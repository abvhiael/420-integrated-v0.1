# A7.5 — Economic boundaries and A7 exit

A7.1–A7.4 established canonical session/receipt identities, exact actor and scope authorization, replay resistance, monotonic usage and bounded collateral exposure. A7.5 preserves these guarantees and tests the separation between lifecycle markers and economic discharge.

- markSettled is an authorized CLOSED -> SETTLED marker bounded by immutable maxSpend420 and the exact session grant. It is not evidence of payment, does not transfer funds, alter receipt usage, release reservations or permit reopening.
- Cancellation similarly does not discharge collateral.
- releaseDischargedSession is callable only by the governance-bound controller at its pinned runtime code hash, once per SETTLED/CANCELLED session. The collateral contract accepts release only from the original reservation controller. Governance cannot directly release by virtue of governance status.
- Binding is one-time, governance-only, and requires deployed code. Before binding, release fails closed. Address and runtime code hash are trust anchors, not independent proof of economic discharge. Governance must not bind a permissive, upgradeable or otherwise unqualified controller; the actual payment/discharge verification and deployment belong to RESOURCE-AUDIT-8A.5 (RP-006 payment authority), not this step.
- Release removes the exact reservation/exposure only; it is not a provider payout or consumer payment. Collateral withdrawal remains subject to existing custody, maturity and outstanding obligation restrictions.

The test-only harness exercises the trusted caller boundary, not payment proof. Integrated regressions use real capability registry, resource graph and Vault collateral; test unauthorized markers, scope/limit preservation, no native fund transfer, retained custody and usage, unauthorized and unbound releases, invalid/unauthorized/repeated binding, same-code foreign controller, changed code hash, OPEN/CLOSED release rejection, exact SETTLED/CANCELLED release and replay, and sibling reservation isolation. Existing withdrawal and invariant tests remain in place. No competing settlement implementation, production ABI or storage modification.

A7 exit is conditional on successful qualification and retained evidence. Actual economic discharge remains 8A.5 scope; live controller binding is not performed.
