# A Bud's Life — Typography guide
**Deliverable:** GFX-01-D03 | **Programme:** ABL-GFX-01 | **House style:** Little Critters Underground  
**Status:** Design selection and upstream licence review complete; pending milestone acceptance and exact font-binary qualification.  
**Dependencies:** [Master visual style guide](art-direction.md), [canonical master colour palette](colour-palette.json).

## 1. Artistic hierarchy and authority
The game combines original 1960s–1970s underground-comic lettering, psychedelic concert-poster display type and highly readable contemporary functional typography. Preserve the timeless counterculture setting and all canonical game terminology. The eight reference plates establish visual mood only; typography, deck names, stage names, controls and values depicted in generated references are not authoritative. The primary logo remains bespoke hand lettering, approved separately under ABL-GFX-02. The working tagline is “Life happens. Roll with it.”

Three lettering systems govern production:
- Display: expressive original psychedelic lettering and decorative headings, used sparingly for branding, regional signage and chapter openings.
- Comic: strong event headlines, handwritten dialogue, speech balloons, captions, background jokes and personalized illustrated history.
- Functional: plain, predictable, accessible interface labels, rules, player names, currency, statistics and controls. Readability always overrides ornamental styling.

## 2. Selected families and usage
The six candidates in D01 are selected as the design baseline, conditional on exact-binary, licence, glyph and rendering qualification before adoption in shipped assets. The family choices and typographic measurements below are D03 design decisions, not a claim that the user has separately approved every font or that binaries have been installed.

| Role | Family | Planned weights | CSS fallback stack | Application |
|---|---|---|---|---|
| Brand | Original hand lettering | Bespoke | Oleo Script, Georgia, serif (text fallback only) | Primary logo, original display lockups |
| Display | Oleo Script | 400, 700 | Georgia, serif | Region and chapter headings, decorative notices |
| Card headline | Bangers | 400 | Atkinson Hyperlegible, Arial, sans-serif | Short event titles, deck headings, dramatic captions |
| Handwritten | Kalam | 400, 700 | Comic Neue, Atkinson Hyperlegible, sans-serif | Dialogue, short notes, fictional business signs |
| Comic narrative | Comic Neue | 400, 700 | Atkinson Hyperlegible, Arial, sans-serif | History captions, readable comic narrative |
| Functional | Atkinson Hyperlegible | 400, 700 | system-ui, Arial, sans-serif | UI, rules, controls, labels, chat, accessible card transcript |
| Numeric | IBM Plex Mono | 400, 600 | ui-monospace, Consolas, monospace | Balances, signed changes, scores, tables and financial records |

Do not emulate unavailable weights or styles with synthetic bold/italic. Use approved files and declared font faces. Long or critical headings fall back to the functional family when display lettering would be difficult to read. Do not force uppercase on user names, chat, body text or accessible labels.

## 3. Type scale and spacing
The following are proposed baseline CSS sizes at default browser text scale, not fixed image pixel sizes. Use rem units derived from a 16px reference root without overriding the user's browser default. Layouts must expand for zoom, text-size changes and longer translations.

| Text role | Default size | Weight | Line-height |
|---|---|---|---|
| Major screen / chapter title | 32px (2rem) | 700 display or original art | 1.2 |
| Regional / section heading | 24px (1.5rem) | 700 display or functional | 1.25 |
| Event card headline | 24px (1.5rem) | 400 Bangers | 1.25 |
| Dialog / panel heading | 20px (1.25rem) | 700 functional | 1.3 |
| Card effect, rules, body, chat | 16px (1rem) | 400 functional | 1.5 |
| Comic history narrative | 16px (1rem) | 400 Comic Neue | 1.5 |
| Buttons and controls | 16px (1rem) | 700 functional | 1.4 |
| Route, space and status labels | 14px (.875rem) | 700 functional | 1.4 |
| Nonessential secondary captions | 14px (.875rem) | 400 functional | 1.5 |
| Primary balance / score | 28px (1.75rem) | 600 numeric | 1.25 |
| Numeric detail / table | 16px (1rem) | 400 numeric | 1.4 |

Maintain comfortable spacing, avoid excessive condensed lettering and negative tracking on functional text. Keep body paragraphs left aligned in English with approximately 45–75 characters per line where practical. Never shrink essential copy simply to fit a fixed card or dialog; wrap, grow the panel, or supply an accessible expanded view. Mobile layouts may reflow titles, panels and controls rather than reduce essential text below readable sizes. Distinguish display letter shapes from decorative ink texture.

## 4. Colour and contrast
Use the authoritative D02 palette and its verified flat-colour pairs. Examples: Underground Ink on Rolling Paper (11.268:1); Vintage Ivory on Underground Ink (12.674:1); Harvest Gold on Underground Ink (6.473:1); Vintage Ivory on Forest Green (7.940:1). Verify actual rendered combinations after adding texture, transparency, shadows and imagery. Minimum target: 4.5:1 normal text, 3:1 qualifying large text (at least 24 CSS px regular or approximately 18.67 CSS px bold), 3:1 essential non-text contrast where applicable. Prefer 4.5:1 or better for all functional text. Never use colour alone to convey a deck, status, route, currency change or outcome.

## 5. Surface-specific rules
### Branding and environmental signage
Create original hand-drawn logo art in GFX-02; preserve an equivalent text name for accessibility. Use display lettering on large regional signs, fictional storefronts, concert posters and billboards. Decorative background jokes can be painted into artwork; if a sign carries gameplay information or a registered discovery clue, preserve a readable independent label or equivalent text. Names must match the canonical content registry. Do not redraw labels from AI-generated spelling errors.

### Board, navigation and minimap
The board has 840 discrete spaces and six life stages. Labels and navigation arrows remain independent of background tiles. Use functional type for route names, entry/exit signs, space inspection, status and minimap controls. Keep labels legible at gameplay zoom; at distant overview levels substitute a clear marker and expose the full text through accessible inspection. Pan/zoom must not be required to read essential decision text.

### Event cards
The canonical eight decks are Good Karma, Bad Trips, Green Opportunities, Life Happens, Munchies, Midlife Crisis, Cosmic Encounters and Golden Years. Use a clear deck label, short Bangers title, illustrated scene and functional effect text, in that order. The approved card registry is the authority for spelling and effects. For flattened illustrated PNG faces, provide an equivalent selectable text transcript and expanded view. Keep text clear of ornamental borders and important character faces; do not embed player-specific values in static card images. Currency and score changes use explicit signs, amounts and measure names.

### Lifetime history and collectibles
Use Oleo Script or approved original lettering for chapter titles; Comic Neue for readable narrative; Atkinson Hyperlegible for dates, ages, event titles when space-constrained and accessible transcripts. Use IBM Plex Mono for aligned numeric summaries. Each recordable event uses a static background and composited age-appropriate character; narrative and values remain a separate text layer. Printable and shareable templates may flatten the composition for export but retain accessible in-app text. Badges may use expressive original lettering, with a separate accessible badge name and description.

### Rules, chat, player status and financial data
Use Atkinson Hyperlegible for long-form reading and controls, IBM Plex Mono for columns of numbers. Never render dynamic player text through image generation. Preserve punctuation, signed values and full currency amounts; avoid unexplained abbreviations. Use consistent English-Canadian formatting for the initial locale (e.g., $50,000; +$5,000; −$2,000; 420 / 500); locale-aware formatting and other currencies/scripts are future requirements, not invented game mechanics. Test ambiguous glyphs (I/l/1, O/0, B/8), minus signs, apostrophes, en dashes, currency and accented Latin characters. Use accessible names for icon-only controls and visually distinguish focus, disabled and selected states.

## 6. Accessibility and responsive qualification requirements
Target WCAG 2.2 AA for applicable UI; this guide does not certify compliance. Keep text as actual semantic text except where image lettering is genuinely essential or purely decorative; give informative artwork an equivalent accessible description. Provide meaningful heading structure, keyboard focus and readable error messages. Do not block user text scaling. At 200% text resize, no loss of content or function; test text-spacing overrides (line-height 1.5, paragraph spacing 2em, letter spacing .12em, word spacing .16em). At narrow widths, reflow surrounding controls, dialogs and reading panels; the spatial board itself may need two-dimensional navigation, which is not an excuse for inaccessible surrounding UI. Verify desktop, tablet and mobile, fallback fonts with network unavailable, long event titles, long usernames and localized text expansion. No truncation of critical rules, decisions or amounts. Test actual raster card and history captions at intended viewing and print sizes. Provide text equivalents for illustrated card faces.

References:
- [WCAG 2.2 contrast minimum](https://www.w3.org/WAI/WCAG22/Understanding/contrast-minimum.html)
- [Resize text](https://www.w3.org/WAI/WCAG22/Understanding/resize-text.html)
- [Text spacing](https://www.w3.org/WAI/WCAG22/Understanding/text-spacing.html)
- [Images of text](https://www.w3.org/WAI/WCAG22/Understanding/images-of-text.html)

## 7. Font licensing and acquisition
All six selected families have upstream SIL Open Font License 1.1 texts. Reviewed the family-level upstream licences on 2026-12-26; no font binary was downloaded, installed, modified or bundled by this document-only deliverable. Before production, pin the exact upstream release or commit and licence, record SHA-256 and metadata for each selected binary, confirm glyph coverage and render specimens, then retain the full licence and copyright notices with distributed font software. Do not sell font software by itself, relicense it, or use a reserved font name on modified versions contrary to licence terms. Oleo Script reserves “Oleo Script”; IBM Plex Mono's licence reserves “Plex”. Check all licence notices for any additional reserved names. The OFL does not impose its font-software licence on ordinary artwork or documents created using the fonts.

| Family | Upstream licence reviewed | Licence |
|---|---|---|
| Oleo Script | [OFL.txt](https://github.com/google/fonts/blob/main/ofl/oleoscript/OFL.txt) | OFL-1.1 |
| Bangers | [OFL.txt](https://github.com/google/fonts/blob/main/ofl/bangers/OFL.txt) | OFL-1.1 |
| Kalam | [OFL.txt](https://github.com/google/fonts/blob/main/ofl/kalam/OFL.txt) | OFL-1.1 |
| Comic Neue | [OFL.txt](https://github.com/google/fonts/blob/main/ofl/comicneue/OFL.txt) | OFL-1.1 |
| Atkinson Hyperlegible | [OFL.txt](https://github.com/google/fonts/blob/main/ofl/atkinsonhyperlegible/OFL.txt) | OFL-1.1 |
| IBM Plex Mono | [OFL.txt](https://github.com/google/fonts/blob/main/ofl/ibmplexmono/OFL.txt) | OFL-1.1 |

Use local self-hosted approved font assets in later implementation, with appropriate WOFF2 distribution and documented provenance; do not require third-party font requests during play. Prefer unmodified verified upstream webfont files; if format conversion/subsetting is necessary, assess reserved-name and derivative requirements first. Limit loaded families/weights to those actually used and use a readable fallback during loading. Establish font delivery size budget and verify browser behaviour when actual assets are integrated. Font software is separately inventoried from PNG graphics. No third-party commercial font implied by reference plate lettering is approved.

## 8. Canonical specimen text (content examples, not rendered font evidence)
| Role | Specimen |
|---|---|
| Brand | A Bud's Life — Life happens. Roll with it. |
| Region | Vegetative Growth — Age 35–45 |
| Route | Creative Circuit |
| Deck | Good Karma |
| Event headline | Dude, Where's My Van? |
| Career | Independent Musician — $50,000 |
| Career | Industry Signed Musician — $105,000 |
| Action | Spin the Leaf |
| Currency | Bud Bucks: $185,000; +$5,000; −$2,000 |
| History | Age 36 — The Big Break |
| Measures | Wealth · Happiness · Health · Karma · Freedom |
| Score | 420 / 500 |
| Glyph stress | I l 1 O 0 B 8; café, Québec; “A Bud’s Life”; 18–25; −$500 |

Specimen text uses canonical names where available; example events and amounts do not establish new gameplay effects. Actual font-rendered specimen images, glyph audits and licences attached to pinned binaries remain open. Do not represent plain Markdown samples as verified font renderings.

## 9. Deliverable acceptance and handoff
- D01 hierarchy and all six candidate families reconciled; D02 colour values unchanged.
- Upstream family licence texts reviewed; original logo remains separately approved.
- Role assignments, size/weight/spacing rules, fallback stacks, card/board/history and accessibility requirements documented.
- Before final font adoption: obtain exact approved binaries and full licence notices, verify hashes, weight availability, glyph coverage, specimens and actual rendered contrast/legibility; record evidence. Runtime font delivery and responsive UI qualification are later implementation work.
- No gameplay, application assets, catalogue activation, unrelated tests or publication changes are part of this guide. Formal GFX-01 acceptance, scoped qualification and merge remain outstanding.
