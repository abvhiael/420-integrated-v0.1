# A Bud's Life — GFX-05.02 pose production templates

**Scope:** reusable artwork-production templates, source reference reconciliation and anatomical calibration. No new pose artwork, gameplay implementation or runtime publication.

## Production files

| File | Use |
|---|---|
| [Reference registry](pose-reference-registry.json) | 72 exact character-age source bundles, approximate reference facial landmarks, individual production directions and 576-entry logical pose matrix. |
| [Reference viewer](pose-reference-viewer.html) | Open from a full local repository checkout; select character/age, see original neutral, portrait and master sheets, marked landmarks and seven production briefs. |
| [Editable master grid](pose-master-template.svg) | Four columns and two rows. 6464 × 4544 overall; seven 1536 × 2048 target cells and one neutral-reference cell. Guide text outside crop rectangles; artwork layer is empty by design. |
| [Extraction template](pose-extraction-template.json) | Copy once per actual master; record actual source crops, segmentation, padding, anchors, hashes and review. |
| [Manifest template](pose-manifest-template.json) | Copy per new PNG; fill all applicable fields from actual artwork. Never insert unfilled templates into artwork inventory. |

## Exact source and calibration

The canonical GFX-04 inventory and archived qualification evidence were compared with the current character Git tree: all 168 PNG paths, Git blob identities, byte lengths and recorded SHA-256 values correspond. The local neutral exports were independently matched to the earlier decoded artwork report (72/72). Existing files are unchanged. Every reference bundle links the six-stage source artwork rather than regenerating it. The source tree is pinned in the registry.

A visually chosen near-eye centre to nose centre segment is recorded for each of the 72 neutral images. This is an alternative facial segment under GFX-05.01 because the anatomical crown/chin are frequently obscured by hats, hair, quills or beard. Tinted eyewear uses a lens-centre proxy where specified. The points and distances are approximate annotations at native pixel coordinates, not automated anatomical ground truth. The viewer overlays them on exact canonical neutral PNGs. In a new pose, compare the same facial landmarks at matching view, then independently annotate comparable torso shoulder-to-hip and limb segments on both images. If view, facial distortion, eyewear alignment or measurement uncertainty changes projected length, remeasure or use a documented alternative; investigate discrepancies above 10%. No approved neutral scale or contact proxy is changed.

Pose scale = retained neutral scale × neutral landmark length / candidate landmark length. Use uniform positive scale and the actual pose-specific primary contact; do not normalize to posed bounding height. Relaxing uses the seat anchor; standing poses use actual sole contacts.

## Reusable sheet workflow

1. Select the matching character and age in the viewer and use the seven authored directions. Preserve character identity and actual age wardrobe; match the neutral camera and facing.
2. Use the SVG as a production grid or generate smaller sheets/individual art if resolution or silhouette clearance is insufficient. The grid's ideal cell coordinates are NOT measured crops for a different-size generated master. Insert the exact existing neutral into the eighth cell for comparison; do not redraw or extract it as a new sprite.
3. Save the original generated sheet independently of the assembled comparison master where applicable. Record each source image and actual crop in the extraction record, then remove only background/stray fragments and preserve fine anatomy and alpha.
4. Export seven native RGBA sRGB PNGs; transparent padding is allowed, artificial enlargement is not. Verify contact, scale, light/dark background appearance and hashes before approving. Use the manifest template for measured metadata and record resolution exceptions explicitly.
5. Use existing flat character directories: `poses/` for seven sprites, `reference/` for the master, no stage folders. The planned master is `abl-contact-gfx-05-{character}-{stage}-poses.png`. Keep all original GFX-04 PNGs.

The template count is 72 source bundles, 72 planned primary master sheets, 72 retained neutrals and 504 new standard poses, giving 576 logical standard poses. The future sprites are intentionally absent; no placeholder PNGs or fabricated approval records were created.
