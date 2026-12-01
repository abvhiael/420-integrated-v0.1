# Genesis V4 consumer reconciliation

The historical V3 commitment, resident bundle, and original evidence remain immutable. The source candidate from PR #1520 is used only by the explicit local V4 rehearsal. No FROZEN_V4 release, founder signatures, or network authorization are claimed.

The dedicated Token deployment workflow compiles and runs all 14 retained Pay/Swap/Bridge resident constructors twice on disposable Anvil chain 31337, checks immutable-only V3-to-V4 runtime changes, constructor storage, wrong-hash rejection, fixed-address and disabled gateway state, and produces independently reproducible manifests. Token qualification binds the manifest SHA-256, V4 authority and a distinct local dependency root, builds twice and executes two full Token deployment rehearsals. The existing V3 CLI remains strict; public plan/publication commands do not admit unsigned V4 bundles. Approved network V4 is deliberately unsupported pending independently authorized final source and resident materialization.

Qualification is not claimed before CI succeeds. No original historical evidence is rewritten.
