# SP-1 — Spades artwork integrity and publication

Status: CLOSED — repository-qualified artwork and publication milestone, integrated into main on 2026-12-23.

Source inventory: 248e57b9ea1382a3572442dfc87c3d61b9fcf20c. All 166 PNGs: 52 faces, one back, logo, wallpaper, 111 UI assets. No gameplay or catalogue activation is authorized.

Manifest pins each filename, Git blob and size and the SHA-256 digest of the sorted per-file checksum list. The validators derive the individual checksums. Cards are 250 × 350; only the wallpaper is opaque. Only the burgundy table mat is admitted. Source placeholders a and ui/a are excluded.

Local visual review: all four suits represented A through K; 12 visually distinguishable cannabis-themed courts (single-ended illustrations, not exact mirrored Bicycle reproductions). Blank player panel contains no names, bid or trick values. The 36 numerical cards passed local connected-component pip count. Static Pass artwork is not authorization to pass a bid. Exact checkout verification must bind the reviewed local artwork to repository bytes.

Independent limits: 16 MiB compressed, 48 MiB decoded RGBA; exact totals 13,064,852 and 36,641,176 bytes. Manifest ≤48 KiB; runtime references ≤2 KiB. Existing budgets unchanged.

Qualification: npm run build; node scripts/qualify-web.mjs; node scripts/qualify-spades-art.mjs; sha256sum -c qualification/sp1/SHA256SUMS from repository root. Exact-checkout qualification PASS at `5e91fd9741b8a03b7a6f46145b47ca823081518e` ([run 51406541586](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/51406541586)). Both original evidence members have been transferred to Git with exact original Git blob identities; independent exact-commit repository readback confirmed both original extracted member identities, all 166 checksum entries, and the full original successful job log. Evidence archive commit: `de51965bff04a774e457163a5ab90fa1f02587df`.

## Final acceptance

| Requirement | Result |
|---|---|
| Exact 166-file inventory; 52 unique faces and back | PASS |
| 250 × 350 cards, transparent exterior; wallpaper opaque | PASS |
| Rank and suit review; 36 numerical pip counts | PASS |
| Twelve distinct cannabis-themed courts | PASS; single-ended uploaded illustrations retained |
| Logo, wallpaper, frames, controls, decorative UI | PASS |
| Exclusive burgundy table mat; blank dynamic player panel | PASS |
| SHA-256 pins and manifest; 166 published checksums | PASS |
| Actual frontend build and independent static publication gates | PASS |
| Compressed and decoded scoped budgets | PASS |
| Three negative artwork integrity checks | PASS |
| Go verifier correction, four positive and seven negative cases | PASS |
| Evidence archive integrity | Original ZIP verified; original extracted members pinned; full successful job log retained |

Permanent evidence: repository directory `qualification/sp1/`, including original `ARTWORK-QUALIFICATION.json`, original `SHA256SUMS`, successful job log and artifact provenance. No gameplay, catalogue activation or live deployment is claimed. SP-2 through SP-10 remain separate milestones.

## Integration and closure

The qualified implementation commit `5e91fd9741b8a03b7a6f46145b47ca823081518e` and archive commit `de51965bff04a774e457163a5ab90fa1f02587df` are retained in main ancestry. Integration preserves all intervening changes from main at `538cf88cf1632e1d8c24a086a1b345d10dd2af12`; the intervening changed paths do not intersect the qualified Spades or BongGoggles frontend dependency set. The integration commit makes no further changes to the qualified implementation; only administrative roadmap and acceptance updates are added. Existing mandatory branch protections were checked (main is unprotected, mandatory qualification ruleset disabled). No additional implementation qualification is necessary, and the integration commit carries the CI skip marker to avoid redundant push-triggered suites. SP-1 repository closure is not a deployment or live-game release.
