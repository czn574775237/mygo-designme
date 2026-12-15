# thinking parity

Upstream: `packages/react/src/components/thinking/{Thinking.tsx,thinking.css}`
at `bydesignme/designme-dev@4af23ba27e97c8df09dd8acde2e8dd5f71e11771`.
Baselines: [`reference/upstream/thinking/`](../../../reference/upstream/thinking/),
native: [`shots/thinking/`](../../../shots/thinking/), provenance:
[`provenance.json`](../../../reference/upstream/provenance.json). Every provenance entry is validated for complete text, no clipping and no
active blur animation. Both are 1440×900 stage-only renders.

## Static comparison

| Aspect | Upstream | Native |
| --- | --- | --- |
| Trace width / font | 420px, 14px | 420px, 14px |
| Header | `calc(100%+16px)`, 6px/8px padding, 10px gap, 18px mark | 420px header, 6px/8px padding, 10px gap, 18px mark |
| Step row | 18px mark, 10px gap, 6px padding, 1.5px connector at x=8.25 | same mark/gap/padding; 1.5px connector at x=8.25 |
| Result | 13px muted; done result written a word at a time | 13px muted; full result shown |
| Duration | 12px muted at the right of the label | 12px muted at the right |
| Studio | 22px card, 48px header, 16px padding, 10px/16px list, 16px marks | matched |
| Running / retry / done | accent ring / amber clock / green disc | matched colors and glyphs |
| Folded | header only | matched |

## Differences (not hidden)

- Step marks are circles in every style (`border-radius:50%`), with the
  per-style colour and check glyph; the header and step marks share the
  container.
- A finished result now reveals one word every 45ms with a 420ms fade/rise
  and 2px blur outside Studio, via `thinking.go:words()`.
- `resultTip` renders as a hover `Tip` upstream; the port keeps the field in
  `Step` for API parity but does not render a tooltip.
- Upstream's header hover extends 8px beyond the trace on either side; the
  port keeps the fill inside the header's box.
- Upstream folds 2500ms after completion and reopens after 16s in the demo;
  the port implements the 2500ms fold when `CollapseWhenDone` is set and a
  caller-supplied `Open` signal. The 16s demo reopen is site behavior, not a
  component prop.
- Blueprint steps wipe in with `ClipInset` and the connector is dashed
  (`s.BorderStyle(s.Dashed)`); see `docs/motion-parity.md`.

## Motion proof

| Scenario | Upstream | Native |
| --- | --- | --- |
| fold/unfold | [`video`](../../../proof/motion/upstream/thinking/fold-unfold/video.mp4) · [`strip`](../../../proof/motion/upstream/thinking/fold-unfold/strip.png) · [`timing`](../../../proof/motion/upstream/thinking/fold-unfold/timing.json) | [`video`](../../../proof/motion/native/thinking/fold-unfold/video.mp4) · [`strip`](../../../proof/motion/native/thinking/fold-unfold/strip.png) · [`timing`](../../../proof/motion/native/thinking/fold-unfold/timing.json) |
| steps / halo | [`video`](../../../proof/motion/upstream/thinking/step-loop/video.mp4) · [`strip`](../../../proof/motion/upstream/thinking/step-loop/strip.png) | [`video`](../../../proof/motion/native/thinking/step-loop/video.mp4) · [`strip`](../../../proof/motion/native/thinking/step-loop/strip.png) |
| hover/press | [`video`](../../../proof/motion/upstream/thinking/hover-press/video.mp4) · [`strip`](../../../proof/motion/upstream/thinking/hover-press/strip.png) | [`video`](../../../proof/motion/native/thinking/hover-press/video.mp4) · [`strip`](../../../proof/motion/native/thinking/hover-press/strip.png) |

Upstream step entrance is 460ms with a 1.5px blur (Studio 560ms, no blur);
native step enter is `s.Enter(opacity 0, y 6)` with 220/360ms depending on
style. Native halo uses `ui.LiveOpacity` on a repeating 900ms keyframe;
upstream's halo is a 1.8s box-shadow pulse. Parity is perceptual, not a
property-for-property match.

## State × style × theme matrix

| State | Style | Mode | Upstream | Native | Note |
| --- | --- | --- | --- | --- | --- |
| running | blueprint | light | [motion](../../../proof/motion/upstream/thinking/step-loop/strip.png) | [motion](../../../proof/motion/native/thinking/step-loop/strip.png) | state exercised in motion proof; no separate static baseline |
| running | blueprint | dark | [motion](../../../proof/motion/upstream/thinking/step-loop/strip.png) | [motion](../../../proof/motion/native/thinking/step-loop/strip.png) | state exercised in motion proof; no separate static baseline |
| running | soft | light | [motion](../../../proof/motion/upstream/thinking/step-loop/strip.png) | [motion](../../../proof/motion/native/thinking/step-loop/strip.png) | state exercised in motion proof; no separate static baseline |
| running | soft | dark | [motion](../../../proof/motion/upstream/thinking/step-loop/strip.png) | [motion](../../../proof/motion/native/thinking/step-loop/strip.png) | state exercised in motion proof; no separate static baseline |
| running | studio | light | [motion](../../../proof/motion/upstream/thinking/step-loop/strip.png) | [motion](../../../proof/motion/native/thinking/step-loop/strip.png) | state exercised in motion proof; no separate static baseline |
| running | studio | dark | [motion](../../../proof/motion/upstream/thinking/step-loop/strip.png) | [motion](../../../proof/motion/native/thinking/step-loop/strip.png) | state exercised in motion proof; no separate static baseline |
| retry | blueprint | light | [motion](../../../proof/motion/upstream/thinking/step-loop/strip.png) | [motion](../../../proof/motion/native/thinking/step-loop/strip.png) | state exercised in motion proof; no separate static baseline |
| retry | blueprint | dark | [motion](../../../proof/motion/upstream/thinking/step-loop/strip.png) | [motion](../../../proof/motion/native/thinking/step-loop/strip.png) | state exercised in motion proof; no separate static baseline |
| retry | soft | light | [motion](../../../proof/motion/upstream/thinking/step-loop/strip.png) | [motion](../../../proof/motion/native/thinking/step-loop/strip.png) | state exercised in motion proof; no separate static baseline |
| retry | soft | dark | [motion](../../../proof/motion/upstream/thinking/step-loop/strip.png) | [motion](../../../proof/motion/native/thinking/step-loop/strip.png) | state exercised in motion proof; no separate static baseline |
| retry | studio | light | [motion](../../../proof/motion/upstream/thinking/step-loop/strip.png) | [motion](../../../proof/motion/native/thinking/step-loop/strip.png) | state exercised in motion proof; no separate static baseline |
| retry | studio | dark | [motion](../../../proof/motion/upstream/thinking/step-loop/strip.png) | [motion](../../../proof/motion/native/thinking/step-loop/strip.png) | state exercised in motion proof; no separate static baseline |
| done | blueprint | light | [frame](../../../reference/upstream/thinking/blueprint-light.png) | [frame](../../../shots/thinking/blueprint-light.png) | settled demo state; static baseline |
| done | blueprint | dark | [frame](../../../reference/upstream/thinking/blueprint-dark.png) | [frame](../../../shots/thinking/blueprint-dark.png) | settled demo state; static baseline |
| done | soft | light | [frame](../../../reference/upstream/thinking/soft-light.png) | [frame](../../../shots/thinking/soft-light.png) | settled demo state; static baseline |
| done | soft | dark | [frame](../../../reference/upstream/thinking/soft-dark.png) | [frame](../../../shots/thinking/soft-dark.png) | settled demo state; static baseline |
| done | studio | light | [frame](../../../reference/upstream/thinking/studio-light.png) | [frame](../../../shots/thinking/studio-light.png) | settled demo state; static baseline |
| done | studio | dark | [frame](../../../reference/upstream/thinking/studio-dark.png) | [frame](../../../shots/thinking/studio-dark.png) | settled demo state; static baseline |
| folded | blueprint | light | [motion](../../../proof/motion/upstream/thinking/step-loop/strip.png) | [motion](../../../proof/motion/native/thinking/step-loop/strip.png) | state exercised in motion proof; no separate static baseline |
| folded | blueprint | dark | [motion](../../../proof/motion/upstream/thinking/step-loop/strip.png) | [motion](../../../proof/motion/native/thinking/step-loop/strip.png) | state exercised in motion proof; no separate static baseline |
| folded | soft | light | [motion](../../../proof/motion/upstream/thinking/step-loop/strip.png) | [motion](../../../proof/motion/native/thinking/step-loop/strip.png) | state exercised in motion proof; no separate static baseline |
| folded | soft | dark | [motion](../../../proof/motion/upstream/thinking/step-loop/strip.png) | [motion](../../../proof/motion/native/thinking/step-loop/strip.png) | state exercised in motion proof; no separate static baseline |
| folded | studio | light | [motion](../../../proof/motion/upstream/thinking/step-loop/strip.png) | [motion](../../../proof/motion/native/thinking/step-loop/strip.png) | state exercised in motion proof; no separate static baseline |
| folded | studio | dark | [motion](../../../proof/motion/upstream/thinking/step-loop/strip.png) | [motion](../../../proof/motion/native/thinking/step-loop/strip.png) | state exercised in motion proof; no separate static baseline |
| empty | blueprint | light | [motion](../../../proof/motion/upstream/thinking/step-loop/strip.png) | [motion](../../../proof/motion/native/thinking/step-loop/strip.png) | state exercised in motion proof; no separate static baseline |
| empty | blueprint | dark | [motion](../../../proof/motion/upstream/thinking/step-loop/strip.png) | [motion](../../../proof/motion/native/thinking/step-loop/strip.png) | state exercised in motion proof; no separate static baseline |
| empty | soft | light | [motion](../../../proof/motion/upstream/thinking/step-loop/strip.png) | [motion](../../../proof/motion/native/thinking/step-loop/strip.png) | state exercised in motion proof; no separate static baseline |
| empty | soft | dark | [motion](../../../proof/motion/upstream/thinking/step-loop/strip.png) | [motion](../../../proof/motion/native/thinking/step-loop/strip.png) | state exercised in motion proof; no separate static baseline |
| empty | studio | light | [motion](../../../proof/motion/upstream/thinking/step-loop/strip.png) | [motion](../../../proof/motion/native/thinking/step-loop/strip.png) | state exercised in motion proof; no separate static baseline |
| empty | studio | dark | [motion](../../../proof/motion/upstream/thinking/step-loop/strip.png) | [motion](../../../proof/motion/native/thinking/step-loop/strip.png) | state exercised in motion proof; no separate static baseline |

## Latest fixes (font weight, color, motion)

- Header title uses upstream `t.FG` in every style; step label, step time
  and result use `t.WeightRegular`. Every text node sets
  `tokens.Font(t, weight)`; the probe is in `docs/font-parity.md`.
- Finished connector is `Mix(OK 55%, Line 45%)` rather than solid OK.
- Step entry uses upstream's 460ms Soft / 560ms Studio / 220ms Blueprint;
  Blueprint steps wipe in via `ClipInset` and the connector is dashed.
- Results reveal word by word at 45ms/word with 420ms fade/rise and 2px blur
  outside Studio; Studio header keeps upstream Medium weight.
- Brand glyphs in results are neutral frame shapes for licensing; the
  composer context chip also uses `frame` instead of `folder`. Size and
  stroke weight match upstream.
- The header mark is outline-only (transparent fill) outside Studio;
  Studio keeps the upstream filled disc. Step marks are circles in every
  style. Step label/time ink matches Inter Regular exactly (164px/21px).

## Header mark ring (round 4)

- Outside Studio the finished header mark is a 1.5px green outline ring with
  the check, with transparent fill; Studio keeps the filled green disc.

## Solid 2 calibration

Read against Solid 2 `web/src/components/thinking/{Thinking.tsx,thinking.css,Demo.tsx}`.

- Non-Studio finished header mark is the upstream `ok` circle-check glyph (14px)
  in `--dm-ok`, not a hand-drawn ring; running uses the four-dot `Think` mark
  turning 180° over 1.6s. Studio keeps the filled 16px `--dm-ok-mark` disc and
  draws its 10px tick at stroke 3.2.
- Header geometry: non-Studio `width: calc(100% + 16px)` with `-8px` side
  margin, 6/8 padding and `10px * --dm-rk` radius; hover/press is a 6px halo
  around the chevron, not a row fill. Studio header keeps 16px padding, a
  20px line-height, 2px mark top offset and 3px chevron top offset.
- Studio list has its hairline on top (`border-top`), steps use 5px vertical
  padding, labels/time 19px line-height and results 17px. Result words fade/rise
  at 300ms Blueprint, 420ms Soft, 560ms Studio (no blur in Studio).
- Connectors follow upstream: 1.5px at left 8.25, top 29, bottom −5 (Studio
  1px at 7.5, top 26.5, bottom −2.5 in `--dm-line-strong`; Blueprint 1px dashed
  rail at 8.5 with solid `--dm-ok` done segment). The done overlay grows from
  the top with a scaleY enter.
- Fold/unfold now uses MyGo `Collapse` height + opacity over `--dm-t`, matching
  `.dm-fold`; static shots stay settled.

Remaining gaps: `resultTip` tooltip on results, the grid-row reveal of the
result container when a result first appears, exact CSS ring-spinner geometry
in Studio (mygo `ui.Spinner`), and residual ~0.6–1.1% soft/studio pixel
difference from font rasterization and the reference's captured word reveal.
