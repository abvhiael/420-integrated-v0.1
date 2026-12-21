# SmokeSignals acceptance register

## SS-01 — CLOSED upon authorized merge (repository foundation scope)

| Acceptance item | Verified result |
| --- | --- |
| Application namespace and inactive post-Genesis identity | PASS; no fabricated registry ID or activation |
| Master artwork, selected logo and asset provenance | PASS; source reference inventory recorded outside publication |
| PNG names, dimensions, RGBA, transparency, integrity and SHA-256 | PASS; 67/67 PNGs |
| Explicit publication allowlist and size budget | PASS; 64 PNGs, 3,121,500 bytes below 3,500,000-byte budget; 3 superseded wordmarks and 8 placeholders excluded |
| Reusable design tokens, controls, navigation, textures, dynamic text | PASS; 4/4 Node tests |
| Asset publisher and negative tests | PASS; 2/2 Python tests |
| Backend, mobile, integrations and testing boundaries | Established; no later-phase functionality claimed |
| Roadmap, economic and authority boundaries | Documented and unchanged |
| Dedicated dependency-aware CI | PASS; exact-branch isolated push and browser-only correction paths; no ResourceProtocol workflows launched |
| Chromium rendering of built foundation preview | PASS at 360×800, 390×844, 768×1024 and 1440×900 |
| Original qualification evidence | Permanently retained and independently verified |
| Formal closure | Effective upon authorized merge; no deployment or social/economic activation |

**Qualification provenance:** exact corrected implementation `1fb523dc1a97a241cb639c29fa799492c4f50c13`. [Original run 50908985513](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50908985513) passed the artwork build and six non-browser tests but failed a Chromium locator because both a status message and output counter have status semantics. [Browser-only run 50909490667](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50909490667) passed the corrected locator and all four viewports; it independently checked identical non-browser inputs against `fad7605e6352ffc09747e0ab6d2df9b9c870b33e`. No unrelated or duplicate tests were run. The earlier workflow as a whole is recorded as failed, not a passing workflow.

**Archive:** [immutable commit-addressed original evidence](https://github.com/abvhiael/420-integrated-v0.1/tree/10ae84fc196aa27c95ceaf2056db2e8f33de5920/qualification/1fb523dc1a97a241cb639c29fa799492c4f50c13) on qualification-evidence, verified by [archive-only run 50910057479](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50910057479) and independent artifact download/CRC/SHA-256/PNG inspection. Ten outer archive entries and seven artifact-internal digests verified. Original ZIP SHA-256: `27ff224bb111676de32e726d4dad8c7b5305bbe9328f0e241e1113b886c5aeee`. Archive branch administrative protection has not been independently established.

**CI and reconciliation:** ResourceProtocol Audit and Resource 8A8 retain their existing security definitions. SS-01 qualification uses branch-specific push triggers, with the browser-only correction separated from the original six tests. The six intervening main commits through `15f39dba56b3cb842f45892140372f303f955c07` affect DOOBr files only; no SS-01 tested input changed. This acceptance/roadmap reconciliation changes documentation only, without re-running qualification; mandatory branch protections remain applicable.

**Scope limit:** The foundation demonstration is not the final app. Small-screen preview navigation labels can wrap within the buttons and the sample counter is tightly spaced; the approved responsive layout and visual polish are already within SS-02. No additional qualification scope is introduced. Identity, publishing, rewards, services and production launch remain inactive. SS-02 through SS-20 remain pending.
