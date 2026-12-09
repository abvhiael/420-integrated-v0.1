# RANDOM-AUDIT-5.3 Gate A security status

Gate A covers pre-testnet engineering. Its acceptance uses the pinned native build, local EVM interoperability, adversarial tests, separate security reviews, and integrity-verified qualification evidence. Pre-testnet closeout requires resolution of applicable critical and high findings, any required Gate A owner sign-off, and the repository merge requirements.

The repository qualification exercises known answers, differential arithmetic, timing, threshold subset agreement, authenticated committee networking, local witness and custody recovery, dual-signature authorization, and EVM lifecycle enforcement.

[Deferred testnet work](RANDOM-AUDIT-5-TESTNET-QUALIFICATION.md#deferred-random-audit-53-live-provider-work) covers deployment approval, infrastructure provisioning, live runtime identity verification, operational keys and governance, live request and recovery drills, and evidence of operational readiness.

Production authorization remains disabled in the provider inventory and release gate.

## RANDOM-AUDIT-5.9 repository qualification and certification

The canonical audit qualifies the Solidity deployment graph, ABI and size limits, targeted static security analysis, deterministic Genesis materialization, local publication, and adversarial contract suites. The cryptographic audit qualifies the pinned native libraries, deployed verifier bytecode, authenticated committee, custody, release guards, and PostgreSQL monitoring. Artifact manifests bind the compiler outputs, toolchain receipts, and results to the qualified commit. The unchanged consumer and Indexer implementation inherits the successful RANDOM-AUDIT-5.7 qualification in [PR #1580](https://github.com/abvhiael/420-integrated-v0.1/pull/1580).

The SHA-bound closeout certificate belongs with the original successful evidence on the `qualification-evidence` branch. Record every required workflow and any unresolved critical or high finding before certifying repository readiness. The certificate covers preparation for the controlled testnet and carries no authority to provision infrastructure, enable signing, or release a production provider. Independent review of the operational cryptography and approval of deployed identities remain release prerequisites.

The provider and witness image uses `cryptography==51.0.1`, which includes the fixes for the bundled OpenSSL advisory [GHSA-537c-gmf6-5ccf](https://github.com/advisories/GHSA-537c-gmf6-5ccf) and the certificate path-building advisory [CVE-2026-69249](https://github.com/advisories/GHSA-jwv3-5hgf-82ww). Qualification exercises the upgraded package across the committee, witness, and custody boundary.
