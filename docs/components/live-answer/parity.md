# live-answer parity

Upstream: `packages/react/src/components/live-answer/{LiveAnswer.tsx,live-answer.css}`
at `bydesignme/designme-dev@4af23ba27e97c8df09dd8acde2e8dd5f71e11771`. Shared
tokens: `packages/react/src/designme.css`. Static baselines:
[`reference/upstream/live-answer/`](../../../reference/upstream/live-answer/)
with per-component [`provenance.json`](../../../reference/upstream/live-answer/provenance.json).
Native offscreen renders: [`shots/live-answer/`](../../../shots/live-answer/).
Both sets are 1440×900, stage only, site chrome and demo switcher hidden.

## Size and color evidence (upstream `file:line`)

Font sizes and colors are transcribed, never tuned to pixel metrics. The
pixel audit below is only used to choose a font weight at the same size and
color.

| Part | Size / geometry | Upstream | Color | Upstream |
| --- | --- | --- | --- | --- |
| Question bubble | 14px / 1.45, pad 9×13, max 85% | `designme.css:280` | `--dm-hover` | `designme.css:17` |
| Blueprint bubble | same | `designme.css:280` | `--dm-chip` + hairline | `designme.css:507` |
| Thinking line | 13.5px | `live-answer.css:18` | `--dm-muted`; mark `--dm-fg2` | `live-answer.css:18`, `LiveAnswer.tsx:112` |
| Thoughts toggle | 13.5px, gap 6, pad 2×8 | `live-answer.css:19` | hover `--dm-fg2` / `--dm-row` | `live-answer.css:20` |
| Thought list | 13px, pad-left 12, rail 50% | `live-answer.css:23` | `--dm-muted`, `--dm-rail` | `live-answer.css:23`, `designme.css:16` |
| Answer paragraph | 14px / 1.65 | `live-answer.css:24` | `--dm-fg` | `designme.css:16` |
| Citation chip | 17px min-w × 17px, pad 0×4, margin 0×2, radius 5 | `live-answer.css:27` | 10.5px/500 `--dm-fg2` on `--dm-hover`; picked `--dm-accent-fg` on `--dm-accent-bg` | `live-answer.css:27-29` |
| Source badge | 18×18, radius 5, 9.5px/500 | `live-answer.css:44` | white on avatar fill | `live-answer.css:44`, `designme.css:43` |
| Source button | 12.5px, 28px high, pad 0×9/6 | `live-answer.css:35` | `--dm-fg2` | `live-answer.css:35` |
| Action buttons | 28×28, gap 2, margin-left −10 | `live-answer.css:49-50` | inherited `--dm-fg2` | `designme.css:206` area |
| Source row | 13px, pad 7×8, gap 10 | `live-answer.css:53` | `--dm-fg` | `live-answer.css:53` |
| Row number | 17×17, 10.5px/500 | `live-answer.css:56` | `--dm-fg2` on `--dm-hover` | `live-answer.css:56` |
| Row detail | 12px | `live-answer.css:59` | `--dm-muted` | `live-answer.css:59` |
| Follow-up | 13px, pad 6×12/10 | `live-answer.css:63` | `--dm-fg2` on `--dm-surface` | `live-answer.css:63` |
| Studio badges | 18×18 | `live-answer.css:68` | `--dm-fg2` on `--dm-chip` + `--dm-hair` | `live-answer.css:68` |

Resolving `designme.css:16-17` gives Soft/light `--dm-fg #171717`,
`--dm-fg2 #525252`, `--dm-muted #6a6a6a`, `--dm-hover #ebebeb`; these are the
exact values in `tokens.Resolve`. Dark values come from `designme.css:75-76`.

## Static comparison

| State | Blueprint L/D | Soft L/D | Studio L/D | Native result |
| --- | --- | --- | --- | --- |
| done, first turn | baseline | baseline | baseline | question bubble, `3 steps · 2s`, cited paragraph, 3 source badges and follow-ups |
| answering | motion proof | motion proof | motion proof | words enter one by one, no actions or sources yet |
| thinking | motion proof | motion proof | motion proof | four-dot mark and shimmering Thinking |
| waiting | motion proof | motion proof | motion proof | empty turn |
| citation hover/pin | motion proof | motion proof | motion proof | chip and matching source row share `--dm-accent-bg` / `--dm-accent-fg` |
| sources expanded | motion proof | motion proof | motion proof | number chip, title, detail and external glyph |
| rating/copy | motion proof | motion proof | motion proof | pressed state and copy→check icon swap |
| reduced motion | `designme.css:419` | same | same | mygo's `ui.MotionReduced` collapses the same entrances |

## Motion proof

| Scenario | Upstream | Native | Evidence |
| --- | --- | --- | --- |
| word entrance | `.dm-w` 500ms `--dm-ease`, 3px blur (`live-answer.css:25-26`) | `s.Enter(Opacity 0, Blur 3, Y 2)`, 500ms `motion.Ease(t)` | [`timing.json`](../../../proof/motion/upstream/live-answer/word-entrance/timing.json) · [native](../../../proof/motion/native/live-answer/word-entrance/timing.json) |
| follow-up stagger | 90ms per row (`live-answer.html:1209`) | `ui.Animation.Delay = 90ms × i` | [`timing.json`](../../../proof/motion/upstream/live-answer/follow-up-stagger/timing.json) · [native](../../../proof/motion/native/live-answer/follow-up-stagger/timing.json) |
| shimmer | 2200ms linear (`designme.css:304-305`) | `ui.Keyframes` + `LivePose(X)` 2200ms linear | [`timing.json`](../../../proof/motion/upstream/live-answer/shimmer/timing.json) · [native](../../../proof/motion/native/live-answer/shimmer/timing.json) |
| hover/press | `--dm-t-fast` (`designme.css:71`), press `.mx-press` | `ui.Animate(motion.Transition(t,"fast",…))` + `s.Pressed` | [`timing.json`](../../../proof/motion/upstream/live-answer/hover-press/timing.json) · [native](../../../proof/motion/native/live-answer/hover-press/timing.json) |
| sources open/close | fold `--dm-t` (`designme.css:325-331`) | `ui.Show` + `s.Enter/Exit` | [`timing.json`](../../../proof/motion/upstream/live-answer/sources-fold/timing.json) · [native](../../../proof/motion/native/live-answer/sources-fold/timing.json) |
| interrupt/redirect | a pin is replaced by the next click (`LiveAnswer.tsx:100`) | shared `pickState.pin` signal | [`timing.json`](../../../proof/motion/upstream/live-answer/pin-redirect/timing.json) · [native](../../../proof/motion/native/live-answer/pin-redirect/timing.json) |
| reduced motion | `designme.css:419` | `ui.Context.SetMotion(MotionReduced)` | [`timing.json`](../../../proof/motion/upstream/live-answer/reduced-motion/timing.json) · [native](../../../proof/motion/native/live-answer/reduced-motion/timing.json) |

Timing JSON declares the CSS token and its native mapping. Where a browser
animation was sampled at 60Hz, `samples.json` records rAF computed-style
readings; screencast frame rates here are 18–52fps and are not used as 60fps
evidence.

## Calibration pass (Solid 2, beta.13)

- The turn now keeps upstream's `.dm-lva-a` (14px gap) and `.dm-lva-turn`
  (12px gap) hierarchy, including the zero-height closed Fold placeholders
  between the thoughts toggle and the answer and between actions and
  follow-ups, so the settled vertical rhythm matches upstream.
- Chevron glyphs are 12px (upstream `size="xs"`), thoughts/source folds use
  the style's base duration, and the word column gap is 3.3px.
- Mismatch against `/tmp/ref-all` (threshold 16): blue/dark 2.75→2.56,
  blue/light 1.66→1.41, soft/dark 3.13→1.37, soft/light 1.83→1.11,
  studio/dark 1.85→1.40, studio/light 1.57→1.02. Blueprint and Studio
  reference frames capture the answer before actions/sources/follow-ups
  appear, so their residual mismatch is a reference timing difference; the
  settled Solid 2 demo state is the one rendered.

## Differences (not hidden)

- Word spacing uses the native layout's 3.3px column gap between word boxes
  instead of the browser's trailing space inside each word; this keeps the
  same line breaks and right edges as upstream at 440px (3.0–3.6 px wrapped
  one word differently in the 440px stage).
- Visual tooltips (`Tip`) are not drawn; every icon-only button has upstream's
  `aria-label`, and citation/source labels carry the same tip text as an
  accessibility label.
- Blueprint's picked citation uses `--dm-accent-bg`; upstream additionally
  swaps to `--dm-bp-pick` outside Soft/Studio (`live-answer.css:31`). The tint
  differs slightly, the size and weight do not.
- The copy feedback is a plain 1600ms timer, not upstream's `useCopied` hook;
  the visual result (copy→check) is the same.
- Brand avatar colors are transcribed from `designme.css:43` (plain CSS hex,
  no artwork); marks F/N/S are letters, not Figma/Notion logos.

## Font gate (product ruling)

Sizes/colors stay at upstream values: toggle 13.5px/400/`--dm-muted`
(`live-answer.css:18`), citation chip 10.5px/500/`--dm-fg2`
(`live-answer.css:27`). `ui.NewTester` renders the real component, `tt.Find`
locates each node, and the isolated Inter reference uses the same
size/weight/color/text/subpixel origin. The hard gate is real-vs-isolated at
both 190 and 220; WOFF2/TTF outlines hash identically over 518 glyphs.

| Node | Gate 190 Δink/Δavg | Gate 220 Δink/Δavg | PASS | Raster-only upstream Δink/Δavg |
| --- | --- | --- | --- | --- |
| thoughts toggle | +1.6% / +1.6% | +3.4% / +3.4% | yes | +27.0% / +37.6% |
| citation chip `1` | 0.0% / 0.0% | +5.9% / +5.9% | yes | −33.3% / −33.3% |

Raw upstream differences are rasterization evidence only, not a pass/fail
criterion. No size, color or weight was tuned. Method and exact counts:
[`proof/font/lane3-audit.md`](../../../proof/font/lane3-audit.md) and
[`proof/font/lane3-node-audit.json`](../../../proof/font/lane3-node-audit.json).

## Structure checklist (component-level)

Side-by-side component crops:
[`proof/structure/live-answer/`](../../../proof/structure/live-answer/)
(six style/theme pairs, upstream left / native right).

| Part | Upstream | Native |
| --- | --- | --- |
| Badge | Source avatar 18×18, 5px radius, 9.5px/500 white letter on the avatar fill; Studio uses `--dm-chip` + `--dm-hair` (`live-answer.css:44,68`) | Same size/type/color tokens; marks are letters on CSS fills, no Figma/Notion artwork |
| Citation chip | 17px min width × 17px height, 2px side margin, 5px radius, 10.5px/500 (`live-answer.css:27`) | Same box; picked/hover tint from `--dm-accent-bg` / `--dm-accent-fg` |
| Divider | Thoughts list 1px left border at 50% `--dm-rail` (`live-answer.css:23`); follow-up pills have 50% `--dm-line` inset hairline (`:63`) | Same 1px borders and tokens, padding 12 / 10×12 |
| Background blocks | Question bubble `--dm-hover`, Blueprint `--dm-chip` + hairline (`designme.css:280,507`); hover rows `--dm-row` (`live-answer.css:20,35,53`); Studio source badges `--dm-chip` (`:68`) | Same surfaces and radii; word boxes use a 4px column gap for spacing (see differences above) |
| Chevron / fold | Thoughts toggle rotates 180° when expanded (`live-answer.css:22`); sources chevron 350ms rotate (`:38-39`); both fold on a grid transition (`designme.css:325-331`) | Same rotations via `s.Rotate(180)` and `ui.Show` enter/exit with the style's `--dm-t` |
| Icon vectors | `copy`, `up-thumb`, `down-thumb`, `refresh`, `chev-r`, `external` at 14px, 16-unit viewBox, ~1.7 stroke (`LiveAnswer.tsx:147-155,179`); source chip has no icon | Locally drawn neutral SVG at 14px, 16-unit viewBox, stroke 1.7; same silhouettes and semantics, no brand icon replaced |

All icons are generic actions; the only upstream brand-adjacent marks are the
avatar initials, which are plain letters, so no neutral substitution is needed.
