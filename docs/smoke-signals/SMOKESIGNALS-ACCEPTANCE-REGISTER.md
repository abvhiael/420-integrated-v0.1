# SmokeSignals acceptance register

## SS-01 — implementation candidate; formal qualification pending

| Acceptance item | Candidate evidence / status |
| --- | --- |
| Application namespace and inactive post-Genesis identity | Implemented; no fabricated registry ID |
| Master artwork, selected logo and asset provenance | Reference inventory recorded; source artwork remains outside publication |
| PNG names, dimensions, RGBA, transparency, integrity and SHA-256 | 67 PNGs verified locally against the manifest and original repository Git blob IDs |
| Explicit publication allowlist and size budget | 64 PNGs, 3,121,500 bytes, below 3,500,000-byte budget; 3 superseded wordmarks and 8 placeholders excluded |
| Reusable design tokens, controls, navigation, textures, dynamic text | Implemented; 4 focused local Node tests passed |
| Asset publisher and negative tests | Implemented; 2 focused local Python tests passed |
| Backend, mobile, integrations and testing boundaries | Established; no functionality claimed beyond SS-01 |
| Roadmap, economic and authority boundaries | Documented |
| Dedicated CI workflow | Implemented with explicit foundation inputs; documentation/acceptance updates and later app-only files do not retrigger SS-01 |
| Actual Chromium rendering | Not verified: local browser navigation to the preview returned ERR_BLOCKED_BY_ADMINISTRATOR |
| Exact-head GitHub qualification and permanent evidence | Pending; no pass claimed |
| Merge and formal closure | Pending |

Local checks were run against the implementation/test blobs of candidate 54efe2134a2a4e1875b224fe34e16bb2fe21f4f9 (Node 22.16.0; Pillow 12.3.0, not CI-pinned 11.3.0). This record is not a replacement for exact-head CI or permanent original evidence. The subsequent source-provenance and path-filter refinement does not modify tested implementation bytes.

The ResourceProtocol Audit and Resource 8A8 PR path filters currently include all workflow changes. Branch-only preservation avoids initiating those PR workflows; no mandatory check may be bypassed. No live deployment performed. All later phases pending.
