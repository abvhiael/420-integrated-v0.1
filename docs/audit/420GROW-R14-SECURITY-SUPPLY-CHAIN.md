# GROW-R14 — Security hardening and supply-chain qualification

Priority P0/P1; CLOSED — local qualification PASS and exact-source integration merged. Release NO_GO.

## Remediation

- Private action JSON: reject duplicate decoded keys, case aliases, unknown fields, malformed UTF-8, null values, non-object requests and trailing values at the HTTP and SQL action boundaries; preserve canonical typed fields.
- Spreadsheet safety: neutralize dangerous leading formula markers, control/format characters and full-width formula markers in every exported field through one shared helper; preserve ordinary text and stored records. Applied to inventory, harvest and scaled dashboard exports.
- Adversarial regression includes unauthorized action/role/tenant, invalid certificate and CSRF proof, real restricted PostgreSQL literal storage and export, malformed UUID injection, source immutability and CSV field boundary round-trip.
- Supply chain: dependency-free frontend lock, pinned toolchain and scanner, module verification, scoped redacted source scan, two clean independently compiled Linux/amd64 static Go release sets and frontend artifact digest comparison, binary-derived CycloneDX SBOM.

## Finding disposition

| Finding | Local disposition |
| --- | --- |
| GROW-AUD-004 | R03 certificate-bound local authority retained; R14 certificate and CSRF adversarial matrix passed. Live native ingress remains R16. |
| GROW-AUD-016 | Scoped supply-chain scans passed; zero detected reachable Go vulnerabilities, zero npm advisories, zero secret leaks. |
| Ambiguous action JSON | Remediated and tested. |
| Inconsistent CSV field neutralization | Remediated and tested. |
| Critical, high, moderate, low scanner findings | None reported in the qualified scope; no vulnerability waiver or suppressions. |

Scope includes Grow runtime and notification owner boundary; actual deployed infrastructure and external provider activation are not represented as locally qualified. No separate desktop scanner execution is claimed. Results are point-in-time and do not guarantee absence of undiscovered vulnerabilities. Continue live R16 operational acceptance; no release authorization.

## Evidence

[GROW-R14](420GROW-R14-SECURITY-SUPPLY-CHAIN.md) local security and supply-chain qualification passed: 56 passing results, zero functional failures, PostgreSQL literal input and export isolation, strict JSON field admission, consistent all-field spreadsheet safety, static analysis, Go reachable-vulnerability scan (21 roots; Go 1.26.12; lib/pq v1.12.0), zero npm advisories at every severity, zero detected secrets, 14 identical clean-build artifact digests, CycloneDX 1.5 SBOM (17 components). [Original run 52153309966](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/52153309966), source `e918b2a1931c8353ec26494be1f209b96c8e8068`: all substantive checks passed; single test alignment error. [Formatting-only run 52155210278](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/52155210278), source `1b652762a823ab21cadee5c5125a03ec7044b9f9`: passed without repeating successful suites. Original [archive](https://github.com/abvhiael/420-integrated-v0.1/tree/65c5f808b3c894c0ac7671725bad74f396c7e23f/qualification/e918b2a1931c8353ec26494be1f209b96c8e8068/grow-r14-security) (38 entries), corrective [archive](https://github.com/abvhiael/420-integrated-v0.1/tree/d705f925055e21e34e4e7d2f466e9ff9ce1c7f7d/qualification/1b652762a823ab21cadee5c5125a03ec7044b9f9/grow-r14-security) (8 entries): 46/46 independently verified. Exact-source integration completed. GROW-AUD-004 and GROW-AUD-016 CLOSED for their scoped local findings; no known critical/high findings from scoped checks. Live infrastructure, separate provider activation and operational acceptance remain gated; release NO_GO.


## GROW-R14 formal closure

[PR #1860](https://github.com/abvhiael/420-integrated-v0.1/pull/1860) merged at `387bb7fdf2d78380dc1a08c331df581d2638bdf6` on 2026-12-27. GROW-R14 CLOSED for qualified local security and supply-chain remediation; exact PR head `4d4df4427b644113bbc252e2cf5af479df450ec0`; 31/31 PR paths match merge inventory; no concurrent main changes. Eight exact-source PR scope checks passed; 139 existing jobs skipped; no successful application tests, scans or builds repeated during correction or integration. All 46 original/corrective qualification entries and one [permanent PR receipt manifest entry](https://github.com/abvhiael/420-integrated-v0.1/tree/e65ee9f8b560259a00ed7733b39fdc502dcb785c/qualification/4d4df4427b644113bbc252e2cf5af479df450ec0/grow-r14-pr-closeout) independently verified (47/47), covering eight PR scope receipts. GROW-AUD-004 and GROW-AUD-016 CLOSED for their scoped local findings; live native ingress and operational acceptance remain R16 obligations. Zero detected Go/npm vulnerabilities or secret leaks in the qualified scope; 14 matching artifact checksums and 17-component CycloneDX SBOM retained. GROW-R15 next proposed; R16 live acceptance outstanding; V2-16 blocked; release NO_GO.
