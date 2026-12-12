# status-pill parity

Upstream: `packages/react/src/components/status-pill/{StatusPill.tsx,status-pill.css}`
at `bydesignme/designme-dev@4af23ba27e97c8df09dd8acde2e8dd5f71e11771`.
Baselines: [`reference/upstream/status-pill/`](../../../reference/upstream/status-pill/),
provenance in [`provenance.json`](../../../reference/upstream/provenance.json).
Native renders: [`shots/status-pill/`](../../../shots/status-pill/).
Every provenance entry has `validated: true`, the expected text, and empty `truncated`/`blurred` lists; a frame taken mid width-animation or with clipped text is rejected. Both sets are 1440×900; upstream frames were captured from the locally served
static demo with Playwright at 1440×900, clipped to the component stage (site
header, sidebar and demo switcher hidden). The native frames are `ui.Render`
output, not display captures.

## Static comparison

| State | Blueprint L/D | Soft L/D | Studio L/D | Native result |
| --- | --- | --- | --- | --- |
| idle | reference images | reference images | reference images | pale dot, `FG2` label |
| thinking | reference images | reference images | reference images | four-dot mark, shimmer |
| reading | reference images | reference images | reference images | radar mark, shimmer |
| working | reference images | reference images | reference images | spinner, shimmer |
| waiting | reference images | reference images | reference images | amber dot |
| done | reference images | reference images | reference images | green check |
| pill / bar | 40px square hairline / `row+45` | 40px rounded soft shadow / `row+45` | 36px hairline pill / `row+45` | matched per style; Blueprint uses radius 0 and a 1px hairline shadow |
| file chip, action | 24px chip, 28px button | same | 28px ink button | matched |
| disabled | hatch in upstream | half opacity | half opacity | MyGo dims; no hatch |

## Differences (not hidden)

- Upstream's Blueprint disabled controls use a diagonal `--dm-dis-hatch`;
  MyGo's disabled state dims uniformly. A striped background is not drawn.
- The reading radar is now drawn with native boxes (13px ring with an open
  right arc plus a solid centre), not a clock-like SVG. It does not rotate
  in a static 1440×900 render; the rotation is covered by the motion proof.
- Upstream's shimmer is a moving gradient across the text. The port pulses
  opacity (`ui.Keyframes`, `NonMotion`) instead; no gradient sweep.
- Upstream fades a replaced line out over 180ms with a 4px blur before the
  new line arrives (Studio: 3px rise, 150ms, no blur). The port morphs the
  label text in place and crossfades the glyph; the two-beat fade is absent.
- Tooltip on the action button is not present upstream's pill either (the
  demo shows plain Review). No change.
- 1440×900 is our gallery format. Upstream's own shipped thumbnails are
  640×400 and its OG cards 1200×630; those are auxiliary only.

## Motion proof

| Scenario | Upstream | Native |
| --- | --- | --- |
| pill↔bar width morph | [`video`](../../../proof/motion/upstream/status-pill/pill-bar/video.mp4) · [`strip`](../../../proof/motion/upstream/status-pill/pill-bar/strip.png) · [`timing`](../../../proof/motion/upstream/status-pill/pill-bar/timing.json) | [`video`](../../../proof/motion/native/status-pill/pill-bar/video.mp4) · [`strip`](../../../proof/motion/native/status-pill/pill-bar/strip.png) · [`timing`](../../../proof/motion/native/status-pill/pill-bar/timing.json) |
| state loop | [`video`](../../../proof/motion/upstream/status-pill/state-loop/video.mp4) · [`strip`](../../../proof/motion/upstream/status-pill/state-loop/strip.png) | [`video`](../../../proof/motion/native/status-pill/state-loop/video.mp4) · [`strip`](../../../proof/motion/native/status-pill/state-loop/strip.png) |
| hover/press | [`video`](../../../proof/motion/upstream/status-pill/hover-press/video.mp4) · [`strip`](../../../proof/motion/upstream/status-pill/hover-press/strip.png) | [`video`](../../../proof/motion/native/status-pill/hover-press/video.mp4) · [`strip`](../../../proof/motion/native/status-pill/hover-press/strip.png) |

Upstream pill↔bar: 170ms shape change, 430ms total morph, `cubic-bezier(.22,1,.36,1)`
(Studio 420ms). Native: `ui.Transition` Width/Height/Radius with the matching
easing and 450ms (Soft) / 300ms (Blueprint) / 340ms (Studio) durations.
Progress fill: upstream 800ms; native 700ms (Soft slow token).

## State × style × theme matrix

| State | Style | Mode | Upstream | Native | Note |
| --- | --- | --- | --- | --- | --- |
| idle | blueprint | light | [motion](../../../proof/motion/upstream/status-pill/state-loop/strip.png) | [motion](../../../proof/motion/native/status-pill/state-loop/strip.png) | state exercised in motion proof; no separate static baseline |
| idle | blueprint | dark | [motion](../../../proof/motion/upstream/status-pill/state-loop/strip.png) | [motion](../../../proof/motion/native/status-pill/state-loop/strip.png) | state exercised in motion proof; no separate static baseline |
| idle | soft | light | [motion](../../../proof/motion/upstream/status-pill/state-loop/strip.png) | [motion](../../../proof/motion/native/status-pill/state-loop/strip.png) | state exercised in motion proof; no separate static baseline |
| idle | soft | dark | [motion](../../../proof/motion/upstream/status-pill/state-loop/strip.png) | [motion](../../../proof/motion/native/status-pill/state-loop/strip.png) | state exercised in motion proof; no separate static baseline |
| idle | studio | light | [motion](../../../proof/motion/upstream/status-pill/state-loop/strip.png) | [motion](../../../proof/motion/native/status-pill/state-loop/strip.png) | state exercised in motion proof; no separate static baseline |
| idle | studio | dark | [motion](../../../proof/motion/upstream/status-pill/state-loop/strip.png) | [motion](../../../proof/motion/native/status-pill/state-loop/strip.png) | state exercised in motion proof; no separate static baseline |
| thinking | blueprint | light | [motion](../../../proof/motion/upstream/status-pill/state-loop/strip.png) | [motion](../../../proof/motion/native/status-pill/state-loop/strip.png) | state exercised in motion proof; no separate static baseline |
| thinking | blueprint | dark | [motion](../../../proof/motion/upstream/status-pill/state-loop/strip.png) | [motion](../../../proof/motion/native/status-pill/state-loop/strip.png) | state exercised in motion proof; no separate static baseline |
| thinking | soft | light | [motion](../../../proof/motion/upstream/status-pill/state-loop/strip.png) | [motion](../../../proof/motion/native/status-pill/state-loop/strip.png) | state exercised in motion proof; no separate static baseline |
| thinking | soft | dark | [motion](../../../proof/motion/upstream/status-pill/state-loop/strip.png) | [motion](../../../proof/motion/native/status-pill/state-loop/strip.png) | state exercised in motion proof; no separate static baseline |
| thinking | studio | light | [motion](../../../proof/motion/upstream/status-pill/state-loop/strip.png) | [motion](../../../proof/motion/native/status-pill/state-loop/strip.png) | state exercised in motion proof; no separate static baseline |
| thinking | studio | dark | [motion](../../../proof/motion/upstream/status-pill/state-loop/strip.png) | [motion](../../../proof/motion/native/status-pill/state-loop/strip.png) | state exercised in motion proof; no separate static baseline |
| reading | blueprint | light | [frame](../../../reference/upstream/status-pill/blueprint-light.png) | [frame](../../../shots/status-pill/blueprint-light.png) | settled demo state; static baseline |
| reading | blueprint | dark | [frame](../../../reference/upstream/status-pill/blueprint-dark.png) | [frame](../../../shots/status-pill/blueprint-dark.png) | settled demo state; static baseline |
| reading | soft | light | [frame](../../../reference/upstream/status-pill/soft-light.png) | [frame](../../../shots/status-pill/soft-light.png) | settled demo state; static baseline |
| reading | soft | dark | [frame](../../../reference/upstream/status-pill/soft-dark.png) | [frame](../../../shots/status-pill/soft-dark.png) | settled demo state; static baseline |
| reading | studio | light | [frame](../../../reference/upstream/status-pill/studio-light.png) | [frame](../../../shots/status-pill/studio-light.png) | settled demo state; static baseline |
| reading | studio | dark | [frame](../../../reference/upstream/status-pill/studio-dark.png) | [frame](../../../shots/status-pill/studio-dark.png) | settled demo state; static baseline |
| working | blueprint | light | [motion](../../../proof/motion/upstream/status-pill/state-loop/strip.png) | [motion](../../../proof/motion/native/status-pill/state-loop/strip.png) | state exercised in motion proof; no separate static baseline |
| working | blueprint | dark | [motion](../../../proof/motion/upstream/status-pill/state-loop/strip.png) | [motion](../../../proof/motion/native/status-pill/state-loop/strip.png) | state exercised in motion proof; no separate static baseline |
| working | soft | light | [motion](../../../proof/motion/upstream/status-pill/state-loop/strip.png) | [motion](../../../proof/motion/native/status-pill/state-loop/strip.png) | state exercised in motion proof; no separate static baseline |
| working | soft | dark | [motion](../../../proof/motion/upstream/status-pill/state-loop/strip.png) | [motion](../../../proof/motion/native/status-pill/state-loop/strip.png) | state exercised in motion proof; no separate static baseline |
| working | studio | light | [motion](../../../proof/motion/upstream/status-pill/state-loop/strip.png) | [motion](../../../proof/motion/native/status-pill/state-loop/strip.png) | state exercised in motion proof; no separate static baseline |
| working | studio | dark | [motion](../../../proof/motion/upstream/status-pill/state-loop/strip.png) | [motion](../../../proof/motion/native/status-pill/state-loop/strip.png) | state exercised in motion proof; no separate static baseline |
| waiting | blueprint | light | [motion](../../../proof/motion/upstream/status-pill/state-loop/strip.png) | [motion](../../../proof/motion/native/status-pill/state-loop/strip.png) | state exercised in motion proof; no separate static baseline |
| waiting | blueprint | dark | [motion](../../../proof/motion/upstream/status-pill/state-loop/strip.png) | [motion](../../../proof/motion/native/status-pill/state-loop/strip.png) | state exercised in motion proof; no separate static baseline |
| waiting | soft | light | [motion](../../../proof/motion/upstream/status-pill/state-loop/strip.png) | [motion](../../../proof/motion/native/status-pill/state-loop/strip.png) | state exercised in motion proof; no separate static baseline |
| waiting | soft | dark | [motion](../../../proof/motion/upstream/status-pill/state-loop/strip.png) | [motion](../../../proof/motion/native/status-pill/state-loop/strip.png) | state exercised in motion proof; no separate static baseline |
| waiting | studio | light | [motion](../../../proof/motion/upstream/status-pill/state-loop/strip.png) | [motion](../../../proof/motion/native/status-pill/state-loop/strip.png) | state exercised in motion proof; no separate static baseline |
| waiting | studio | dark | [motion](../../../proof/motion/upstream/status-pill/state-loop/strip.png) | [motion](../../../proof/motion/native/status-pill/state-loop/strip.png) | state exercised in motion proof; no separate static baseline |
| done | blueprint | light | [motion](../../../proof/motion/upstream/status-pill/state-loop/strip.png) | [motion](../../../proof/motion/native/status-pill/state-loop/strip.png) | state exercised in motion proof; no separate static baseline |
| done | blueprint | dark | [motion](../../../proof/motion/upstream/status-pill/state-loop/strip.png) | [motion](../../../proof/motion/native/status-pill/state-loop/strip.png) | state exercised in motion proof; no separate static baseline |
| done | soft | light | [motion](../../../proof/motion/upstream/status-pill/state-loop/strip.png) | [motion](../../../proof/motion/native/status-pill/state-loop/strip.png) | state exercised in motion proof; no separate static baseline |
| done | soft | dark | [motion](../../../proof/motion/upstream/status-pill/state-loop/strip.png) | [motion](../../../proof/motion/native/status-pill/state-loop/strip.png) | state exercised in motion proof; no separate static baseline |
| done | studio | light | [motion](../../../proof/motion/upstream/status-pill/state-loop/strip.png) | [motion](../../../proof/motion/native/status-pill/state-loop/strip.png) | state exercised in motion proof; no separate static baseline |
| done | studio | dark | [motion](../../../proof/motion/upstream/status-pill/state-loop/strip.png) | [motion](../../../proof/motion/native/status-pill/state-loop/strip.png) | state exercised in motion proof; no separate static baseline |

## Latest fixes (font weight, color, motion)

- All label, meta and file-chip text now declares `t.WeightRegular` and the
  bundled Inter 400 face is selected (see `docs/font-parity.md`).
- Reading glyph: ring `t.FG2`, center dot `t.FG`, matching upstream's grey
  radar ring with dark center.
- Blueprint uses square corners and a hairline shadow (already fixed earlier);
  disabled states now use `--dm-dis-hatch` via `ui.Stripes`.
- State label transition: 180ms exit with 4px blur, 320ms enter; progress 800ms.
  The moving gradient band of upstream's shimmer is not reproducible with
  MyGo's static gradient attribute; the opacity pulse and gradient tint are.

## Shimmer and label color (bb452a6 follow-up)

- The live label text is `t.FG` with no opacity pulse or static gradient.
  The earlier grey appearance came from lowering the whole text opacity and
  painting a static gradient fill over it; both are removed.
- A clipped 24px highlight band now sweeps across the label in 2200ms linear
  with `ui.Keyframes` + `ui.LivePose(X)`, matching upstream `.dm-shim`.
- Reading's radar keeps its `t.FG2` ring and `t.FG` dot; only the glyph is
  grey, never the label.
