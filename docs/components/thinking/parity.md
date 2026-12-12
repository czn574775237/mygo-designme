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

- Finished marks now use upstream's tile per style: a green disc in Studio,
  a 5px rounded square in Soft and a square in Blueprint, each with its
  check. Header and step marks share the same container.
- Upstream writes a finished result one word every 45ms with a 3px/2px blur;
  the port shows the whole result and fades it in with `s.Enter`.
- `resultTip` renders as a hover `Tip` upstream; the port keeps the field in
  `Step` for API parity but does not render a tooltip.
- Upstream's header hover extends 8px beyond the trace on either side; the
  port keeps the fill inside the header's box.
- Upstream folds 2500ms after completion and reopens after 16s in the demo;
  the port implements the 2500ms fold when `CollapseWhenDone` is set and a
  caller-supplied `Open` signal. The 16s demo reopen is site behavior, not a
  component prop.
- Blueprint uses stepped/blink motion and a dashed connector; the port uses
  a continuous connector and a stepped-compatible easing but not a dash.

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

- Header title (Blueprint `FG2`), step label, step time and result all use
  `t.WeightRegular`; Inter faces are verified in `docs/font-parity.md`.
- Finished connector is `Mix(OK 55%, Line 45%)` rather than solid OK.
- Step entry uses upstream's 460ms Soft / 560ms Studio / 220ms Blueprint;
  Blueprint steps wipe in via `ClipInset` and the connector is dashed.
- Results reveal word by word at 45ms/word with 420ms fade/rise and 2px blur
  outside Studio; Studio header keeps upstream Medium weight.
- Running halo is 1800ms, not 900ms.
- Brand glyphs in results are neutral frame/folder shapes for licensing;
  size and stroke weight match upstream.
