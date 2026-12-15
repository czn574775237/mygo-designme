# toast parity

Upstream: `packages/react/src/components/toast/{Toast.tsx,toast.css}` at
`bydesignme/designme-dev@4af23ba27e97c8df09dd8acde2e8dd5f71e11771`.
Baselines: [`reference/upstream/toast/`](../../../reference/upstream/toast/) with
[`provenance.json`](../../../reference/upstream/toast/provenance.json).
Native frames: [`shots/toast/`](../../../shots/toast/). Both sets are 1440×900;
upstream is a stage-only Playwright capture and native is `ui.Render`.

The validated state is the upstream story's error beat: title
“Slide 7 doesn’t match”, description “The sheet says 41k, not 14k”, actions
Skip / Fix slide 7, four steps, the check glyph flagged at slide 7.

## Static comparison

| State | Blueprint L/D | Soft L/D | Studio L/D | Native |
| --- | --- | --- | --- | --- |
| error card | reference images | reference images | reference images | 380px card on `--dm-raised`, hairline / soft shadow / 12px corners |
| title / description | reference images | reference images | reference images | 13px/500 + 12px/400, at `--dm-fg` / `--dm-muted` |
| steps (closed) | reference images | reference images | reference images | open by chevron; 28px rows, 12.5px `--dm-fg2` |
| footer | reference images | reference images | reference images | 16px padding, 1px hairline, 28px pills |
| glyph | reference images | reference images | reference images | neutral 64×40 hand of slides, locally drawn |
| working → Stop | motion proof | motion proof | motion proof | spinner + Stop button, title shimmer |
| countdown | motion proof | motion proof | motion proof | 28px conic ring, held by hover/focus |

## Text size / color audit

Every native text node declares an exact upstream size and color; no size or
color was tuned to a pixel metric. `tokens.Font(t, weight)` supplies only the
family and the audited weight face.

| Node | Native | Upstream CSS |
| --- | --- | --- |
| Title | `FontSize(13)`, `FixedLineHeight(18)`, `WeightMedium`, `t.FG` | `toast.css:30` (`13px/18px`, 500) |
| Description | `FontSize(12)`, `FixedLineHeight(18)`, `WeightRegular`, `t.Muted` | `toast.css:32` |
| Step label | `FontSize(12.5)`, `FixedLineHeight(18)`, `t.FG2` | `toast.css:61` |
| Step detail | `FontSize(12.5)`, `t.Muted` | `toast.css:66` |
| Footer button | `FontSize(12.5)`, `WeightMedium` | `designme.css:205` (`.dm-pill.dm-sm`) |
| Glyph mark | `t.FG2`, statuses `OKMark`/`BadMark`/`WarnMark`/`Muted` | `toast.css:43`, `46-49` |

`FixedLineHeight` is used because MyGo's `LineHeight` is a multiplier while
the upstream values are pixels.

## Differences (not hidden)

- The hand-of-slides glyph is a local, neutral 64×40 drawing of cards, not the
  upstream SVG artwork; no third-party icon set or brand art is embedded.
  Its size and visual weight match `toast.css:92`.
- `Outline` on the secondary footer pill is a 1px `--dm-line` border rather
  than upstream's inset box-shadow (`designme.css:182`); both are hairlines.
- The countdown ring is a conic border instead of an SVG `stroke-dasharray`
  (`toast.css:51-55`); it drains over the same `Duration`, starts full at
  rest, and stops under hover/focus.
- Step rows align their marks in a 64px column when the card has a glyph and
  a 20px column for plain status cards; the footer uses the Studio strip
  background, and the chevron rotates over the base duration.
- Swipe is exposed as a `DismissReason`; the native card does not implement a
  pointer-drag gesture in this batch.
- The screen-reader announcements (`role=status` / `role=alert`) are labelled
  on the card rather than rendered as two hidden live regions.

## Motion proof

Upstream's strip captures the auto-play story (error → fixing) because the
demo advances on its own; its timing.json holds the 60Hz WAAPI samples of the
scripted interaction. The native strip shows the scripted steps/Escape frames.

| Scenario | Upstream | Native |
| --- | --- | --- |
| steps + Escape | [`strip`](../../../proof/motion/upstream/toast/steps-escape/strip.png) · [`timing`](../../../proof/motion/upstream/toast/steps-escape/timing.json) | [`strip`](../../../proof/motion/native/toast/steps-escape/strip.png) · [`timing`](../../../proof/motion/native/toast/steps-escape/timing.json) |
| reduced motion | same scenario, `prefers-reduced-motion` | [`strip`](../../../proof/motion/native/toast/steps-escape-reduce/strip.png) |

Upstream fades steps over `--dm-t-fast` and exits over `--dm-t` with the style
easing (`toast.css:25`, `88`). Native uses `motion.Transition(t, "fast")` and
the same easing; exact per-frame opacity is not claimed because the upstream
strip is a Playwright screenshot sequence, not a 60fps screencast. The timing
JSON records 60Hz WAAPI samples separately.

## License / brand

Copy and demo text come from the upstream MIT source. The glyph is locally
drawn neutral cards; no Figma, folder or other brand artwork is used.

## Per-node font audit (product gate)

`ui.NewTester` renders the real `toast.StageDemo`, `tt.Find` locates each
node, and the node is compared with an isolated Inter render at the same
size/weight/color at both **190** core-ink and **220** strict-ink cuts
(±15% ink and mean stroke). Full table and outline hashes:
[`proof/font/lane4-audit.md`](../../../proof/font/lane4-audit.md).

| Node | Real 190 | Isolated 190 | Δ190 | Real 220 | Isolated 220 | Δ220 | Upstream raw 190/220 | Gate |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| title 13px/500 | 343/34.30 | 343/34.30 | +0.0% | 343/34.30 | 343/34.30 | +0.0% | 313/31.30 / 313/31.30 | PASS |
| description 12px/400 | 392/35.64 | 392/35.64 | +0.0% | 392/35.64 | 392/35.64 | +0.0% | 480/43.64 / 480/43.64 | PASS |
| Skip 12.5px/500 | 70/6.36 | 71/6.45 | +1.4% | 70/6.36 | 71/6.45 | +1.4% | 64/5.82 / 64/5.82 | PASS |

Upstream raw ink is raster-only evidence (Core Text TTF vs Chromium WOFF2),
not a pass/fail criterion. The bundled Inter 500 outline hash matches
upstream WOFF2 exactly. Sizes and colors remain the upstream CSS values
cited above; nothing was tuned.

## Structure checklist (1:1)

Component-level side-by-side crop:
[`lane4-toast-soft-light-pair.png`](../../../proof/structure/lane4-toast-soft-light-pair.png).

| Structure | Upstream | Native |
| --- | --- | --- |
| icon vector | 12-card hand fanned around (32,56) in 64×40, 1.2px stroke, red draft card with white rules | `deck()` draws the same 12 projected cards locally; no bell glyph, no brand art |
| flagged / done badge | red card, green check disc on `done` | `t.BadMark` card + `t.OKMark` 13px disc |
| chevron / fold | 14px, rotates to 180° when steps open | `glyphs.Get("chevron")` 14px, `s.Rotate(180)` on `open` |
| divider | footer top hairline, `color-mix(in srgb, var(--dm-fg) 10%)`, 1px full width | 1px full-width box, `alpha(t.FG, 0.1)` (Studio `t.Line`) above the action row |
| action area | 16px padding, 8px gap, right aligned | same |

Sizes and colors still point to `toast.css`; only the missing structure was
added. No renderer or shared token/icon file was changed.
