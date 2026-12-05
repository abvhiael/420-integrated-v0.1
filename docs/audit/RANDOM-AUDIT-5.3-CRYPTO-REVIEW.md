# Candidate security review (internal, not independent sign-off)

The reference provider implements additive Feldman DKG contributions and local verification, with abort on any missing or inconsistent contribution. Authenticated confidential delivery, reliable broadcast, transcript agreement, complaints, operator authentication and hardened constant-time custody remain release blockers. The Python arithmetic is not constant-time and is for qualification only.

Threshold security assumes fewer than t colluding independent share holders and at least t available valid shares; t holders can evaluate early. A fixed all-provider aggregate requires every provider and permits selective withholding; it does not guarantee unbiased conditional completion. A fallback may introduce selection bias. BN254 security and the custom hash-to-curve/DLEQ transcript require external cryptographic review. No operational key or identity has been approved. Governance must not authorize these candidates until those conditions are satisfied.

No independent reviewer or operational approval is asserted by this document.
