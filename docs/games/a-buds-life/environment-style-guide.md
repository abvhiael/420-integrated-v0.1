# A Bud's Life — Environmental perspective and lighting standards
**Deliverable:** GFX-01-D05 · **Programme:** ABL-GFX-01 · **House style:** Little Critters Underground  
**Status:** Design standards produced; pending milestone acceptance, topology and rendering qualification.  
**Dependencies:** [Art direction](art-direction.md), [colour palette](colour-palette.json), [typography](typography-guide.md), [character conventions](character-style-guide.md).

## 1. World illustration intent and authority
Build a continuous, horizontally scrolling, richly inhabited underground-comic world, not a collection of disconnected game boards. The Little Critters' world combines hand-inked counterculture neighbourhoods, farmland, forests, festivals, businesses and retirement landscapes with recurring miniature narratives, humour and discoveries. Environments should feel like an enormous illustrated story unfolding over an adult lifetime.

The written design and user-approved topology take precedence over generated artwork. ART-03 establishes neighbourhood atmosphere and environmental detail, ART-04 illustrates segmented roads and adjoining-screen connections, and ART-08 synthesizes the house style. None establishes actual playable square coordinates, canonical road connections, scale or a final camera. Preserve references unchanged and exclude them from runtime publication. GFX-22 locks the exact topology, GFX-23 qualifies rendering architecture, GFX-24–29 produce the six regions, and GFX-30 qualifies world integration. D05 does not generate final terrain, implement a renderer or activate gameplay.

## 2. Master camera and projection
Use an elevated three-quarter oblique, orthographic-style illustration with parallel lines for equivalent world axes. The agreed elevation range is approximately 35–45 degrees above the horizontal ground plane. As a proposed production calibration, begin with a 40-degree elevation and a 45-degree horizontal viewing azimuth relative to a declared world grid. Both are reference settings pending GFX-23 validation, not final engine parameters. Keep orientation fixed across the scrolling board. Show roofs, street-facing fronts and a consistent side of buildings. No wide-angle convergence, arbitrary vanishing points, rotation between tiles or perspective-dependent size changes across the board.

For an optional orthographic construction grid, let u and v be local ground coordinates, z be vertical height, s a uniform screen scale, and theta the elevation. A consistent illustrative basis is:
- x = x0 + s (u - v) / sqrt(2)
- y = y0 + s sin(theta) (u + v) / sqrt(2) - s cos(theta) z

The formula expresses a candidate projected basis, not mandatory topology coordinates or a prescribed renderer. At 40 degrees the ground-plane diagonal slope magnitude is about 0.643, and a unit vertical dimension projects to about 0.766 units at scale s. Mirrored orientation requires recalibrating the entire board, not individual tiles. Global screen x increases right and y increases down. Board travel generally proceeds left to right; branches may curve, turn, or reconnect in any direction authorized by the graph. Define origins, transforms and units explicitly.

Environmental art must be constructed from a common scale template. Draw roofs, doorways, roads, vehicles, trees, props and character contact points against that template. Ground depth, overlapping silhouettes, hatching and colour separation create richness without replacing the common projection. Use atmospheric perspective selectively for distant non-playable landscape only; do not shrink playable spaces or vehicles merely because they appear toward the upper edge of the board.

Event/history backgrounds may instead use eye-level, interior, portrait or cinematic viewpoints as appropriate. Each scene declares its own camera, lighting, ground/seat anchors and compatible character poses; the board camera does not govern all 512 card illustrations or all history scenes.

## 3. Proportion and depth conventions
World objects use consistent relative scale, not fixed global pixel heights before topology and renderer approval. A reference adult, a standard doorway, a passenger vehicle and one projected movement space form the common calibration sheet. The approved GFX-03 character size chart provides individual character sizes; do not stretch different characters to identical silhouettes.

| Element | Illustration convention |
|---|---|
| Buildings | Believable doors, windows, floor heights and visible roof planes; landmark exaggeration permitted only outside protected play corridors. |
| Vehicles | Consistent elevated three-quarter projection, common wheel contact plane, correct relative size across the sixteen vehicles. Runtime fit within movement spaces to be qualified in GFX-07/GFX-23. |
| Roads | Uniformly readable projected movement-square footprints, with consistent edge treatment and authorized branches. |
| Trees and vegetation | Species-distinct silhouettes, varied crowns and hatching; keep large foreground foliage away from playable corridors. |
| Props and inhabitants | Match world scale and ground plane; separate props that may overlap a player or interact with recorded events. |
| Distant terrain | Simplified contours, reduced contrast and muted colours; never simulate another playable road. |

Every placed asset needs a contact anchor, visible bounds and, where relevant, depth-sort anchor and occlusion mask. Align to ground or seat rather than image bounding-box bottom. Preserve relative scale through uniform transforms. Intentional landmark exaggeration must be recorded as an artistic exception and must not alter movement geometry.

## 4. Lighting and shadows
Establish a consistent base illumination from the upper left of the screen; cast shadows extend generally toward the lower right, as established in D01. Proposed calibration on the projected screen is a shadow vector pointing 45 degrees down-right, with length determined by the approved common lighting/ground-plane template rather than a fixed pixel offset. Select a consistent scene light elevation during GFX-23; do not mistake the 40-degree camera elevation for a light elevation. Match the direction on rooftops, street furniture, trees, vehicles and characters. Shading and cast shadows are distinct: use surface hatching to reveal form, contact shadows to ground objects, and directional cast shadows to establish shared lighting.

Use warm highlights and restrained cooler/muted shadows with the D02 palette. Shadows should remain readable and never obscure movement-square edges, labels or markers. Bake static scenery shadows into the appropriate illustration layer only where they cannot interfere with dynamic objects. Dynamic vehicle/player shadows must be independently addressable so they move with the object. Shadow opacity, softness and length are scene calibration parameters, not yet frozen numbers.

Regional mood may shift through hue, saturation and illustrated local lighting while retaining the master board light direction. Flowering can include neon storefronts, stage lights and dusk vignettes, but localized emissive effects must not reverse the global ground shadow direction or obscure playable spaces. Do not globally darken functional overlays. Harvest may use golden ambient lighting. Interior and event scenes may define distinct motivated light sources; composite characters and props using compatible shading and shadows. Avoid indiscriminate gradients, glossy 3D lighting and heavy bloom.

## 5. Canonical life-stage geography
The following names, age ranges, unique-space counts and typical-route targets reproduce D01. Typical counts are design targets, not a verified average from the still-unbuilt graph.

| Stage | Age | Unique spaces | Typical route target | Regional environmental language |
|---|---|---:|---:|---|
| Germination | 18–25 | 120 | 60 | College towns, garages, record shops, open roads, youthful bright greens. |
| Taking Root | 25–35 | 168 | 80 | Brick neighbourhoods, family homes, employment, markets, community gardens. |
| Vegetative Growth | 35–45 | 192 | 78 | Farms, studios, enterprises, established communities and green valleys. |
| Flowering | 45–55 | 192 | 78 | Nightlife, concert grounds, reinvention, scenic adventure, psychedelic highlights. |
| Ripening | 55–65 | 156 | 76 | Autumnal forests, quiet roads, community spaces, mature homesteads. |
| Harvest | 65+ | 12 | 4 | Golden ambient light, retirement scenery and five distinct destinations. |
| **Total** | | **840** | **376** | |

### Regional palette mapping
Use the exact D02 colour IDs as regional accents, not exclusive sets. Common Underground Ink and Rolling Paper may unify outlines and functional surfaces.
- Germination: cannabis-green, acid-lime, morning-sky, sunflower-yellow, burnt-orange.
- Taking Root: brick-red, sunbaked-earth, vintage-turquoise, faded-denim, harvest-gold.
- Vegetative Growth: forest-green, cannabis-green, sage, tobacco-brown, harvest-gold.
- Flowering: psychedelic-purple, cosmic-pink, neon-coral, electric-violet, midnight-blue.
- Ripening: burnt-orange, harvest-gold, dusty-olive, tobacco-brown, lavender-haze.
- Harvest: harvest-gold, rolling-paper, sunbaked-earth, sage, faded-denim.

Transition through shared vegetation, road materials, architecture, recurring establishments and gradual ambient colour changes. Do not cut abruptly between incompatible projections or hard palette boundaries. Preserve stable road markings across transitions. Exact boundaries and transition extents are derived from GFX-22 and GFX-23, not assigned arbitrarily by an illustrator.

## 6. Canonical road and destination inventory
The following planned 27 named roads and five Harvest destinations are preserved from D01, subject to final graph reconciliation in GFX-22. This guide introduces no additional playable roads or branch connections.

| Stage | Planned routes |
|---|---|
| Germination (5) | Education Avenue; Working Class Road; The Open Road; Artist's Alley; Grassroots Lane |
| Taking Root (5) | Career Boulevard; Domestic Lane; Bohemian Way; Green Enterprise Avenue; Community Street |
| Vegetative Growth (6) | Enterprise Parkway; Family Grove; Creative Circuit; Freedom Trail; Main Street Market; Wild Country Road |
| Flowering (6) | Prosperity Highway; Reinvention Road; The Scenic Route; Community Crescent; Second Chance Street; Trouble Alley |
| Ripening (5) | Legacy Lane; Simplicity Road; The Endless Highway; Wellness Way; Mentor's Mile |
| Harvest destinations (5, not counted in 27 roads) | Millionaire's Mile; The Eternal Commune; Higher Ground; The Endless Road; The Last Encore |

Harvest's twelve spaces are planned as five destinations with two spaces each, shared arrival and final Harvest scoring; GFX-22 establishes exact connections and movement rules. A road name does not authorize an invented edge, event placement, shortcut or additional space. Mandatory Crossroads/stop points must be represented when supplied by the approved topology.

## 7. Playable road geometry and square design
Every playable road consists of discrete, individually identifiable movement squares. Start from the GFX-22 graph, not from a painted road sketch. The illustrator receives stable space IDs, stage and route IDs, world coordinates, projected polygons, directed edges, junctions and boundary connections. GFX-22/23 define exact schema, hit targets, movement directions, spacing and scale. D05 specifies visual requirements:
- Each movement space is a clearly bounded projected square or square-like footprint following the road's local direction; keep adjacent segments distinct and avoid visual overlap with another playable space.
- Organic curvature is welcome, but use evenly readable segments and explicit junction direction cues. Forks and reconnections must correspond to graph edges; scenic roads, alleys or tracks that are not playable must be visually differentiated and never use the playable-square treatment.
- Reserve clear vehicle positions and space-marker regions; never position static people, props, buildings, shadows or trees so that a legitimate space or choice is concealed.
- Keep gameplay markers, essential labels, route arrows, selection/focus indicators and hit regions independently addressable, rather than embedding state in a static landscape. Static decorative borders may be painted only if geometry matches the approved polygons exactly.
- Road crossings are not automatically junctions. Where the graph authorizes a grade-separated crossing, make level separation and nonconnection unmistakable with independent route geometry and markers.
- Adjoining screens/tiles must provide matched entry and exit geometry at every graph-authorized boundary crossing. Internal dead ends are permitted only when explicitly authorized by topology, never by illustration error. The global start and final retirement exits are special graph endpoints.
- Use distinguishable text, icons, edge styles or patterns in addition to colour. The actual movement device is Spin the Leaf (1–10), not dice.

Proposed protected-corridor rule: until exact dimensions are approved, reserve the entire projected square polygon plus a scene-dependent clearance margin for vehicle, marker and focus overlays. GFX-23 establishes a measured clearance envelope from largest approved vehicle and overlay footprint. Do not prescribe arbitrary pixel spacing before those assets and render scale are qualified.

## 8. Tiled world and seamless boundaries
D01 proposes a 48,000 × 2,400 virtual canvas, composed of 48 logical tiles in 24 columns × 2 rows, each 2,000 × 1,200. These are provisional planning dimensions; topology and performance may require changes. The arithmetic is consistent (24 × 2,000 = 48,000; 2 × 1,200 = 2,400). Do not produce the entire final world as one giant PNG.

Under the proposed layout, logical tile (column c, row r) covers x in [2000c, 2000(c+1)) and y in [1200r, 1200(r+1)); zero-based c=0–23 and r=0–1. Use half-open ownership for exact boundary coordinates; world maxima are outer edges, not tile indices. Tile export dimensions may include separately declared bleed, but logical tile bounds and placement remain unchanged. Establish bleed, filtering and texture budgets through GFX-23 testing; no assumed overlap is part of the canonical board size.

Each adjacent seam must have matched geometry and uninterrupted terrain, roads, curbs, outlines, vegetation, riverbanks, fences, shadows and lighting. Work from shared layout references with a cross-boundary context preview. Define each seam connector using stable ID, the two incident tiles, world-space edge intersection, matching polygon/road-edge endpoints, travel direction and graph-edge ID. Both tile-side representations must refer to the same connector record rather than hand-copying diverging coordinates. A movement square may straddle a seam but must retain one canonical ID, one hit region and one occupant state; do not duplicate it as two playable spaces. Use declared ownership for split scenery and avoid double-rendering bleed or objects.

Qualify horizontal, vertical and four-tile corner joins at normal gameplay zoom and overview, as well as fractional zoom and pan positions. Validate alignment through coordinate equality or declared tolerance from GFX-23; check for visible hairline gaps, colour jumps, clipped shadows, duplicate objects and missing connections. Retain assembled seam contact sheets and independent graph-to-art reconciliation evidence. Tile indices are spatial coordinates, not age stages; no arbitrary allocation of tiles per stage before GFX-22.

## 9. Rendering layers and occlusion
Maintain a separable world composition so the board remains functional at all zoom levels. The proposed logical order from rear to front is:
1. Distant landscape and base terrain tiles.
2. Static environmental surfaces and baked noninterfering scenery shadows.
3. Road beds, static road ornament and canonical square geometry.
4. Ground-level scenery and separately placed depth-sortable world objects.
5. Dynamic vehicle/character shadows, vehicles, characters and movable props, sorted with compatible world objects by approved contact/depth anchors.
6. Foreground canopies, roofs or props where authorized occlusion will not hide essential gameplay; use masks, fade/cutaway or another qualified strategy when needed.
7. Topmost board-functional markers, labels, legal choices, occupancy identifiers and focus/highlight overlays.
8. Viewport-fixed HUD, minimap, dialogs, controls and readable information panels.

This is an art separation contract, not a mandate for eight physical canvas layers. Do not use one universal z-index per object category if a shared depth-sorted group is necessary. Preserve actual occlusion for scenery, but never obscure essential player identification, legal moves, labels or keyboard focus. Expose full labels in inspectable semantic UI even when distant zoom substitutes compact markers. Foreground art must not capture unintended input or alter graph hit regions. Parallax, if proposed later, applies only to non-playable distant scenery and must not desynchronize road geometry.

## 10. Environmental storytelling and illustration density
The user-approved Environmental Storytelling Standard (D09) and registry (D10) are mandatory dependencies for production. Build each region from recurring background characters, miniature visual narratives, fictional establishments, subtle jokes, ecosystem references and discoveries. Use recognizable character and prop continuity across the six stages; Mortimer is a mouse. The flat-pack bookshelf gag is an illustrative proposed recurring story. Do not lock unapproved counts here.

Balance three zones: high-detail discovery areas outside protected play corridors; medium-detail architectural/landscape transitions; and quiet functional corridors surrounding playable roads. Concentrate hatching and visual jokes where exploration rewards close inspection. Lower contrast and density behind functional markers. Nonessential environmental lettering may be part of art; gameplay-significant labels or registered discovery clues require an accessible equivalent and separate metadata. Hidden discoveries do not create extra movement spaces or competitive advantages merely by being illustrated. Record narrative IDs, scene links, bounds and continuity in the D09/D10 scheme. Do not use unauthorized external brands or copyrighted artwork as background decoration.

## 11. Camera navigation and display qualification
The intended experience is horizontally scrolling, zoomable, freely explorable and capable of tracking the active player, with an overview minimap. Preserve scale, world coordinates and graph identity across pan/zoom and camera changes. No per-tile reorientation. Artwork must support an unobstructed board view on desktop, tablet and mobile. Exact zoom bounds, load radius, cache limits and camera behaviour are GFX-23 engineering decisions; do not invent tested performance or a complete renderer.

At overview zoom, use simplified markers rather than illegibly tiny labels; preserve accessible full names and inspection. At gameplay zoom, readable discrete squares, vehicle occupancy and authorized junctions are required. D02 contrast pairs and D03 functional text/resize standards apply to labels and controls. Texture and illumination cannot substitute for state cues. Ensure readable focus and selection on both light and dark regional surfaces. Account for reduced-motion preferences in future camera and effect implementations.

## 12. Production and qualification handoff
Before final environmental illustration, require approved topology and projection templates, scale reference, palette assignments, connector manifest, logical tile bounds, layer ownership, object bounds, protected corridors and environmental-storytelling placement plan. Preserve source masters as individual sRGB PNG assets; D07 specifies dimensions and alpha requirements; D08 specifies naming. Keep source-only reference plates separate from runtime assets. No unrelated existing game artwork or build publication changes.

| Qualification | Required evidence / owner |
|---|---|
| Canonical topology | GFX-22: exactly 840 unique registered spaces, six stage totals, 27 planned routes and five Harvest destinations reconciled, graph connectivity and endpoint review. |
| Projection and object scale | GFX-23: calibrated test scene, camera/lighting template, contact anchors and relative scale. |
| Space readability and protected corridor | GFX-23/24–29: representative board views, largest vehicle and overlay fit, accessibility and junction review. |
| Tile seams and connections | GFX-23/30: exact connector reconciliation, all adjacent joins and four-tile corners, multi-zoom assembled previews. |
| Lighting and regional continuity | GFX-24–30: visual review of matched light direction, scene-specific exceptions, palette transitions and shadow placement. |
| Environmental storytelling | D09/D10 and GFX-24–30: approved registry, coverage and noninterference evidence. |
| Runtime loading and navigation | GFX-23/30: measured budgets, pan/zoom, minimap, tracking, device layouts; no performance claim in D05. |
| Lifetime-history compatibility | GFX-31/32: representative multi-character/age composites with matched scene anchors, lighting and foreground occlusion. |
| Final art qualification | GFX-39/40: complete inventory, evidence, acceptance and freeze. |

Reference presence was rechecked on main for ART-03 (blob 9b755310b81931d4f04194776e083f8b525171e6), ART-04 (1a98aed9c3679cb772a82d07b01537f3759125ee), ART-08 (c73eb4568d19be4dadbeda079051d42a32a33cb4); all returned PNG signatures matching D01 identities. This is not a fresh visual review or full image decoding/checksum qualification.

D05 introduces proposed projection calibration, shadow-vector direction, seam ownership and layer organization to operationalize the agreed artistic direction. Numeric parameters remain subject to downstream approval and qualification. No topology, board PNGs, runtime code, other games, CI workflows or publication settings are modified. Formal GFX-01 milestone acceptance and merge into main remain outstanding.
