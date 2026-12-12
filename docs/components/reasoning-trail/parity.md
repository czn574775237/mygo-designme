# reasoning-trail parity

Upstream: `packages/react/src/components/reasoning-trail/{ReasoningTrail.tsx,reasoning-trail.css}`
at `bydesignme/designme-dev@4af23ba27e97c8df09dd8acde2e8dd5f71e11771`. Shared
tokens: `packages/react/src/designme.css`. Static baselines:
[`reference/upstream/reasoning-trail/`](../../../reference/upstream/reasoning-trail/)
with [`provenance.json`](../../../reference/upstream/reasoning-trail/provenance.json).
Native offscreen renders: [`shots/reasoning-trail/`](../../../shots/reasoning-trail/).

## Size and color evidence (upstream `file:line`)

Sizes and colors are transcribed; pixel measurement only chooses the weight
at the same size/color.

| Part | Size / geometry | Upstream | Color | Upstream |
| --- | --- | --- | --- | --- |
| Trail padding | 6px | `reasoning-trail.css:3` | — | — |
| Header | 13.5px, gap 10, pad 10×12, radius 12 | `reasoning-trail.css:4` | `--dm-fg` (title), hover `--dm-row` | `reasoning-trail.css:4-5`, `designme.css:16-17` |
| Header mark | 14px | `reasoning-trail.css:8` | `--dm-fg2`; Studio `--dm-fg` | `reasoning-trail.css:8,35` |
| Chevron | 14×14, rotate −90 closed | `reasoning-trail.css:9-10` | `--dm-muted` | `reasoning-trail.css:9` |
| Body | pad 4×12 10 | `reasoning-trail.css:11` | — | — |
| Step row | 13.5px, gap 10, pad 6px 0 6 24 | `reasoning-trail.css:12` | `--dm-fg2`; now `--dm-fg` | `reasoning-trail.css:12,16` |
| Step mark column | 16×16 at left 0, top 7 | `reasoning-trail.css:13` | `--dm-muted` | `reasoning-trail.css:13` |
| Rail | 1px at left 7.5, top 25 | `reasoning-trail.css:14` | `--dm-rail` | `reasoning-trail.css:14`, `designme.css:16` |
| Detail | 12px, margin-top 1 | `reasoning-trail.css:15` | `--dm-muted` | `reasoning-trail.css:15` |
| Edit block | mono 12px, pad 8×10, line-height 1.65 | `reasoning-trail.css:17` | `--dm-add` / `--dm-del` | `reasoning-trail.css:18`, `designme.css:35` |
| Source chips | gap 6 | `reasoning-trail.css:19` | `--dm-chip`, `--dm-fg2` | `designme.css:17,220` |
| Studio card | radius `--dm-r-card`, 16px inset | `reasoning-trail.css:28` | `--dm-surface`, `--dm-shadow` | `designme.css:555,557` |
| Studio header | 13.5px, gap 12, pad 0×23/16, min-height 44 | `reasoning-trail.css:31` | title 500 `--dm-fg`, time `--dm-muted` | `reasoning-trail.css:36-38` |
| Studio body | pad 10×16, top hairline | `reasoning-trail.css:44` | `--dm-line` | `designme.css:556` |
| Studio step row | 13.5px, line-height 20, pad-left 28 | `reasoning-trail.css:46` | `--dm-fg2` | `reasoning-trail.css:46` |
| Studio marks | 16px disc, tick 10px stroke 3.2 | `reasoning-trail.css:57-61` | done `--dm-ok-mark` on `--dm-surface`, queued `--dm-line-strong` | `reasoning-trail.css:58-60`, `designme.css:26` |
| Studio rail | 1.5px, left 24.25, top 28 | `reasoning-trail.css:50,168-170` | `--dm-line`, filled `--dm-line-strong` | `reasoning-trail.css:52-53` |
| Studio foot | 12.5px, min-height 45, pad 0×16 | `reasoning-trail.css:78` | `--dm-strip`, `--dm-fg2`, summary `--dm-muted` | `reasoning-trail.css:78-81`, `designme.css:555,599` |
| Empty view | 13.5px | `ReasoningTrail.tsx:163-170` | `--dm-muted` | `designme.css:16` |

Soft/light and Studio/light colors resolve from `designme.css:16-17` and
`designme.css:555-556`; dark from `designme.css:75-76` and `designme.css:599-600`.

## Static comparison

| View / state | Blueprint L/D | Soft L/D | Studio L/D | Native result |
| --- | --- | --- | --- | --- |
| plan, all done | baseline | baseline | baseline | green ticks, details, hairline rail; Studio card and foot |
| plan, now/next | motion proof | motion proof | motion proof | spinner + "Working", faint dot + "Next"; Studio ring and rail fill |
| notes | motion proof | motion proof | motion proof | dot + note rows |
| sources | motion proof | motion proof | motion proof | wrapped chips with neutral kind icons |
| edits | motion proof | motion proof | motion proof | mono diff, struck removed lines in `--dm-del`, added in `--dm-add` |
| folded | motion proof | motion proof | motion proof | only the header remains |
| reduced motion | `reasoning-trail.css:82` | same | same | mygo `MotionReduced` |

## Motion proof

| Scenario | Upstream | Native | Evidence |
| --- | --- | --- | --- |
| header fold / chevron | `--dm-t` 450/300/340ms, chevron 400ms (`reasoning-trail.css:9,70-71`) | `ui.Show` + `s.Enter/Exit`, `motion.Ease(t)` | [`upstream`](../../../proof/motion/upstream/reasoning-trail/header-fold/timing.json) · [`native`](../../../proof/motion/native/reasoning-trail/header-fold/timing.json) |
| row entrance | 50ms stagger, 420ms fade (`ReasoningTrail.tsx:158`) | `ui.Animate` delay `i×50ms` | [`upstream`](../../../proof/motion/upstream/reasoning-trail/row-entrance/timing.json) · [`native`](../../../proof/motion/native/reasoning-trail/row-entrance/timing.json) |
| step done: tick + rail | 340/300/440ms with 140/200/500ms delays (`reasoning-trail.css:68-71`) | static settled state plus native enter timing | [`upstream`](../../../proof/motion/upstream/reasoning-trail/step-done/timing.json) · [`native`](../../../proof/motion/native/reasoning-trail/step-done/timing.json) |
| view switch | body height 450/300/340ms (`ReasoningTrail.tsx:131-134`) | `ui.DynamicOn` rebuild + entrance | [`upstream`](../../../proof/motion/upstream/reasoning-trail/view-switch/timing.json) · [`native`](../../../proof/motion/native/reasoning-trail/view-switch/timing.json) |
| reflow glide | `--dm-t-glide` 260ms (`ReasoningTrail.tsx:146`) | rows keyed by `ui.For` | [`upstream`](../../../proof/motion/upstream/reasoning-trail/reflow/timing.json) · [`native`](../../../proof/motion/native/reasoning-trail/reflow/timing.json) |
| interrupt / redirect | a new view cancels the running height animation (`ReasoningTrail.tsx:127`) | `ui.DynamicOn` drops the old body | [`upstream`](../../../proof/motion/upstream/reasoning-trail/interrupt/timing.json) · [`native`](../../../proof/motion/native/reasoning-trail/interrupt/timing.json) |
| reduced motion | `reasoning-trail.css:82` | `ui.MotionReduced` | [`upstream`](../../../proof/motion/upstream/reasoning-trail/reduced-motion/timing.json) · [`native`](../../../proof/motion/native/reasoning-trail/reduced-motion/timing.json) |

## Differences (not hidden)

- The Studio "now" mark uses mygo's `ui.Spinner` inside the 16px column rather
  than a CSS border ring with a rotating top edge; its size, color and 0.9s
  rotation match, but the spoke geometry differs.
- Source chips use a neutral file/frame/web glyph in place of upstream's
  Figma/TS icons; no brand artwork is embedded (MIT code, brand marks are
  third-party). Chip size (30px), font (13px) and color are unchanged.
- Studio's rail fill is a static settled color in the 1440×900 shots; the
  440ms draw-down is declared in the motion timing, not sampled as 60fps
  video here.
- `useScript`'s live beat schedule is external to the component; the gallery
  demo uses its settled `END` state from `components/reasoning-trail.md:86`.

## Font weight audit (E0 real-node method)

`ui.NewTester` renders the real trail; `tt.Find` locates each node. Core-ink
190/255 compares ink/mean-stroke with the upstream crop, strict 220/255
against isolated Inter proves face identity, and WOFF2/TTF outlines hash
identically. Sizes/colors are unchanged from upstream
(`reasoning-trail.css:4,15`):

| Node | Upstream ink/avg | Native ink/avg | Δink/Δavg | ≤15% | Same face at 220 |
| --- | --- | --- | --- | --- | --- |
| header title, 13.5px/400/`--dm-fg` | 401 / 40.10 | 409 / 37.18 | +2.0% / −7.3% | **yes** | yes |
| step detail, 12px/400/`--dm-muted` | 149 / 16.56 | 176 / 19.56 | +18.1% / +18.1% | no | yes |

The step detail exceeds the gate but matches isolated Inter 400 at 220; the
outlines are identical, so this is rasterization, not weight. No size, color
or weight was tuned. See
[`proof/font/lane3-audit.md`](../../../proof/font/lane3-audit.md) and
[`proof/font/lane3-node-audit.json`](../../../proof/font/lane3-node-audit.json).
