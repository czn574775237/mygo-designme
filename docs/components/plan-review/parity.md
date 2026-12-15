# plan-review parity

Upstream: `packages/react/src/components/plan-review/{PlanReview.tsx,plan-review.css}`
at `bydesignme/designme-dev@4af23ba27e97c8df09dd8acde2e8dd5f71e11771`.
Baselines: [`reference/upstream/plan-review/`](../../../reference/upstream/plan-review/) with
[`provenance.json`](../../../reference/upstream/plan-review/provenance.json).
Native: [`shots/plan-review/`](../../../shots/plan-review/).
Both are 1440×900 stage-only frames; the upstream story is frozen at its
initial review state so both sides show the five unedited steps.

## Type: size / weight / colour — every value from upstream CSS

No size or colour was tuned to a pixel metric. Every text node sets
`tokens.Font(t, weight)`; step text uses `ui.TextInputBase` so it has no
input chrome until focus, matching upstream's `contentEditable` span.

| Text | Size | Weight | Colour | Source |
| --- | --- | --- | --- | --- |
| Header title | 13.5px | 500 | `--dm-fg` | `plan-review.css:13` |
| Header status | 12.5px | 400 | `--dm-muted` | `plan-review.css:14` |
| Step text | 13px | 400 | `--dm-fg` | `plan-review.css:19`, `:25` |
| Step number | 11px | 400 | `--dm-muted` | `plan-review.css:21` |
| Step detail | 12px | 400 | `--dm-muted`; `--dm-warn` on retry | `plan-review.css:27`, `:32` |
| `edited` tag | 11px | 400 | `--dm-accent-fg`; Studio `--dm-muted` | `plan-review.css:47`, `:85` |
| Add a step | 12.5px | 400 | `--dm-fg2` | `plan-review.css:48` |
| Footer note | 12px | 400 | `--dm-muted` | `plan-review.css:56` |
| Header mark | — | — | `--dm-accent-fg`; Studio `--dm-accent-mark` | `plan-review.css:11`, `:72` |
| Run marker | — | — | `--dm-accent-bg`/`--dm-accent-fg`; Studio ink ring | `plan-review.css:43`, `:80` |
| Retry marker | — | — | `--dm-warn-bg`/`--dm-warn`; Studio `--dm-warn-mark` | `plan-review.css:46`, `:82` |
| Done marker | — | — | `--dm-chip`/`--dm-ok`; Studio `--dm-ok-mark` | `plan-review.css:45`, `:83` |

Token colours resolve from `designme.css:34`/`:81` and per-style overrides;
the Studio strip uses `designme.css:555`/`:599`.

## Static comparison

| State | Blueprint L/D | Soft L/D | Studio L/D | Native result |
| --- | --- | --- | --- | --- |
| review / 5 steps | reference images | reference images | reference images | numbered steps, Add a step, Approve plan |
| running markers | motion proof | motion proof | motion proof | spinner, retry clock, green tick |
| done / See changes | motion proof | motion proof | motion proof | elapsed summary, See changes |
| skipped row | motion proof | motion proof | motion proof | struck through, renumbered |
| edited step | motion proof | motion proof | motion proof | `edited` tag, quiet grey in Studio |
| panel | square hairline | rounded soft card | rounded card + foot strip | `t.CardStyle()` per style |

## Interaction copy

`Plan: redesign the pricing page`, `About 4 min`, `Click a step to edit it`,
`Add a step`, `Ask for changes`, `Approve plan`, `Stop`, `See changes`,
`Skip step`, `Include step`, `Step 1`…`Step 5`, the five PLAN step texts,
`6 frames and 42 tokens read`, `Rate limited by the browser tool. Retrying in 3s`,
`3 pages compared, after 1 retry`, `Done as you wrote it`,
`Done in 0:08. 4 frames updated` — all from `components/plan-review.md`'s
MIT licensed demo. No brand artwork or portraits are used.

## Motion proof

| Scenario | Upstream | Native |
| --- | --- | --- |
| hover/press | [upstream](../../../proof/motion/upstream/plan-review/hover-press/) | [native](../../../proof/motion/native/plan-review/hover-press/) |
| focus | [upstream](../../../proof/motion/upstream/plan-review/focus/) | [native](../../../proof/motion/native/plan-review/focus/) |
| step states | [upstream](../../../proof/motion/upstream/plan-review/step-states/) | [native](../../../proof/motion/native/plan-review/step-states/) |
| edit / skip | [upstream](../../../proof/motion/upstream/plan-review/edit-skip/) | [native](../../../proof/motion/native/plan-review/edit-skip/) |
| phase loop | [upstream](../../../proof/motion/upstream/plan-review/phase-loop/) | [native](../../../proof/motion/native/plan-review/phase-loop/) |
| interrupt | [upstream](../../../proof/motion/upstream/plan-review/interrupt/) | [native](../../../proof/motion/native/plan-review/interrupt/) |
| reduced / no preference | [upstream](../../../proof/motion/upstream/plan-review/reduced-no-preference/) | [native](../../../proof/motion/native/plan-review/reduced-no-preference/) |
| reduced / reduce | [upstream](../../../proof/motion/upstream/plan-review/reduced-reduce/) | [native](../../../proof/motion/native/plan-review/reduced-reduce/) |

Upstream: step entrance 100ms + 60ms per row, skip fade 350ms, detail grid
open 320ms with `--dm-ease`, marker crossfade (`mx-ic`), Studio run spinner
0.9s. Native uses reactive `ui.Show`, `ui.ContentTransition` for markers and
`motion.Transition(t, …)` for height/colour; exact per-row stagger delays are
recorded in the proof. Upstream timing is 60Hz rAF sampling; stage videos are
~12fps screencasts.

## State × style × theme matrix

| State | Blueprint L/D | Soft L/D | Studio L/D |
| --- | --- | --- | --- |
| review | [up](../../../reference/upstream/plan-review/blueprint-light.png)/[na](../../../shots/plan-review/blueprint-light.png) | [up](../../../reference/upstream/plan-review/soft-light.png)/[na](../../../shots/plan-review/soft-light.png) | [up](../../../reference/upstream/plan-review/studio-light.png)/[na](../../../shots/plan-review/studio-light.png) |
| running | [motion](../../../proof/motion/native/plan-review/step-states/) | [motion](../../../proof/motion/native/plan-review/step-states/) | [motion](../../../proof/motion/native/plan-review/step-states/) |
| done | [motion](../../../proof/motion/native/plan-review/phase-loop/) | [motion](../../../proof/motion/native/plan-review/phase-loop/) | [motion](../../../proof/motion/native/plan-review/phase-loop/) |
| skipped / edited | [motion](../../../proof/motion/native/plan-review/edit-skip/) | [motion](../../../proof/motion/native/plan-review/edit-skip/) | [motion](../../../proof/motion/native/plan-review/edit-skip/) |

## Differences (not hidden)

- Upstream's `contentEditable` span keeps the caret and selects all text on
  Add; native uses `ui.TextInputBase` with per-step signals, so Enter saves.
  Typing in a step appends to its current text unless the caller clears the
  editor signal.
- The header's running shimmer, the Studio 0.9s spinner ring and the 60ms row
  stagger are documented in the motion proof; native uses `ui.Spinner` and
  reactive enter transitions instead of exact CSS keyframes.
- The upstream `Think` mark is a local three-dot glyph (`internal/glyphs`);
  the Skip/Undo icons are locally drawn, not copied from an icon brand.
- Demo copy is MIT licensed upstream example text; no third-party assets.

## Font gate (product decision, 12 Dec)

Hard gate: **real node vs isolated Inter** at the same size/weight/colour,
asserted at 190 and 220 thresholds (≤15% ink and mean stroke) with equal
rasterised outline-mask hashes; colour, text, state and layout are separately
asserted in `internal/lane1audit/font_pixels_test.go`. Upstream raw ink is
raster-only report data, not a pass/fail gate; no renderer/font/parameter was
changed.

| Node (CSS cite) | t | Real vs isolated ink / mean stroke | Outline hash | Upstream raw Δ (raster-only) |
| --- | --- | --- | --- | --- |
| `Plan: redesign the pricing page` (`plan-review.css:13`, 13.5px/500/`t.FG`) | 190 | 932 vs 932 / 51.78 vs 51.78 (0.0%) | `56bc32a20abc` | +14.8% ink |
| same | 220 | 1036 vs 1036 / 57.56 vs 57.56 (0.0%) | `e97b03b5e1b0` | +5.6% ink |

Raster-only extra (no assertion): step text `Read the pricing frames and the
brand tokens` (`plan-review.css:19`, 13px/400/`t.FG`) +13.0% at 190 and +7.4%
at 220. It is an `ui.TextInputBase` node whose fractional input padding adds
a few antialias pixels, so it is excluded from the exact outline-hash
comparison; its typography values are still transcribed from the CSS and its
copy is asserted in the state test.

## Structure checklist (component-level, not just text)

| Element | Upstream shape / size / stroke | Native | Source |
| --- | --- | --- | --- |
| Step number badge | 20×20 circle, chip fill, `1px 6px` margin, 11px/400 tabular, muted; hairline ring in every style, state rings | 20×20 circle, `Radius(10)`, visible `t.Chip` fill + 1px `--dm-line-strong` 50% ring in all three styles and both modes | `plan-review.css:21,43-46,78-83` |
| Header mark | `Think`: 14px box, four 3.4px dots at ±3.6px, accent ink (Studio vivid mark) | local 14px SVG with four filled dots in 2×2 | `designme.css:290-295`, `motion.tsx:10`, `plan-review.css:11,72` |
| Badge connector | none between steps | none | `plan-review.css:19-21` |
| Divider | footer 1px `--dm-line` 50%; Studio foot strip hairline | same hairline + strip | `plan-review.css:55,90` |
| Background block | panel surface; Studio `--dm-strip` (#fafafa/#181818) | `t.CardStyle()` + `lane1tokens.Strip` | `designme.css:162,555,599` |
| Chevron / fold | none | none | — |
| Skip / add controls | 24px icon button, opacity 0 until hover/focus; `Add a step` 12px icon centred in a 32px column on the list's left edge (`margin-inline: -8px`) | same 24px button; add row `Justify(Start)` with `-8px` side margins and centered 12px plus, so the plus shares the step badge's left edge | `plan-review.css:34-38,48-49` |
| Icon vectors | check/clock 11px, spinner 10px (Studio 20px ring), x/undo 12px, plus 12px; 1.7 stroke | locally drawn, same sizes and stroke | `internal/glyphs`, `internal/lane1icons` |
| Ask for changes | ghost pill, 28px, 12.5px `--dm-fg2`, radius pill, no border | 28px ghost button: transparent fill, no border, hover row fill, disabled ink; size/radius/ink from CSS | `designme.css:173,192,205` |

Component-level comparisons for all three styles × light/dark are in
`proof/structure/plan-review/`.

Header mark matches upstream at the pinned commit: four `<i>` dots in a 2×2
cluster (`motion.tsx:10`, `designme.css:290-292`). The native 14px SVG follows
that source exactly, so the component-level comparison stays 1:1. All generic
icons keep upstream semantics; no brand icon is used in this component.

## Solid 2 calibration

Calibrated against `web/src/components/plan-review/{PlanReview.tsx,plan-review.css,Demo.tsx}`.
The step number now sits in the shared 32px column with its 1px/6px margins,
and the plain markers are filled chip circles without the extra hairline ring;
only Studio draws the inset ring, uses a 20px spinner ring on the running step,
and a 7×1.4 radius. Step inputs are 22px tall content (20px line + 1px vertical
padding) and the skip button carries its -1.25px block margin, so steps sit on
the 36px pitch. Header title/status use the 20.25/18.75px (Studio 20/18px)
line boxes and the footer gets its 6px top margin. Soft-light fell from 1.54%
to 1.34% and Studio-light from 1.87% to 1.63%.

Remaining gaps: the `edited` tag is still drawn as a following line rather than
the inline `::after`; step detail rows render directly rather than opening via
the 0fr→1fr grid transition; the step hover highlight does not glide between
rows; skip/run/retry/done marker crossfades use reactive swaps rather than
matched geometry.
