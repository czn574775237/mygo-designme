# composer parity

Upstream: `packages/react/src/components/composer/{Composer.tsx,composer.css}`
at `bydesignme/designme-dev@4af23ba27e97c8df09dd8acde2e8dd5f71e11771`.
Baselines: [`reference/upstream/composer/`](../../../reference/upstream/composer/),
native: [`shots/composer/`](../../../shots/composer/), provenance:
[`provenance.json`](../../../reference/upstream/provenance.json).

## Static comparison

| Aspect | Upstream | Native |
| --- | --- | --- |
| Text | 14px/1.5, 54–160px, padding 14/16/4 | same |
| Box | radius 14 (squircle 22) + layered shadow | radius 22 (Soft), 0 (Blueprint), 16 (Studio) |
| Attachments | 16px 16px 0, chips | 4px gap above the field |
| Toolbar | 4px 16px 16px, 32px icon buttons | same |
| Menus | 264px, radio rows with label + detail + check | 264px, radio rows with label + detail + check |
| Send | 32px accent circle, `↑`, disabled until text/file | same, native button with accessible name |
| Busy | Send→Stop (square) | same |
| Dictation | red dot, clock, Cancel, Done | same |
| Placeholder / ADD / MODES copy | upstream text | copied verbatim |

## Differences (not hidden)

- Upstream's text field has no visible border; the port draws a native
  `ui.TextArea`. Its border is set to width 0.
- Upstream's thread uses chat bubbles with a file chip inside the user card
  and a quiet line for the agent. `Props.Bubbles` reproduces that hierarchy
  (right-aligned card via `AlignSelf(End)`, 16px padding, 26px chip above the
  words, chip left-aligned, regular weight, agent line left-aligned and
  14px/1.5). The thread and box sit in the root's 14px column; the box itself
  has no padding (the textarea and toolbar carry upstream's 14/16/4 and
  4/16/16 insets), fixing the double padding that made the box 18px tall.
  Blueprint uses a 300px card with a square chip and, per Solid 2's Demo,
  omits the agent line in the settled Blueprint frame. No avatar artwork is
  reproduced (that would be DesignMe art).
- The composer box and menu use local upstream `--dm-shadow` /
  `--dm-shadow-pop`; `tokens.Theme.ShadowAttr()` is not the Blueprint or
  Studio-light card shadow.
- Calibration mismatch against `/tmp/ref-all`: soft/dark 1.48→0.72,
  soft/light 0.79→0.64, studio/dark 0.81→0.73, studio/light 1.03→0.78,
  blue/light 0.70→0.69. Blueprint-dark is 2.69% against the old upstream
  reference because that reference reserves an empty agent-line gap (47px)
  while Solid 2's settled Blueprint demo intentionally omits the agent line
  (14px gap); the native frame follows Solid 2.
- Upstream menus open below/above according to space and are clamped to the
  window; MyGo's `MenuBase` handles placement with its own rules.
- The upstream attach menu offers a Figma frame using the Figma brand icon;
  the port uses a locally drawn generic frame mark, with the same label and
  detail text. No brand graphics are bundled.
- Upstream's send button is disabled with upstream's `--dm-dis` styling; the
  port uses MyGo's disabled state plus a soft fill.
- Upstream's textarea grows by measuring `scrollHeight`; the port uses
  `ui.TextArea.Lines(1,7)` plus min/max height. Very long lines wrap
  differently.
- Dictation seconds follow a native clock in the gallery demo; upstream's
  demo counts with `useSeconds`.

## Motion proof

| Scenario | Upstream | Native |
| --- | --- | --- |
| mode switch | [`video`](../../../proof/motion/upstream/composer/mode-switch/video.mp4) · [`strip`](../../../proof/motion/upstream/composer/mode-switch/strip.png) · [`timing`](../../../proof/motion/upstream/composer/mode-switch/timing.json) | [`video`](../../../proof/motion/native/composer/mode-switch/video.mp4) · [`strip`](../../../proof/motion/native/composer/mode-switch/strip.png) · [`timing`](../../../proof/motion/native/composer/mode-switch/timing.json) |
| send hover/press | [`video`](../../../proof/motion/upstream/composer/send-hover-press/video.mp4) · [`strip`](../../../proof/motion/upstream/composer/send-hover-press/strip.png) · [`timing`](../../../proof/motion/upstream/composer/send-hover-press/timing.json) | [`video`](../../../proof/motion/native/composer/send-hover-press/video.mp4) · [`strip`](../../../proof/motion/native/composer/send-hover-press/strip.png) · [`timing`](../../../proof/motion/native/composer/send-hover-press/timing.json) |
| attachment appear | [`video`](../../../proof/motion/upstream/composer/attachment-appear/video.mp4) · [`strip`](../../../proof/motion/upstream/composer/attachment-appear/strip.png) · [`timing`](../../../proof/motion/upstream/composer/attachment-appear/timing.json) | [`video`](../../../proof/motion/native/composer/attachment-appear/video.mp4) · [`strip`](../../../proof/motion/native/composer/attachment-appear/strip.png) · [`timing`](../../../proof/motion/native/composer/attachment-appear/timing.json) |

Upstream menu rows glide in Studio (30ms stagger) and fade without blur.
The port staggers each row by `i*30ms` in `composer.go:menuItem()`; see
`docs/motion-parity.md`.

## State × style × theme matrix

| State | Style | Mode | Upstream | Native | Note |
| --- | --- | --- | --- | --- | --- |
| empty draft | blueprint | light | [frame](../../../reference/upstream/composer/blueprint-light.png) | [frame](../../../shots/composer/blueprint-light.png) | settled demo state; static baseline |
| empty draft | blueprint | dark | [frame](../../../reference/upstream/composer/blueprint-dark.png) | [frame](../../../shots/composer/blueprint-dark.png) | settled demo state; static baseline |
| empty draft | soft | light | [frame](../../../reference/upstream/composer/soft-light.png) | [frame](../../../shots/composer/soft-light.png) | settled demo state; static baseline |
| empty draft | soft | dark | [frame](../../../reference/upstream/composer/soft-dark.png) | [frame](../../../shots/composer/soft-dark.png) | settled demo state; static baseline |
| empty draft | studio | light | [frame](../../../reference/upstream/composer/studio-light.png) | [frame](../../../shots/composer/studio-light.png) | settled demo state; static baseline |
| empty draft | studio | dark | [frame](../../../reference/upstream/composer/studio-dark.png) | [frame](../../../shots/composer/studio-dark.png) | settled demo state; static baseline |
| typed draft | blueprint | light | [motion](../../../proof/motion/upstream/composer/mode-switch/strip.png) | [motion](../../../proof/motion/native/composer/mode-switch/strip.png) | state exercised in motion proof; no separate static baseline |
| typed draft | blueprint | dark | [motion](../../../proof/motion/upstream/composer/mode-switch/strip.png) | [motion](../../../proof/motion/native/composer/mode-switch/strip.png) | state exercised in motion proof; no separate static baseline |
| typed draft | soft | light | [motion](../../../proof/motion/upstream/composer/mode-switch/strip.png) | [motion](../../../proof/motion/native/composer/mode-switch/strip.png) | state exercised in motion proof; no separate static baseline |
| typed draft | soft | dark | [motion](../../../proof/motion/upstream/composer/mode-switch/strip.png) | [motion](../../../proof/motion/native/composer/mode-switch/strip.png) | state exercised in motion proof; no separate static baseline |
| typed draft | studio | light | [motion](../../../proof/motion/upstream/composer/mode-switch/strip.png) | [motion](../../../proof/motion/native/composer/mode-switch/strip.png) | state exercised in motion proof; no separate static baseline |
| typed draft | studio | dark | [motion](../../../proof/motion/upstream/composer/mode-switch/strip.png) | [motion](../../../proof/motion/native/composer/mode-switch/strip.png) | state exercised in motion proof; no separate static baseline |
| busy / stop | blueprint | light | [motion](../../../proof/motion/upstream/composer/mode-switch/strip.png) | [motion](../../../proof/motion/native/composer/mode-switch/strip.png) | state exercised in motion proof; no separate static baseline |
| busy / stop | blueprint | dark | [motion](../../../proof/motion/upstream/composer/mode-switch/strip.png) | [motion](../../../proof/motion/native/composer/mode-switch/strip.png) | state exercised in motion proof; no separate static baseline |
| busy / stop | soft | light | [motion](../../../proof/motion/upstream/composer/mode-switch/strip.png) | [motion](../../../proof/motion/native/composer/mode-switch/strip.png) | state exercised in motion proof; no separate static baseline |
| busy / stop | soft | dark | [motion](../../../proof/motion/upstream/composer/mode-switch/strip.png) | [motion](../../../proof/motion/native/composer/mode-switch/strip.png) | state exercised in motion proof; no separate static baseline |
| busy / stop | studio | light | [motion](../../../proof/motion/upstream/composer/mode-switch/strip.png) | [motion](../../../proof/motion/native/composer/mode-switch/strip.png) | state exercised in motion proof; no separate static baseline |
| busy / stop | studio | dark | [motion](../../../proof/motion/upstream/composer/mode-switch/strip.png) | [motion](../../../proof/motion/native/composer/mode-switch/strip.png) | state exercised in motion proof; no separate static baseline |
| attachment loading | blueprint | light | [motion](../../../proof/motion/upstream/composer/mode-switch/strip.png) | [motion](../../../proof/motion/native/composer/mode-switch/strip.png) | state exercised in motion proof; no separate static baseline |
| attachment loading | blueprint | dark | [motion](../../../proof/motion/upstream/composer/mode-switch/strip.png) | [motion](../../../proof/motion/native/composer/mode-switch/strip.png) | state exercised in motion proof; no separate static baseline |
| attachment loading | soft | light | [motion](../../../proof/motion/upstream/composer/mode-switch/strip.png) | [motion](../../../proof/motion/native/composer/mode-switch/strip.png) | state exercised in motion proof; no separate static baseline |
| attachment loading | soft | dark | [motion](../../../proof/motion/upstream/composer/mode-switch/strip.png) | [motion](../../../proof/motion/native/composer/mode-switch/strip.png) | state exercised in motion proof; no separate static baseline |
| attachment loading | studio | light | [motion](../../../proof/motion/upstream/composer/mode-switch/strip.png) | [motion](../../../proof/motion/native/composer/mode-switch/strip.png) | state exercised in motion proof; no separate static baseline |
| attachment loading | studio | dark | [motion](../../../proof/motion/upstream/composer/mode-switch/strip.png) | [motion](../../../proof/motion/native/composer/mode-switch/strip.png) | state exercised in motion proof; no separate static baseline |
| attachment error | blueprint | light | [motion](../../../proof/motion/upstream/composer/mode-switch/strip.png) | [motion](../../../proof/motion/native/composer/mode-switch/strip.png) | state exercised in motion proof; no separate static baseline |
| attachment error | blueprint | dark | [motion](../../../proof/motion/upstream/composer/mode-switch/strip.png) | [motion](../../../proof/motion/native/composer/mode-switch/strip.png) | state exercised in motion proof; no separate static baseline |
| attachment error | soft | light | [motion](../../../proof/motion/upstream/composer/mode-switch/strip.png) | [motion](../../../proof/motion/native/composer/mode-switch/strip.png) | state exercised in motion proof; no separate static baseline |
| attachment error | soft | dark | [motion](../../../proof/motion/upstream/composer/mode-switch/strip.png) | [motion](../../../proof/motion/native/composer/mode-switch/strip.png) | state exercised in motion proof; no separate static baseline |
| attachment error | studio | light | [motion](../../../proof/motion/upstream/composer/mode-switch/strip.png) | [motion](../../../proof/motion/native/composer/mode-switch/strip.png) | state exercised in motion proof; no separate static baseline |
| attachment error | studio | dark | [motion](../../../proof/motion/upstream/composer/mode-switch/strip.png) | [motion](../../../proof/motion/native/composer/mode-switch/strip.png) | state exercised in motion proof; no separate static baseline |
| context menu | blueprint | light | [motion](../../../proof/motion/upstream/composer/mode-switch/strip.png) | [motion](../../../proof/motion/native/composer/mode-switch/strip.png) | state exercised in motion proof; no separate static baseline |
| context menu | blueprint | dark | [motion](../../../proof/motion/upstream/composer/mode-switch/strip.png) | [motion](../../../proof/motion/native/composer/mode-switch/strip.png) | state exercised in motion proof; no separate static baseline |
| context menu | soft | light | [motion](../../../proof/motion/upstream/composer/mode-switch/strip.png) | [motion](../../../proof/motion/native/composer/mode-switch/strip.png) | state exercised in motion proof; no separate static baseline |
| context menu | soft | dark | [motion](../../../proof/motion/upstream/composer/mode-switch/strip.png) | [motion](../../../proof/motion/native/composer/mode-switch/strip.png) | state exercised in motion proof; no separate static baseline |
| context menu | studio | light | [motion](../../../proof/motion/upstream/composer/mode-switch/strip.png) | [motion](../../../proof/motion/native/composer/mode-switch/strip.png) | state exercised in motion proof; no separate static baseline |
| context menu | studio | dark | [motion](../../../proof/motion/upstream/composer/mode-switch/strip.png) | [motion](../../../proof/motion/native/composer/mode-switch/strip.png) | state exercised in motion proof; no separate static baseline |
| mode menu | blueprint | light | [motion](../../../proof/motion/upstream/composer/mode-switch/strip.png) | [motion](../../../proof/motion/native/composer/mode-switch/strip.png) | state exercised in motion proof; no separate static baseline |
| mode menu | blueprint | dark | [motion](../../../proof/motion/upstream/composer/mode-switch/strip.png) | [motion](../../../proof/motion/native/composer/mode-switch/strip.png) | state exercised in motion proof; no separate static baseline |
| mode menu | soft | light | [motion](../../../proof/motion/upstream/composer/mode-switch/strip.png) | [motion](../../../proof/motion/native/composer/mode-switch/strip.png) | state exercised in motion proof; no separate static baseline |
| mode menu | soft | dark | [motion](../../../proof/motion/upstream/composer/mode-switch/strip.png) | [motion](../../../proof/motion/native/composer/mode-switch/strip.png) | state exercised in motion proof; no separate static baseline |
| mode menu | studio | light | [motion](../../../proof/motion/upstream/composer/mode-switch/strip.png) | [motion](../../../proof/motion/native/composer/mode-switch/strip.png) | state exercised in motion proof; no separate static baseline |
| mode menu | studio | dark | [motion](../../../proof/motion/upstream/composer/mode-switch/strip.png) | [motion](../../../proof/motion/native/composer/mode-switch/strip.png) | state exercised in motion proof; no separate static baseline |
| dictating | blueprint | light | [motion](../../../proof/motion/upstream/composer/mode-switch/strip.png) | [motion](../../../proof/motion/native/composer/mode-switch/strip.png) | state exercised in motion proof; no separate static baseline |
| dictating | blueprint | dark | [motion](../../../proof/motion/upstream/composer/mode-switch/strip.png) | [motion](../../../proof/motion/native/composer/mode-switch/strip.png) | state exercised in motion proof; no separate static baseline |
| dictating | soft | light | [motion](../../../proof/motion/upstream/composer/mode-switch/strip.png) | [motion](../../../proof/motion/native/composer/mode-switch/strip.png) | state exercised in motion proof; no separate static baseline |
| dictating | soft | dark | [motion](../../../proof/motion/upstream/composer/mode-switch/strip.png) | [motion](../../../proof/motion/native/composer/mode-switch/strip.png) | state exercised in motion proof; no separate static baseline |
| dictating | studio | light | [motion](../../../proof/motion/upstream/composer/mode-switch/strip.png) | [motion](../../../proof/motion/native/composer/mode-switch/strip.png) | state exercised in motion proof; no separate static baseline |
| dictating | studio | dark | [motion](../../../proof/motion/upstream/composer/mode-switch/strip.png) | [motion](../../../proof/motion/native/composer/mode-switch/strip.png) | state exercised in motion proof; no separate static baseline |
| disabled | blueprint | light | [motion](../../../proof/motion/upstream/composer/mode-switch/strip.png) | [motion](../../../proof/motion/native/composer/mode-switch/strip.png) | state exercised in motion proof; no separate static baseline |
| disabled | blueprint | dark | [motion](../../../proof/motion/upstream/composer/mode-switch/strip.png) | [motion](../../../proof/motion/native/composer/mode-switch/strip.png) | state exercised in motion proof; no separate static baseline |
| disabled | soft | light | [motion](../../../proof/motion/upstream/composer/mode-switch/strip.png) | [motion](../../../proof/motion/native/composer/mode-switch/strip.png) | state exercised in motion proof; no separate static baseline |
| disabled | soft | dark | [motion](../../../proof/motion/upstream/composer/mode-switch/strip.png) | [motion](../../../proof/motion/native/composer/mode-switch/strip.png) | state exercised in motion proof; no separate static baseline |
| disabled | studio | light | [motion](../../../proof/motion/upstream/composer/mode-switch/strip.png) | [motion](../../../proof/motion/native/composer/mode-switch/strip.png) | state exercised in motion proof; no separate static baseline |
| disabled | studio | dark | [motion](../../../proof/motion/upstream/composer/mode-switch/strip.png) | [motion](../../../proof/motion/native/composer/mode-switch/strip.png) | state exercised in motion proof; no separate static baseline |

## Latest fixes (font weight, color, motion)

- Text area, placeholder, thread line and option labels use `t.WeightRegular`;
  Inter face mapping is verified in `docs/font-parity.md`.
- Blueprint disabled Send now uses the `--dm-dis-hatch` stripe fill.
- Studio menu rows stagger by 30ms; Send press uses the 60ms token.
- Brand icons are neutral shapes for licensing; size and stroke weight match.

## Disabled Send shape (current round)

- Blueprint Send is square (`radius:0`) with a grey `--dm-dis-hatch` stripe
  fill over `--dm-dis-fill`; it is not a lime/accent hatch and not a circle.
  Soft keeps the 32px circle; Studio uses 6px (`--dm-r-card - 16px`).
- Context chips use the neutral `frame` glyph; `folder` is no longer used.
- Placeholder ink width 260px matches an isolated Inter Regular render.

## Visible hatch and text sizes (round 4)

- Blueprint disabled Send draws the 135° hatch on a child overlay so
  `GradientFill(Stripes)` is not hidden by the disabled background;
  `TestBlueprintDisabledSendHatch` asserts at least four dark runs across the
  button. The grey stripe color is `alpha(t.FG, .28)`.
- User bubble text is 13px Regular; `Pricing v4` chip and `Pricing / Desktop`
  attachment label are 12px Regular, chosen from the per-node pixel table.
