# Candidate security review (internal, not independent sign-off)

The reference provider implements additive Feldman DKG contributions and local verification, with abort on any missing or inconsistent contribution. Authenticated confidential delivery, reliable broadcast, transcript agreement, complaints, operator authentication and hardened constant-time custody remain release blockers. The Python arithmetic is not constant-time and is for qualification only.

Threshold security assumes fewer than t colluding independent share holders and at least t available valid shares; t holders can evaluate early. A fixed all-provider aggregate requires every provider and permits selective withholding; it does not guarantee unbiased conditional completion. A fallback may introduce selection bias. BN254 security and the custom hash-to-curve/DLEQ transcript require external cryptographic review. No operational key or identity has been approved. Governance must not authorize these candidates until those conditions are satisfied.

No independent reviewer or operational approval is asserted by this document.

## Remaining operational acceptance

Durable reference committee journaling and signed encrypted envelopes are implemented. A network transport with delivery/retry integration, confidential local-share recovery, anti-rollback storage and independently reviewed constant-time custody remain required. Unanimous DKG certification deliberately sacrifices availability during faults; it is not Byzantine consensus. Governance approval binds evidence but does not independently validate reviewer identity or rule out a deliberately approved mock. The operational release gate rejects all activation until a reviewed custody backend and approval trust root exist. Do not treat a passing reference test as release approval.
