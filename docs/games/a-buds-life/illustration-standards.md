# A Bud's Life — Texture, shading and outline standards
**Deliverable:** GFX-01-D06 · **Programme:** ABL-GFX-01 · **House style:** Little Critters Underground  
**Status:** Illustration standards produced; pending milestone acceptance and production specimen qualification.  
**Dependencies:** [Art direction](art-direction.md), [colour palette](colour-palette.json), [typography](typography-guide.md), [character conventions](character-style-guide.md), [environment conventions](environment-style-guide.md).

## 1. Artistic intent and authority
Every illustration must belong to the same original late-1960s/1970s underground-comic world: irregular hand-inked contours, expressive forms, deliberate crosshatching, restrained vintage colour fields, subtle paper/print character and dense visual storytelling. The treatment is a contemporary interpretation, not a reproduction of an existing comic or artist's work. Aim for a handmade printed comic, not glossy vector clip art, a photorealistic painting, a 3D render, a generic children's mascot or an image degraded by an indiscriminate vintage filter.

D01–D05, explicit user corrections and approved canonical registries govern content. ART-01–08 are artistic references, not authoritative text, rules, topology, character redesigns or numerical specifications. Use ART-01/02 for fur, expressions and garment ink; ART-03/04 for material and terrain detail; ART-05 for painted metal and vehicle silhouettes; ART-06 for card illustration and border treatment; ART-07 for narrative panels; ART-08 for overall visual cohesion. Preserve all reference files unchanged.

## 2. Line-weight hierarchy
Use Underground Ink (#292823) as the principal contour anchor. Dark local variants and lighter coloured lines are permitted for material, depth and lighting when legibility is preserved. Avoid pure-black outlines on every small detail, uniform-width vector strokes and artificial wobble that makes silhouettes indistinct.

The following proposed calibration applies to a reference illustration with a 1024-pixel short edge. For other master sizes, multiply by the short-edge dimension divided by 1024, then visually adjust for subject occupancy and intended display scale. These are design ranges, not a universal pixel-level rejection rule. Effective stroke width means the central visually opaque stroke, excluding its antialiased fringe.

| Line class | Nominal width at 1024 px short edge | Purpose |
|---|---:|---|
| Primary contour | 6–9 px | Character, vehicle, major object and foreground silhouettes |
| Secondary structural line | 3–5 px | Limbs, roof planes, seams, major form divisions and overlaps |
| Interior detail | 2–3 px | Facial features, small folds, hardware, wood grain |
| Fine texture and hatch | 1–2 px | Fur, stippling clusters, surface wear and print detail |
| Distant/environmental line | 1–3 px | Simplified far scenery, subordinate objects and terrain |

Vary stroke weight naturally: heavier along shadowed or overlapping edges; lighter along lit edges and smaller features. Use tapered beginnings and endings, purposeful breaks for reflected light and irregular contours that follow actual material. Keep critical anatomy and silhouettes intact; do not break structural edges merely to imitate aged print. At reduced sizes remove or consolidate decorative marks that alias, merge or disappear. Use an independent functional border for movement squares, selection and focus indicators; their effective rendered width is governed by GFX-23 accessibility and geometry qualification, not this artistic stroke table.

## 3. Shading vocabulary
| Technique | Production use | Constraint |
|---|---|---|
| Flat colour | Base local colour and readable silhouette | No muddy blanket filter |
| Directional hatching | Parallel, form-following strokes for light-to-mid shadow | Orient to curvature and actual light |
| Crosshatching | A second crossing stroke family for deeper shadow | Avoid mechanically identical grids over all materials |
| Stippling | Soft transitions, granular surfaces and small tonal accents | Vary dot spacing and density rather than adding arbitrary noise |
| Halftone | Vintage printed tone fields, posters and selected backgrounds | Use a coherent dot scale; never interfere with functional text or create visible moiré |
| Solid ink | Deep occlusion, contact creases and strong graphic emphasis | Preserve important anatomy and material distinctions |
| Paper grain | Subtle printed-surface texture in finished illustrations | Never bake a paper rectangle into transparent assets |

Suggested hatching directions are approximately 30–60 degrees relative to local form, with the crosshatch family intersecting at roughly 45–90 degrees; follow curvature instead of enforcing these angles globally. Use denser strokes toward the deeper shadow and lighter, wider spacing toward the highlight. Leave deliberate unmarked colour fields. At the 1024-pixel reference scale, trial hatch spacing of 4–8 px between stroke centres and halftone pitches of 6–12 px are starting points for calibration, not mandatory constants. Reduce detail or omit texture in smaller derivatives if it creates shimmer or interference.

## 4. Tonal hierarchy and canonical colour
Use the 24 unchanged sRGB anchor values in D02; additional local shades may be derived or painted as required, but must not silently redefine an anchor. Build most forms from a base tone, light-facing tone, form shadow and selective deepest occlusion. Reserve bright highlights for material-specific edges and narrative focal points. Tonal transitions should be predominantly graphic, with restrained blended passages where materially justified.

Example four-tone combinations (light, base, shadow, deepest ink); all values refer to existing D02 IDs:
- Vegetation: sage / cannabis-green / forest-green / underground-ink.
- Warm wood: harvest-gold / sunbaked-earth / tobacco-brown / underground-ink.
- Weathered denim: morning-sky / faded-denim / midnight-blue / underground-ink.
- Vintage painted metal: vintage-ivory / vintage-turquoise / forest-green / underground-ink.
- Autumn foliage: sunflower-yellow / burnt-orange / tobacco-brown / underground-ink.
- Psychedelic poster: lavender-haze / psychedelic-purple / midnight-blue / underground-ink.

These are illustration examples, not exhaustive material palettes or approved functional contrast combinations. For essential text and markers, use D02's verified flat pairs and test actual rendered contrast after adding texture. Maintain a minimum 4.5:1 target for normal text, 3:1 for qualifying large text and applicable essential non-text indicators. D03 governs typography and resize requirements. Never add grain, ink specks, distressed edges or halftone directly over essential text if legibility is reduced. Use clean Rolling Paper or Vintage Ivory reading zones.

## 5. Lighting and contact shadows
D05 governs the board's master camera and lighting: upper-left base illumination, lower-right cast shadows, fixed elevated three-quarter projection, consistent ground plane and object scale. The proposed 40-degree camera elevation, 45-degree azimuth and down-right screen shadow vector remain subject to GFX-23 calibration. Do not confuse camera elevation with light elevation.

Separate form shading, contact occlusion and cast shadows. Hatching describes surface shape; small contact shadows ground wheels, feet and furniture; directional cast shadows describe the shared illumination. Keep dynamic character/vehicle shadows separately compositable and anchored to the ground. Static shadows must respect seams, overlap and protected road corridors. Preserve the same light direction on neighbouring tiles. Local neon, firelight, concert lights or interior scene lighting may vary as documented exceptions, with consistent shading in the corresponding scene layers. No blanket darkness over the functional overlays.

## 6. Material texture library
| Material | Signature treatment | Avoid |
|---|---|---|
| Fur | Short tapered strokes following growth, clusters of longer tufts, preserved species markings | Uniform scratch noise or obscured facial features |
| Quills | Tapered directional strokes with clear tips and layered overlap | Hair-like fuzz obscuring Prickly Pete's silhouette |
| Denim | Directional weave hints, seam stitches, creases, selective worn patches | Full-surface high-frequency fabric pattern |
| Leather | Broad inked folds, occasional scuffs, restrained edge highlight | Glossy plastic appearance |
| Knit/canvas | Broken repeat stitches, softened creases, occasional fraying | Excessively detailed uniform pattern |
| Timber | Irregular grain following board orientation, knots, end-grain curves | Random grain crossing construction planes |
| Brick/masonry | Offset courses, chipped edges, restrained mortar and cracks | Perfect repeating texture or inconsistent projection |
| Stone | Angular contour, broken hatching, mineral stippling | Smooth metallic highlights |
| Asphalt/road | Low-contrast granular texture, restrained seams and wear | Cracks or markings mistaken for playable spaces |
| Soil/gravel | Sparse irregular pebbles, stipple and clustered colour flecks | Uniform high-contrast speckle |
| Grass/foliage | Grouped leaf masses, directional tufts, layered dark pockets | Every leaf outlined at every zoom |
| Water | Horizontal/plane-following ripples, restrained reflected colour, clear banks | Noise or highlights simulating movement squares |
| Glass | Limited angular reflection and edge marks, readable contents where intended | Excessive opacity, chrome-like glare or false alpha holes |
| Painted metal | Flat body colour, seams, scuffs, narrow highlights and inked hardware | Photorealistic reflections or glossy CGI |
| Chrome | Sparse high-contrast reflection bands and distinct edge silhouettes | Large artificial bloom |
| Paper/card | Subtle fibre, ink texture, modest uneven colour and printed borders | Heavy stains or damaged essential lettering |

Texture must follow the material's geometry and world projection. At small display sizes retain only the signature marks needed to recognize material. In distant scenery reduce stroke weight, contrast and texture density. Stronger detail belongs in discovery zones and narrative focal points, not behind controls.

## 7. Vintage print finish and texture separation
The house finish emulates an original printed underground comic through subtle grain, organic ink and selective halftone, without making functional elements appear damaged. Use slight localized colour irregularity and deliberate line texture. Print-registration variation may appear in purely decorative posters or borders, but must not shift alpha silhouettes, functional glyphs, sprite anchors or movement-space geometry. Avoid excessive yellow wash, blanket sepia, fake folding, torn edges, watermark-like marks, severe chromatic offsets and uniform distressed overlays.

The master PNG should remain crisp. If an illustrator uses paper, grain, ink and colour as separate editable layers, preserve the source working file where available and record its provenance; the required individual PNG remains the production master interchange format. Do not invent unavailable layered originals for generated references. Transparent exports contain only subject pixels and intentional antialiasing, with no surrounding grain, checkerboard or rectangular background. Shadows and reusable props are separate assets when specified by D04/D05.

Halftone and grain must be tested at actual downsampled sizes, fractional board zoom and representative screen densities. If they produce aliasing or moiré, use simplified texture variants or remove the interfering detail. Never apply an unqualified sharpening or compression pass to approved source masters.

## 8. Asset-class application
| Class | Primary treatment | Functional protection |
|---|---|---|
| Characters and portraits | Bold exterior ink, species-specific fur and expressive facial lines | Preserve identity, clean alpha and scene anchors; Mortimer is a mouse |
| Vehicles | Readable silhouette, painted metal, localized mechanical details | Preserve wheel contact and recognizable scale; all sixteen vehicles remain |
| Board tiles | Layered terrain and varied ink density, continuous shared lighting | Exactly the approved graph, discrete squares, matched tile connections |
| Buildings and props | Material-specific grain and hatching, consistent projection | No obstruction of road corridor or unintended state cues |
| Event cards | Strong narrative silhouette, decorative borders, selective print character | All eight canonical decks, 512 card faces; clear effect text and accessible equivalent |
| History backgrounds | Static illustrated environment with scene-specific lighting and caption-safe area | Separate age-specific characters, props, occlusion and captions |
| Currency and achievements | Graphic ink ornament and readable values/icons | Correct canonical identifiers and amounts; no ART-08 placeholder denominations |
| UI and spinner | Enamel/printed-sign character, limited texture, strong outlines | Readable interactive states; Spin the Leaf, not dice |
| Branding and promotional art | Richest decorative expression and original hand lettering | Final logo approved in GFX-02; no misleading gameplay representations |

Do not introduce additional assets, mechanics or inventory changes merely to satisfy an illustration technique. The 840 registered board spaces, 27 planned routes, five Harvest destinations, six life stages and 576 planned full-body character/stage/pose combinations (including 72 neutrals) remain governed by the existing designs and later milestones.

## 9. Detail density, scale and accessibility
Use D05's three environmental detail zones: high-density discoveries, medium-density transitions and quiet protected play corridors. Preserve all movement-space contours, occupancy, navigation, focus and readable labels. Environmental storytelling under D09/D10 is mandatory; jokes and recurring characters should reward exploration without becoming functional noise.

Perform a three-scale review: master at 100% for linework and artifacts; representative gameplay display size for silhouette, material recognition and text; reduced overview/thumbnail for identity and basic geometry. For transparent sprites include a contrasting light and dark background comparison. Functional artwork must remain distinguishable without colour alone. Use semantic text or equivalent descriptions where required by D03; do not use illustration texture as a state indicator. No final display resolution or minimum runtime stroke width is claimed before GFX-23 and relevant asset qualification.

## 10. Specimen and qualification contract
The following visual specimens are required before production standards can be considered fully calibrated. D06 defines them; it does not create or claim to have rendered these new specimen assets.
| Specimen | Required demonstration |
|---|---|
| Ink hierarchy | Primary, secondary, detail and texture lines at master and reduced sizes; consistent organic taper |
| Tone/shading ladder | Flat colour, directional hatch, crosshatch, stipple, halftone and solid shadow; visible progression without muddy detail |
| Material contact sheet | Fur, quills, denim, leather, knit/canvas, wood, brick, stone, road, soil, foliage, water, glass, painted metal, chrome and paper |
| Character/vehicle alpha | Light/dark composites, intact visible bounds, no opaque paper rectangle or clipped silhouette |
| Board seam and corridor | Matched ink density, lighting, textures and geometry across representative tile joins |
| Card/history composition | Clean text zones, scene-specific lighting, reusable background and composited character |
| Scale and print review | Master, intended reduced size, fractional zoom, thumbnail and representative printable exports |

Acceptance requires human visual review against the reference plates and approved character/scene sheets, with retained contact sheets and documented corrective exceptions. Automated checks can verify dimensions, colour encoding, alpha bounds, manifest references, asset checksums and canonical counts; they do not independently certify an illustration's artistic quality. Perform applicable checks during GFX-03–39, with final freeze in GFX-40. D07 defines exact asset specifications and D08 defines naming; do not prematurely freeze runtime rendering budgets.

## 11. Reference provenance and change control
D01 records the eight reference files and their Git blob identities. D06 relies on that register and the existing artistic reference decisions, not a new full-image inspection or byte-level qualification. The following upstream document blobs were read from the GFX-01 branch before authoring:
- D01 art-direction.md: 05943ccaa959e965efd3206e679df028d7ea8af1
- D02 colour-palette.json: d0571d37867fb50a358bf14c438e8bd1965591bc
- D03 typography-guide.md: 17068ce2042cec313661ea6fb3591ecb5ab57904
- D04 character-style-guide.md: 4723e849ff3f1ded1fc73977499023b0d88dee18
- D05 environment-style-guide.md: 961c4781354fdca0003568a9a249923032c182c3

The line-width ranges, hatch spacing, halftone pitches, material recipes and scale-review specimen protocol are proposed D06 calibration decisions. They require approval and representative visual testing; they do not replace artist judgment or actual display qualification. Record approved exceptions and revisions in the artwork manifest and acceptance register. No reference plate, existing game asset, application code, rules, publication configuration or CI workflow is changed. Do not run unrelated application qualification. Formal ABL-GFX-01 acceptance and merge into main remain outstanding.
