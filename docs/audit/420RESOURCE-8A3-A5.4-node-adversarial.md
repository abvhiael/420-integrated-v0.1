# A5.4 — Node adversarial qualification

Scope: registered provider, immutable service and expressly authorized node operations. Existing A5.1–A5.3 regressions remain mandatory. New tests exercise the real CapabilityRegistry420, provider collateral, node registry and router.

- Cross-provider registration: correct canonical payload but foreign provider operator, proposed operator, wrong provider scope, forged consent, changed operator, revoked grant; exact consent plus fresh grant is positive control.
- Cross-node update: foreign provider and distinct node operators, provider-only scope, wrong provider/node pair, sibling ID, packed instead of canonical ABI encoding, session scope, wrong action, revocation; exact node grant positive control.
- Service impersonation: all twelve unequal service pairs rejected at registration; four correct pairs accepted; zero, noncanonical label hash and arbitrary unknown service rejected by both registration and canonical identifier; zero operator rejected.
- State changes: unrelated actor, sibling delegation, suspended provider activation by owner and delegate, unchanged state on denial, authorized activation after provider restoration, revoked suspension/retirement/reactivation, terminal retirement.
- Existing A5.2/A5.3 tests cover node-scope offer, receipt, storage and runtime discovery isolation.

No production authorization or ABI/storage change indicated by inspection. Tests must pass CI and hardening; this document is not proof of qualification until exact-HEAD results are retained.
