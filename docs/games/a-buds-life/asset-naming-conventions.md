# A Bud's Life — Artwork naming conventions
**Deliverable:** GFX-01-D08 · **Programme:** ABL-GFX-01 · **House style:** Little Critters Underground  
**Status:** Naming contract produced; pending formal milestone acceptance and inventory qualification.  
**Dependencies:** [Art direction](art-direction.md), [character conventions](character-style-guide.md), [environment conventions](environment-style-guide.md), [asset specifications](asset-specifications.json).

## 1. Scope and authority
This contract defines stable artwork paths and identifiers for all 33 D07 categories. It preserves the eight existing source-only reference filenames exactly. No existing assets are renamed, no placeholder artwork directories or PNGs are created, and no publication, gameplay or unrelated repository changes are authorized. D07 governs dimensions, encoding, alpha, anchors and metadata. D12 will instantiate the inventory; D13/D14 govern the roadmap and acceptance. Category membership does not grant runtime publication approval.

Repository artwork root (relative to repository):
`bong-goggles/web/assets/games/a-buds-life/`

All paths below are relative to this root unless explicitly stated. Use forward slashes even on Windows. Do not use absolute paths, drive letters, URL-encoded path substitutions, traversal segments, symlinks or filesystem shortcuts. Keep assets inside the assigned root. Source-only supporting files and archival receipts may also live in separately approved documentation/qualification locations; they are never runtime artwork.

## 2. Universal grammar
- Individual new production artwork is lowercase ASCII PNG; filename prefix is `abl-`, extension exactly `.png`.
- Semantic tokens use lowercase kebab-case: `[a-z0-9]+(?:-[a-z0-9]+)*`. No spaces, underscores, punctuation, mixed case, diacritics or trailing separators. Display titles retain canonical punctuation and spelling; IDs are not user-facing text.
- Directories are lowercase ASCII kebab-case. New canonical filenames use single hyphens between semantic tokens. The reserved double-hyphen separator introduces a registered variant suffix only; it never appears inside a token.
- In templates, braces indicate required registered values; square brackets indicate optional suffixes. They are not literal filename characters. Category and directory supply context; hyphenated IDs are matched to registered values, never parsed by blindly splitting every hyphen.
- Use exact registry lookups and deterministic path construction. Reject unknown values, case-fold collisions, duplicated paths, ambiguous constructed names, and paths not matching the category contract.
- Use zero padding as specified for each numeric field. Never renumber stable identities when adding, revising, or removing art. Reserve retired IDs rather than reassigning them. Do not derive stable identity from mutable display titles, an image-generation filename, or an array index.
- Logical `assetId` is the canonical filename stem for the primary master, including its registered variant if applicable. Each distinct derivative or archived physical revision receives a distinct inventory assetId, with explicit source or logical-master linkage. No two inventory entries share a path or assetId.
- Filename patterns are proposed production conventions; use the approved manifest as lookup authority, not directory scanning or guessing URLs.

## 3. Directory and filename catalogue
Every D07 category has exactly one primary grammar below. Examples demonstrate naming only, not approved content, actual files or new game mechanics. In particular example IDs, the sample denomination, scene layers and UI states are placeholders until their owning content/component registry is approved.

| D07 category | Directory | Filename template | Example relative path |
|---|---|---|---|
| `logo` | `branding/` | `abl-logo-{variant}.png` | `branding/abl-logo-primary.png` |
| `character-reference-sheet` | `characters/{character}/reference/` | `abl-character-{character}-reference.png` | `characters/racket-raccoon/reference/abl-character-racket-raccoon-reference.png` |
| `character-ageing-sheet` | `characters/{character}/reference/` | `abl-character-{character}-ageing-sheet.png` | `characters/racket-raccoon/reference/abl-character-racket-raccoon-ageing-sheet.png` |
| `character-body` | `characters/{character}/base/` | `abl-character-{character}-base-{view}.png` | `characters/racket-raccoon/base/abl-character-racket-raccoon-base-front-three-quarter.png` |
| `character-pose` | `characters/{character}/poses/` | `abl-character-{character}-{stage}-{pose}[--{variant}].png` | `characters/racket-raccoon/poses/abl-character-racket-raccoon-harvest-celebrating.png` |
| `character-portrait` | `characters/{character}/portraits/` (age stages); `characters/{character}/base/portraits/` (base) | `abl-character-{character}-{stage-or-base}-portrait[--{variant}].png` | `characters/molasses-mortimer/portraits/abl-character-molasses-mortimer-taking-root-portrait.png` |
| `supporting-character` | `characters/supporting/{support-id}/` | `abl-support-{support-id}-{stage-or-base}-{pose}[--{variant}].png` | `characters/supporting/example-shopkeeper/abl-support-example-shopkeeper-base-neutral.png` |
| `vehicle-sprite` | `vehicles/{vehicle}/sprites/` | `abl-vehicle-{vehicle}-{view}[--{variant}].png` | `vehicles/hippie-van/sprites/abl-vehicle-hippie-van-front-three-quarter.png` |
| `vehicle-accessory` | `vehicles/{vehicle}/accessories/` | `abl-vehicle-{vehicle}-accessory-{accessory}-{view}[--{variant}].png` | `vehicles/hippie-van/accessories/abl-vehicle-hippie-van-accessory-roof-luggage-front-three-quarter.png` |
| `card-face` | `cards/{family}/faces/` | `abl-card-{family}-{card-number}-face.png` | `cards/good-karma/faces/abl-card-good-karma-001-face.png` |
| `card-back` | `cards/{family}/backs/` | `abl-card-{family}-back[--{variant}].png` | `cards/good-karma/backs/abl-card-good-karma-back.png` |
| `history-background` | `history/scenes/{scene-id}/` | `abl-history-{scene-id}-background.png` | `history/scenes/card-good-karma-001/abl-history-card-good-karma-001-background.png` |
| `history-foreground` | `history/scenes/{scene-id}/` | `abl-history-{scene-id}-foreground-{layer-id}.png` | `history/scenes/card-good-karma-001/abl-history-card-good-karma-001-foreground-counter.png` |
| `history-export-template` | `history/templates/` | `abl-history-template-{template-id}.png` | `history/templates/abl-history-template-landscape.png` |
| `building-landmark` | `environment/buildings/{building-id}/` | `abl-building-{building-id}-{view}[--{variant}].png` | `environment/buildings/example-record-shop/abl-building-example-record-shop-front-three-quarter.png` |
| `prop-accessory` | `environment/props/{prop-id}/` | `abl-prop-{prop-id}-{view}[--{variant}].png` | `environment/props/example-guitar/abl-prop-example-guitar-front-three-quarter.png` |
| `board-tile` | `board/tiles/` | `abl-board-tile-c{cc}-r{rr}.png` | `board/tiles/abl-board-tile-c00-r00.png` |
| `board-overlay` | `board/overlays/{layer-id}/` | `abl-board-overlay-c{cc}-r{rr}-{layer-id}.png` | `board/overlays/foreground/abl-board-overlay-c00-r00-foreground.png` |
| `cast-shadow` | `shadows/{parent-category}/` | `abl-shadow-{parent-stem}[--{variant}].png` | `shadows/vehicle-sprite/abl-shadow-vehicle-hippie-van-front-three-quarter.png` |
| `currency-note` | `currency/` | `abl-currency-bud-bucks-{denomination}-{side}.png` | `currency/abl-currency-bud-bucks-000001-face.png` |
| `achievement-badge` | `achievements/` | `abl-badge-{achievement-id}[--{variant}].png` | `achievements/abl-badge-example-achievement.png` |
| `stat-icon` | `stats/` | `abl-stat-{measure}.png` | `stats/abl-stat-wealth.png` |
| `navigation-marker` | `navigation/` | `abl-nav-{marker-id}[--{variant}].png` | `navigation/abl-nav-example-marker.png` |
| `ui-button` | `ui/buttons/` | `abl-ui-button-{control-id}-{state}.png` | `ui/buttons/abl-ui-button-spin-the-leaf-normal.png` |
| `ui-icon` | `ui/icons/` | `abl-ui-icon-{icon-id}[--{variant}].png` | `ui/icons/abl-ui-icon-history.png` |
| `ui-panel-frame` | `ui/frames/` | `abl-ui-frame-{frame-id}[--{variant}].png` | `ui/frames/abl-ui-frame-example-panel.png` |
| `spinner-assembly` | `spinner/` | `abl-spinner-spin-the-leaf-assembly.png` | `spinner/abl-spinner-spin-the-leaf-assembly.png` |
| `spinner-component` | `spinner/components/` | `abl-spinner-spin-the-leaf-{component-id}.png` | `spinner/components/abl-spinner-spin-the-leaf-pointer.png` |
| `title-wallpaper` | `branding/wallpapers/` | `abl-wallpaper-{variant}.png` | `branding/wallpapers/abl-wallpaper-title.png` |
| `promotional-art` | `promotion/{target}/` | `abl-promo-{target}-{creative-id}.png` | `promotion/example-target/abl-promo-example-target-example-creative.png` |
| `reference-plate` | `reference/` | `abl-reference-{nn}-{approved-slug}.png` | `reference/abl-reference-01-little-critters-group-portrait.png` |
| `contact-sheet` | `review/{milestone-slug}/` | `abl-contact-{milestone-slug}-{sheet-id}.png` | `review/gfx-03/abl-contact-gfx-03-character-roster.png` |
| `evidence-preview` | `evidence/{milestone-slug}/` | `abl-evidence-{milestone-slug}-{receipt-id}-{preview-id}.png` | `evidence/gfx-39/abl-evidence-gfx-39-example-receipt-example-preview.png` |

New category directories materialize only when actual assets are approved for addition. The artwork root is not itself a runtime allowlist. For production records, use D07's `format=PNG`; preserved original reference/evidence bytes retain observed encoding. Non-PNG evidence, layered originals, archives and font software are outside the PNG filename catalogue and must follow their approved evidence/source conventions, not be disguised with a .png suffix.

## 4. Fixed character, stage and pose identifiers
### Playable characters (12)
- `racket-raccoon`
- `marigold-marten`
- `catastrophe-jack`
- `prickly-pete`
- `skunky-brewster`
- `possum-malone`
- `fox-mulderp`
- `prairie-dawn`
- `molasses-mortimer`
- `buddy-badger`
- `ophelia-opossum`
- `benny-beaver`

Mortimer is a mouse. Prairie Dawn's species confirmation remains GFX-03; ID does not change with species reconciliation. Catastrophe Jack remains the established orange tabby unless explicitly redesigned. Names and IDs are independent of suit, career, route or relationship.

### Life stages (6)
| Stage | ID | Display age |
|---|---|---|
| Germination | `germination` | 18–25 |
| Taking Root | `taking-root` | 25–35 |
| Vegetative Growth | `vegetative-growth` | 35–45 |
| Flowering | `flowering` | 45–55 |
| Ripening | `ripening` | 55–65 |
| Harvest | `harvest` | 65+ |

`base` is a pre-age model/portrait or supporting-character design scope only, never a seventh life stage. It does not count toward 72 age-specific portraits or 576 age-pose combinations. `stage-or-base` accepts a stage or base where appropriate.

### Standard poses (8)
- `neutral`
- `celebrating`
- `disappointed`
- `working`
- `relaxing`
- `surprised`
- `contemplating`
- `affectionate`

The default character pose view is front-three-quarter as established in D04; the unsuffixed path denotes that canonical view. Other approved views or costume variations use a registered variant suffix (e.g. `--view-rear` or `--outfit-example`) with manifest view/variant fields. Default baseline variant is `default` in metadata, omitted in the filename. No variant changes the logical character/stage/pose coverage count. 12 × 6 × 8 = 576, including 72 neutral age sprites; 504 additional standard non-neutral combinations. Use an explicit alias for an approved reused neutral source, not duplicated files counted as new art. Specialized action poses are registered separately, not replacements for standard poses.

### Direction, states and variant tokens
Proposed initial view vocabulary: `front`, `rear`, `side-left`, `side-right`, `front-three-quarter`, `rear-three-quarter`; board-specific directions require GFX-07/23 camera reconciliation and explicit registered view IDs. Do not mirror asymmetric art without approval. Proposed UI visual-state IDs: `normal`, `hover`, `focus`, `pressed`, `selected`, `disabled`, `unavailable`. Only applicable approved states are required; do not invent interactive features. Component/variant IDs must be registered before use. No filename is inferred from translated UI text.

## 5. Vehicle identifiers (22)
| Vehicle | Stable proposed ID |
|---|---|
| The Hippie Van | `hippie-van` |
| The Beater (pickup) | `beater` |
| The Scoot | `scoot` |
| The Family Wagon | `family-wagon` |
| The Magic Bus | `magic-bus` |
| The Free Spirit (bicycle) | `free-spirit` |
| The Hearse | `hearse` |
| The Skateboard | `skateboard` |
| The Motorcycle | `motorcycle` |
| The Limousine | `limousine` |
| The Tractor | `tractor` |
| The Ambulance (converted) | `ambulance` |
| The Tour Bus | `tour-bus` |
| The Electric Coupe | `electric-coupe` |
| The Humvee | `humvee` |
| The Roadster (1967 Chevrolet Chevelle SS-inspired) | `roadster` |

| The Bug | `bug` |
| The Bat Cruiser | `bat-cruiser` |
| The Wiener Wagon | `wiener-wagon` |
| The Rat Rod | `rat-rod` |
| The Dune Buggy | `dune-buggy` |
| The Lowrider | `lowrider` |

These IDs preserve all established vehicle identities; the exact directional sprite inventory and accessory attachment compatibility are approved in GFX-07/08. Dynamic player colour/ownership is not baked into these base filenames.

## 6. Card, event and history identifiers
The eight canonical event deck family IDs and their numbering are:
| Deck | Family ID | Face sequence |
|---|---|---|
| Good Karma | `good-karma` | 001–064 |
| Bad Trips | `bad-trips` | 001–064 |
| Green Opportunities | `green-opportunities` | 001–064 |
| Life Happens | `life-happens` | 001–064 |
| Munchies | `munchies` | 001–064 |
| Midlife Crisis | `midlife-crisis` | 001–064 |
| Cosmic Encounters | `cosmic-encounters` | 001–064 |
| Golden Years | `golden-years` | 001–064 |

Each event card has a stable logical card ID `{family}-{card-number}` (three digits, 001–064 inclusive). Example: `good-karma-001`; face path `cards/good-karma/faces/abl-card-good-karma-001-face.png`. Numbering restarts per deck, not globally. Deck backs use no card number. All eight deck backs and 512 faces are required by the planned content inventory. Career, housing and business family IDs (`career`, `housing`, `business`) are proposed namespaces, not extra event decks; their exact numbering, card types and backs follow GFX-18–20 approved content registries. Reserve three-digit numbers 001–999 for those families and require registered assignments, not fabricated card inventories.

Event history scene IDs default to `card-{family}-{card-number}` for a card-linked scene; non-card recorded events use `event-{registered-event-id}`. A separately approved shared scene may use `shared-{registered-scene-id}` with explicit links from each applicable event. Scene IDs, event IDs and card IDs are distinct fields. Never infer scene equivalence from similar titles. Optional approved composition variants receive registered scene IDs, not new event identities.

History background contains no fixed selectable protagonist. Foregrounds use semantic layer IDs; composition metadata supplies actual order, anchor, depth and compatible poses. Every card and every other recorded event requires approved history-background coverage. Shared backgrounds require explicit approval, scene compatibility and manifest links; count 512 card coverage links separately from distinct PNG files. Narrative captions, age, player statistics and event effects are separate data, never part of a personalized static filename.

## 7. Board tiles, overlays and geography
The proposed board grid is 24 columns × 2 rows with 48 logical 2000 × 1200 tiles and 48,000 × 2,400 virtual pixels. GFX-22/23 must approve or revise this proposal before production. Columns and rows are zero-based, two-digit fields: c00–c23 and r00–r01. Example `board/tiles/abl-board-tile-c00-r00.png`. Overlay example `board/overlays/foreground/abl-board-overlay-c00-r00-foreground.png`. Every overlay must reference its underlying tile and registered layer ID. If the grid changes, revise the naming contract and migration mapping explicitly; do not reinterpret old coordinates.

Logical tile identity is `c{cc}-r{rr}`; logical bounds and export bleed are manifest properties, never inferred from PNG dimensions. Each shared seam connector has one stable ID and explicit adjacent tile/graph-edge metadata in the topology registry. Proposed space-ID vocabulary `space-0001` through `space-0840` is reserved for GFX-22 assignment; no coordinate order or route assignment is inferred here. Route and Harvest destination IDs are allocated from the approved graph at GFX-22. The 27 planned roads and five retirement destinations remain as written in D05. A tile is not a life stage or a movement space. A space spanning a seam retains one space ID and one occupancy state. Preserve distinct road, object, shadow, marker and dynamic overlay identities.

Environmental narrative, fictional business, recurring supporting character, scene, discovery marker and Easter egg identifiers must be registered by D09/D10 or the owning approved content registry. Example names in this guide are not registry entries. Do not use unnamed/generated figures as permanent identities.

## 8. Currency, statistics, spinner and interface
Currency filenames encode the integer Bud Bucks denomination as six zero-padded decimal digits and registered side (`face` or `back` when applicable). Six-digit width is a proposed naming capacity, not approval of any denomination or requirement for two sides. Reject unregistered values; if a future approved denomination exceeds the range, explicitly revise the grammar. No currency design is imported from ART-08.

Five statistic icon IDs are exactly `wealth`, `happiness`, `health`, `karma`, `freedom`. The movement control is `spin-the-leaf`, with values 1–10; do not use dice filenames or Potopoly tokens. UI button, icon, frame, spinner part, navigation and achievement IDs follow their own approved semantic registries. The filename does not determine UI state semantics, accessibility names, localization or gameplay behaviour.

For cast shadows, `parent-stem` is the approved parent master stem without the leading `abl-`; the parent category and parent assetId are recorded explicitly. Preserve any parent variant unambiguously. A shadow's own optional variant is permitted only when the constructed filename is unique against all other registered shadow paths; otherwise assign an explicit approved exception. Do not infer anchors or association solely from the filename.

## 9. Revisions, derivatives and provenance
Keep canonical active master paths stable. Git history preserves previous committed bytes. Every replacement increments a positive integer manifest revision and records source, reason, new SHA-256 and approval. No `final`, `final-final`, `new`, date-based or ad hoc version suffix on active canonical files. Superseded physical copies retained outside Git history, when required, live under `archive/revisions/{canonical-relative-directory}/` with filename `{canonical-stem}--rev-{nnnn}.png` (four-digit revision starting 0001; source-only). Reserve `--rev-` exclusively for archived revisions and `--rt-` exclusively for runtime derivatives, not artistic variants. Preserve prior file identity in manifest through explicit logical-master linkage; do not silently overwrite accepted masters.

Runtime derivatives use `runtime/{canonical-relative-directory}/{canonical-stem}--rt-{profile-id}.png`; profile ID is a registered display/scale/encoding target, not a guessed screen size. Record unique derivative assetId, sourceAssetId, sourceSha256, transform, tool version, output SHA-256, dimensions, alpha and qualificationRef. Same approved source/master bytes may be selected directly for publication only via explicit allowlist and exact hashes. `runtime/` alone is not authorization. No source-only or archived asset may enter the runtime allowlist. No runtime directory or profile is created by D08.

Archive ZIPs, working files and evidence receipts have separately documented paths and hashes. Never publish a ZIP or contact sheet as a substitute for individual PNGs. Existing reference plates retain exact bytes and names, including metadata; no normalization.

## 10. Existing reference plate preservation
The following eight files are already uploaded under `reference/` and retain their exact names:
| Reference ID | Filename | Classification |
|---|---|---|
| ART-01 | `abl-reference-01-little-critters-group-portrait.png` | source-only |
| ART-02 | `abl-reference-02-racket-raccoon-character-study.png` | source-only |
| ART-03 | `abl-reference-03-counterculture-city-neighbourhood.png` | source-only |
| ART-04 | `abl-reference-04-branching-rural-road-network.png` | source-only |
| ART-05 | `abl-reference-05-hippie-van-vehicle-study.png` | source-only |
| ART-06 | `abl-reference-06-illustrated-event-card-study.png` | source-only |
| ART-07 | `abl-reference-07-lifetime-history-composition.png` | source-only |
| ART-08 | `abl-reference-08-master-visual-identity.png` | source-only |

D01 records their Git blob identities. D08 checks naming reconciliation against D01 and does not perform complete image decoding or checksum qualification. D11/D12 perform reference and artwork inventory qualification. No filename rename or image manipulation is required.

## 11. Manifest-driven discovery and validation
Before accepting any asset, validate D07 required and applicable conditional fields. Construct the expected path using category, approved IDs and variant/profile/archival status; compare it exactly to repository-relative manifest path. Require a unique assetId and physical path, with no case-fold collisions; validate path segments and extension; verify registered identities, dimensions, alpha, SHA-256, Git blob where applicable, provenance, approval and ownership. Alias records are logical coverage links to one assetId, not duplicate physical file entries. Missing registry values are outstanding work, not permission to fabricate defaults. Discovery and rendering consume approved manifest entries, not unrestricted directory scans.

For future validation, include positive and negative cases: valid existing ART-01–08 paths, valid character/stage/pose matrix, valid card number 001 and 064 per deck, invalid 000/065 event cards, unknown characters/decks/stages/poses, uppercase or spaces, traversal or absolute path, invalid tile indices (under provisional grid), duplicate constructed paths, unregistered variants, source-only runtime leakage and ambiguous shadow/variant combinations. Check all paths after construction rather than relying on one permissive filename regex. Exact topology, specialized IDs and rendered qualification remain downstream.

## 12. Acceptance and handoff
D08 defines the 33-category naming contract, stable character/stage/pose/deck/stat IDs, proposed vehicle IDs, directory layout, sequence widths, derivative/archive grammar and manifest lookup rules. D07 remains unchanged; examples do not create production assets or assign new gameplay content. The proposed paths, numeric widths, variant syntax, support/scene namespaces and revision/profile conventions are new technical design decisions subject to milestone acceptance. Actual runtime profiles, currency denominations, content IDs, final topology and specialized component registries remain outstanding at their owning milestones. D09/D10 establish environmental storytelling metadata; D12 builds the real inventory. No broad application CI, gameplay, build or publication change is authorized. Formal ABL-GFX-01 qualification and merge into main remain outstanding.


## Consolidated age artwork directories (GFX-04)

All age-specific sprites share `characters/{character}/poses/`; all age-specific portraits share `characters/{character}/portraits/`. Stage and pose remain in each filename. Existing GFX-03 base paths remain unchanged. Original progression sheets and supplementary `abl-contact-gfx-04-{character}-portraits.png` belong in `characters/{character}/reference/`. No individual stage folders are required.


## GFX-05 individual character pose master sheets

The [GFX-05 pose standard](character-pose-standard.md) registers a source-only character-local contact-sheet exception: `characters/{character}/reference/abl-contact-gfx-05-{character}-{stage}-poses.png`. Registered supplementary variants may append `--{registered-variant}`. Full-cast review sheets remain under `review/gfx-05/`. All individual standard sprites remain under `characters/{character}/poses/` with the existing stage and pose filename tokens. The neutral reference is not a new neutral asset. No stage subdirectories or new production PNGs are created by this standard.

## GFX-06 owner-approved supporting/family filename override
For GFX-06, use the exact stable IDs and flat `supporting-characters/` and `family-characters/` paths in the [supporting-character registry](supporting-character-registry.json). This specific roster overrides the proposed `abl-support-...` grammar; retain originals and do not introduce per-character folders. Other categories are unchanged.

## GFX-07 flat vehicle directory override
Use `vehicles/abl-vehicle-{id}-front-three-quarter-{left|right}.png`, `vehicles/abl-vehicle-{id}-selection.png` and `vehicles/abl-shadow-vehicle-{id}.png`. All 22 identities are available at game start; dynamic ownership is separate. GFX-08 accessory paths unchanged. Mirrored asymmetric markings require disposition.
