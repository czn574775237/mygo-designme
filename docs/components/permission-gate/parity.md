# permission-gate parity

Upstream: `packages/react/src/components/permission-gate/{PermissionGate.tsx,permission-gate.css}`
at `bydesignme/designme-dev@4af23ba27e97c8df09dd8acde2e8dd5f71e11771`.
Baselines: [`reference/upstream/permission-gate/`](../../../reference/upstream/permission-gate/) with
[`provenance.json`](../../../reference/upstream/permission-gate/provenance.json).
Native: [`shots/permission-gate/`](../../../shots/permission-gate/).
Both are 1440×900 stage-only frames; the upstream story is frozen at its
initial asking state (Read frames + Edit frames ticked) so both sides show the
same copy and ticked scopes.

## Type: size / weight / colour — every value from upstream CSS

No size or colour was tuned to a pixel metric. Every text node sets
`tokens.Font(t, weight)` so it uses the bundled Inter face at the requested
weight, never the system font.

| Text | Size | Weight | Colour | Source |
| --- | --- | --- | --- | --- |
| Question | 14px | 500 | `--dm-fg` | `permission-gate.css:14` (Studio `:83`) |
| Subtitle | 13px | 400 | `--dm-muted` | `permission-gate.css:15` |
| Scope label | 13.5px | 400 | `--dm-fg` | `permission-gate.css:20` |
| Scope detail | 12px | 400 | `--dm-muted` | `permission-gate.css:36` |
| Risk tag | 11.5px | 500 | `--dm-warn` on `--dm-warn-bg` | `designme.css:206`, `:209` |
| Duration trigger | 13px | 400 | `--dm-fg2` | `permission-gate.css:42` |
| Allow / Not now | 12.5px | 500 / 400 | `--dm-on-accent` / `--dm-fg2` | `designme.css:173`, `:205` |
| Answered row | 13.5px | 400 (Studio 500) | `--dm-fg` | `permission-gate.css:49`, `:65`, `:131` |
| Answered detail | 12px | 400 | `--dm-fg2`; Studio `--dm-muted` | `permission-gate.css:59`, `:133` |
| Studio foot strip | 12.5px | 400 | `--dm-muted` | `permission-gate.css:139` |

Token colours resolve from `designme.css:34`/`:81` and the per-style overrides.
Studio ink, strip and secondary-button values are in
`internal/lane1tokens` with their `designme.css` line numbers.

## Static comparison

| State | Blueprint L/D | Soft L/D | Studio L/D | Native result |
| --- | --- | --- | --- | --- |
| asking / 2 scopes | reference images | reference images | reference images | two ink/accent ticks, Risky tag, `Allow 2 scopes` |
| duration menu | motion proof | motion proof | motion proof | three rows with details |
| allowed / Revoke | motion proof | motion proof | motion proof | neutral row, green/ink mark, Revoke |
| working | motion proof | motion proof | motion proof | spinner in place of the tick |
| declined / Undo | motion proof | motion proof | motion proof | info row, Undo, Studio summary strip |
| follow-up single scope | documented | documented | documented | no checkbox, plain Allow, neutral tile |

## Interaction copy

`Allow the agent to edit Figma?`, `It needs this to apply the pricing fixes`,
`Read frames`, `Pricing, Checkout`, `Edit frames`, `Only on a new page`,
`Publish library`, `Affects 4 other files`, `Risky`, `For this task`,
`Until the pricing fixes are done`, `Until midnight`, `Until you revoke it`,
`Not now`, `Allow 2 scopes`, `Allowed 2 scopes for this task` — all from
`components/permission-gate.md`'s MIT licensed demo. The upstream Figma mark
is replaced by a locally drawn neutral frame icon in the question tile.

## Motion proof

| Scenario | Upstream | Native |
| --- | --- | --- |
| hover/press | [upstream](../../../proof/motion/upstream/permission-gate/hover-press/) | [native](../../../proof/motion/native/permission-gate/hover-press/) |
| focus | [upstream](../../../proof/motion/upstream/permission-gate/focus/) | [native](../../../proof/motion/native/permission-gate/focus/) |
| toggle scopes | [upstream](../../../proof/motion/upstream/permission-gate/toggle-scopes/) | [native](../../../proof/motion/native/permission-gate/toggle-scopes/) |
| allow | [upstream](../../../proof/motion/upstream/permission-gate/allow/) | [native](../../../proof/motion/native/permission-gate/allow/) |
| decline / undo | [upstream](../../../proof/motion/upstream/permission-gate/decline-undo/) | [native](../../../proof/motion/native/permission-gate/decline-undo/) |
| interrupt / revoke | [upstream](../../../proof/motion/upstream/permission-gate/interrupt/) | [native](../../../proof/motion/native/permission-gate/interrupt/) |
| reduced / no preference | [upstream](../../../proof/motion/upstream/permission-gate/reduced-no-preference/) | [native](../../../proof/motion/native/permission-gate/reduced-no-preference/) |
| reduced / reduce | [upstream](../../../proof/motion/upstream/permission-gate/reduced-reduce/) | [native](../../../proof/motion/native/permission-gate/reduced-reduce/) |

Upstream: checkbox fill/colour 300ms, tick scale 350ms, duration icon 320ms,
card grow 0.55s, Studio count roll 220ms with 100ms delay, revoke fade 300ms.
Native uses `motion.Transition(t, "base", …)` for the checkbox, `ui.ContentTransition`
for the count, and reactive enter/exit for the answer row; the exact upstream
keyframes for the count roll are documented rather than silently omitted.
Upstream timing JSON comes from 60Hz rAF sampling; stage videos are ~12fps.

## State × style × theme matrix

| State | Blueprint L/D | Soft L/D | Studio L/D |
| --- | --- | --- | --- |
| asking | [up](../../../reference/upstream/permission-gate/blueprint-light.png)/[na](../../../shots/permission-gate/blueprint-light.png) | [up](../../../reference/upstream/permission-gate/soft-light.png)/[na](../../../shots/permission-gate/soft-light.png) | [up](../../../reference/upstream/permission-gate/studio-light.png)/[na](../../../shots/permission-gate/studio-light.png) |
| allowed | [motion](../../../proof/motion/native/permission-gate/allow/) | [motion](../../../proof/motion/native/permission-gate/allow/) | [motion](../../../proof/motion/native/permission-gate/allow/) |
| declined | [motion](../../../proof/motion/native/permission-gate/decline-undo/) | [motion](../../../proof/motion/native/permission-gate/decline-undo/) | [motion](../../../proof/motion/native/permission-gate/decline-undo/) |
| working / follow-up | [motion](../../../proof/motion/native/permission-gate/interrupt/) | [motion](../../../proof/motion/native/permission-gate/interrupt/) | [motion](../../../proof/motion/native/permission-gate/interrupt/) |

## Differences (not hidden)

- Studio's rolling count uses `ui.ContentTransition` rather than upstream's
  four `@keyframes` per digit; the 220ms/100ms timings are in the proof.
- The revoke fade and card height easing are native enter/exit and height
  transitions; the 300ms upstream delay is recorded in `timing.json`.
- The question tile uses a neutral frame icon in place of the Figma brand
  mark: upstream's logo is trademarked, while the MIT licensed code and copy
  are reproduced. No brand artwork, portraits or audio are embedded.
- `OnAllow` is a Go callback; the caller drives async work through
  `Live.Waiting`, matching upstream's returned promise spinner.

## Font gate (product decision, 12 Dec)

Hard gate: **real node vs isolated Inter**, same size/weight/colour, both 190
and 220 thresholds, ≤15% on dark-pixel count and mean stroke; the rasterised
outline-mask hash must match, and colour/text/state/layout are asserted in
`internal/lane1audit/font_pixels_test.go`. Upstream raw ink is a raster-only
report (Inter TTF vs Chromium WOFF2), never a pass/fail gate. No typography
parameter was tuned.

| Node (CSS cite) | t | Real vs isolated ink / mean stroke | Outline hash | Upstream raw Δ (raster-only) |
| --- | --- | --- | --- | --- |
| `Allow the agent to edit Figma?` (`permission-gate.css:14`, 14px/500/`t.FG`) | 190 | 950 vs 950 / 52.78 vs 52.78 (0.0%) | `d0e2c6abc825` | +12.4% ink |
| same | 220 | 1053 vs 1053 / 58.50 vs 58.50 (0.0%) | `c33631c7b037` | +5.7% ink |
| `Read frames` (`permission-gate.css:20`, 13.5px/400/`t.FG`) | 190 | 366 vs 366 / 20.33 vs 20.33 (0.0%) | `70177937b493` | +13.0% ink |
| same | 220 | 404 vs 404 / 22.44 vs 22.44 (0.0%) | `bd875f0bbceb` | +10.4% ink |

Raster-only extras (no assertion): subtitle `It needs this to apply the
pricing fixes` (`permission-gate.css:15`, 13px/400/`t.Muted`) +27.6% at 190
and +17.0% at 220; its `ui.NewTester` rect includes the header column, so it
is excluded from the exact outline-hash comparison. Its size/weight/colour
are still asserted from the CSS citation table above.

## Structure checklist (component-level, not just text)

| Element | Upstream shape / size / stroke | Native | Source |
| --- | --- | --- | --- |
| Question tile | 32×32, `9px * var(--dm-rk)`, chip fill, demo glyph 14px | 32×32 tile with a neutral 14px frame glyph (0.8px stroke chosen to match the filled mark's ink weight), Studio hairline — license-driven deviation, see below | `permission-gate.css:12`, `components/permission-gate.html:319`, `icons.tsx:131` |
| Checkbox | 18×18 rounded square, `6px * var(--dm-rk-s)` (Studio `4px * ...`, Blueprint square), 1.5px inset `--dm-fg2` ring, 12px tick, accent fill when checked | 18×18 rounded-square `ButtonBase`: static 4px radius in Soft/Studio, 0 in Blueprint, same ring, 12px tick, `t.Accent`/Studio ink checked fill; no radius animation or inherited pill | `permission-gate.css:24-27,94`, `designme.css:490` |
| Scope row | grid 32px/1fr/auto, 12px gap, 8px padding, `10px * var(--dm-rk)` | same grid/gap/padding/radius + hover | `permission-gate.css:20` |
| Divider | footer 1px `--dm-line` 50%; Studio scope hairlines and foot strip border | same hairlines + Studio strip | `permission-gate.css:41,93,106` |
| Background block | panel surface; Studio `--dm-strip` (#fafafa/#181818) | `t.CardStyle()` + `lane1tokens.Strip` | `designme.css:162,555,599` |
| Chevron / fold | duration icon rotates 180° when open | 12px chevron with `s.Rotate(180)` | `permission-gate.css:45-47` |
| Risk tag | 20px pill, `--dm-r-tag`, 11.5px/500, warn tint | same tag shape and type | `designme.css:206,209` |
| Icon vectors | demo glyph, chevron, check, info, upload; demo glyph filled, rest 1.7 stroke (1.5 Studio) | neutral frame for the demo glyph (trademark deviation); other icons locally drawn at the same sizes and stroke | `internal/lane1icons`, `internal/glyphs` |

Component-level comparisons for all three styles × light/dark are in
`proof/structure/permission-gate/`; `checkbox-shapes.png` there is a 4×
crop of the checked box from each of the six shots, with measured corner
radii in `checkbox-shape.md`.

License-driven deviation: the pinned demo passes `Icon name="figma"`
(`components/permission-gate.html:319`, `icons.tsx:91`), a registered brand
mark. MIT licenses the source code, not the trademark, and the owner forbids
copying brand artwork, so the header uses a neutral 14px frame glyph inside the
same 32px tile. Its 0.8px stroke matches the upstream filled mark's ink
coverage in a 16px box (upstream 66–70px, native 64–72px), rather than copying
the brand shape.
The "Figma" copy in the title/subtitle is unchanged; paired upstream/native
crops and ink counts are in `proof/structure/permission-gate/header-icon-evidence.png`
and `header-icon-evidence.md`.

## Solid 2 calibration

Calibrated against `web/src/components/permission-gate/{PermissionGate.tsx,permission-gate.css,Demo.tsx}`.
The header title/subtitle now use the base 1.5 line box (21/19.5px, Studio
20/18px), the question body is 13px with 20.25/18px lines (Studio 20/18px), and
scope rows get the 32px column, -8px inline hover reach and padding-8 layout,
moving the checkbox and copy onto the Solid columns. Studio draws hairlines only
between rows (not under the last), hover fills scope rows, and its scoped
column keeps the -4px bottom room. The fixed line heights close the ~23px card
height gap: soft-light mismatch fell from 1.55% to 0.68% and the stage offset
from -16px to -1px. The Figma mark remains a local neutral frame glyph (brand
rule), so Studio/Blueprint still differ where the reference shows Figma's logo.

Remaining gaps: clicking a scope row only toggles via its checkbox button;
the duration menu opens in flow with a simple show rather than a popover glide
and row stagger; the Studio Allow-count roll keyframes and the Studio answered
summary strip's grow transitions are approximated by reactive enter/exit.
