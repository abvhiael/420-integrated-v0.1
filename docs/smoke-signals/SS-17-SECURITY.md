# SS-17 security and economic integrity

Repository qualification only. Production authority, signing, deployment and live service acceptance are unchanged.

## Implementation

- Strict bounded JSON object parsing rejects malformed UTF-8, duplicate Unicode case-folded keys at every depth, ambiguous content headers, trailing values, excessive nesting and unknown application-schema fields. Canonical RPC responses allow additional protocol metadata but reject duplicate keys and malformed representations; quantities are bounded to uint256.
- Profile search rejects malformed, repeated and unknown query parameters. Existing parameterized persistence, authorization, media normalization, CSP and safe rendering are preserved.
- Restricted participants can revoke but not grant reward consent; concurrent reward preparation reuses one source and does not mint new eligibility on consent changes.
- All nine private configuration reads enforce owner-only regular-file permissions, descriptor identity, bounded reads and strict decoding. All three database configurations enforce verify-full TLS and validated options. No application secret, signing material or financial authority is added to the browser or native client.
- Build backend from the repository root using `bash smoke-signals/qualification/build_backend.sh /absolute/path/smoke-signals`. The scoped production executable rejects startup with an older or nonstable Go toolchain; qualified build pin is Go 1.26.12. Root go.mod and other applications' toolchains are unchanged.

## Qualification inventory

- Initial [51402615482](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51402615482): 15 application/PG race tests and five actual 420ID HTTP tests passed. Four attention tests passed, including SS-17 relay/beneficiary substitution; creator selector matched zero and is not counted. Initial dependency scan found 41 reachable old-Go standard-library advisories; historical failing audit preserved rather than suppressed.
- Corrected [51404689937](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51404689937): seven creator tests passed; actual sponsored settlement with disposable canonical Anvil contracts passed. Three private configuration/toolchain, seven application and five actual HTTP tests passed under patched Go 1.26.12; patched executable built. Govulncheck scanned the actual backend reachability, two modules and patched standard library, and reported no vulnerabilities. Prior application and attention passes remain valid for unchanged inputs; HTTP/media tests requalified because standard library and parser changed.
- Browser job in that run failed before the XSS assertion because the historic home publishing link no longer exists. Corrected security-only test opens current compose route, preserving actual Chromium, SSO, PostgreSQL, persisted malicious text, guest read-only view and CSP checks. [51405390282](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51405390282) is the dedicated correction. PASS: actual persisted XSS safe rendering, CSP, guest read-only view and zero dialogs; original artifact 17693976146.
- Invalid intermediate workflow [51404587927](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51404587927) started zero jobs; corrected quoting. Archive-only initial [51404941752](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51404941752) failed to normalize "./" in checksum filenames; corrected archival [51405517213](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51405517213) retains seven originals and independently verifies repository byte readback. PASS; final browser archival [51406022661](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51406022661) PASS. [permanent verified archive](https://github.com/abvhiael/420-integrated-v0.1/tree/63e05ef6e6075d09b6452aa9f13cd4e4eb660cd1/qualification/ss17-security): eight original ZIPs, 32 internal checksums, API digest/size, ZIP CRC, exact source, Git blob identity and independent readback verified.

## Exit

Corrected browser evidence and permanent integrity verification complete; acceptance reconciled. Await authorized merge and formal closure (PR #1758). No unrelated application, ResourceProtocol, Resource 8a8 or broad runtime suite requested. No live deployment or real financial settlement claimed.
