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
- Soft/Blueprint rails stay grey `--dm-rail` and their done ticks are a weak
  grey `--dm-muted` check in the mark column (`reasoning-trail.css:11`);
  Studio keeps its green `--dm-ok-mark` disc and `--dm-line-strong` rail fill
  (`reasoning-trail.css:52-53,60`). Geometry and rounding are unchanged; no
  green is applied to Soft/Blueprint marks or rails.
- Soft/Blueprint row pitch is now 51px, matching upstream; the 1px rail
  spans y+25 to the next row's y−6, i.e. 32px of `--dm-rail` grey between
  checks in both light and dark. Pixel coordinates are in
  [`proof/structure/reasoning-trail/rail-pixels.md`](../../../proof/structure/reasoning-trail/rail-pixels.md).

## Font gate (product ruling)

`ui.NewTester` renders the real trail; `tt.Find` locates each node; the
isolated Inter reference uses the same size/weight/color/text/subpixel origin.
The hard gate is real-vs-isolated at both 190 and 220; WOFF2/TTF outlines
hash identically over 518 glyphs. Sizes/colors stay at upstream values
(`reasoning-trail.css:4,15`).

| Node | Gate 190 Δink/Δavg | Gate 220 Δink/Δavg | PASS | Raster-only upstream Δink/Δavg |
| --- | --- | --- | --- | --- |
| header title, 13.5px/400/`--dm-fg` | −9.3% / −9.3% | −1.0% / −1.0% | yes | +2.0% / −7.3% |
| step detail, 12px/400/`--dm-muted` | +5.4% / +5.4% | +5.4% / +5.4% | yes | +18.1% / +18.1% |

Raw upstream differences are rasterization evidence only, not a pass/fail
criterion. No size, color or weight was tuned. See
[`proof/font/lane3-audit.md`](../../../proof/font/lane3-audit.md) and
[`proof/font/lane3-node-audit.json`](../../../proof/font/lane3-node-audit.json).

## Structure checklist (component-level)

Side-by-side component crops:
[`proof/structure/reasoning-trail/`](../../../proof/structure/reasoning-trail/)
(six style/theme pairs, upstream left / native right).

| Part | Upstream | Native |
| --- | --- | --- |
| Step badge | Studio: 16px disc, done `--dm-ok-mark` green, now 1.5px ring, next 1px hairline (`reasoning-trail.css:57-60`); Soft/Blueprint: weak grey check in the mark column (`:11`) | Studio disc with the same token colors and a 10px upstream-shaped tick; Soft/Blueprint use a 14px `--dm-muted` check; the Studio "now" mark uses `ui.Spinner` (spoke geometry differs) |
| Connector | 1px `--dm-rail` at left 7.5, top 25, bottom −6; Studio 1.5px `--dm-line` at top 28, bottom −4, 1px rounding; Studio done fill `--dm-line-strong` (`:14,50-53,168-170`); Blueprint dash (`designme.css:98`) | Same geometry/width/rounding and colors; Soft/Blueprint rail remains `--dm-rail` even for done steps, Studio's crossed segment uses `--dm-line-strong`, Blueprint base is a striped dash |
| Divider | Studio body top hairline `--dm-line` (`:44`); foot strip border-top (`:78`) | 1px borders with the same tokens |
| Background blocks | Studio card `--dm-surface` + `--dm-shadow` + `--dm-r-card` (`:28`); foot `--dm-strip` (`designme.css:555,599`); edit block `--dm-chip` (`:17`) | Same surfaces/radii/shadow via `t.CardStyle()` and local strip color |
| Chevron / fold | 14px `chev-d`, rotate −90 when closed (`:9-10`); Studio 14px disc with 7px hover halo and no header hover (`:39-40`) | Same size/rotation; Studio hover fills the chevron disc |
| Icon vectors | Think 14px with four 3.4px dots in a 2×2 grid at ±3.6px from centre (`designme.css:290-292`, `motion.tsx:10`); Soft check 14px (`:11`); Studio tick 10px with 24-unit viewBox and stroke 3.2 (`:61`); edit `xs` (`:17`) | Four native 3.4px circular boxes at left/top 1.7 and 8.9 inside 14px, turning 180° over 1.6s while running; Soft check 14px in `--dm-muted`, Studio `Tick()` 24-unit stroke 3.2 at 10px; edit 16-unit stroke 1.7 at 12px; no brand marks |

Only generic glyphs are used; any brand-shaped source icon is replaced by a
neutral frame/file/web glyph at the upstream size and weight.

## Solid 2 calibration

Read against Solid 2 `web/src/components/reasoning-trail/{ReasoningTrail.tsx,reasoning-trail.css,Demo.tsx}`.
Where this section conflicts with older notes above, this section wins.

- The trail is bare by default: `padding: 6px 0` (no horizontal padding), which
  matches the 440px stage and fixes the earlier +7px horizontal offset.
  `Props.Panel` opts into the Soft/Blueprint card (`padding: 6px` + surface,
  radius, shadow); Studio always renders its card.
- Studio header `min-height` and foot `min-height` use `--dm-strip-y: 16px`
  (60px header, 61px foot); the foot strip is `--dm-strip` over the full card
  width, with a top hairline and rounded card bottom. Body hairline is on top.
- Soft and Blueprint done steps are a 12px `--dm-ok` check in the 16px mark
  column (not grey); next is a 6px `--dm-faint` dot; now is the 6px pulsing
  `--dm-muted` dot. Studio keeps its 16px green disc with the 10px/3.2 tick,
  hairline next ring and turning now ring; the rail is 1px at left 7.5 with
  Studio `--dm-line`/`--dm-line-strong`.
- Row padding is 6px vertical, 24px left (Studio 28px, line-height 20/18),
  matching upstream's 51px pitch. Detail is a block under the label with 1px
  margin outside Studio.
- Source chips use the upstream `.dm-fchip` geometry: 26px high, 0 10px 0 8px
  padding, 12.5px text, surface fill and half-line inset ring, pill radius.
  Brand glyphs remain neutral local marks.
- Edits use the upstream structure: `.dm-rtr-li` row then `.dm-rtr-edit`
  block (10px*`--dm-rk` radius non-Studio, `--dm-r-box` Studio, padding 8×10
  or 8×12, last margin 6px).
- Motion: header fold uses `Collapse` height + opacity over `--dm-t`; rows enter
  with upstream's `dm-enter` (6px rise, 4px blur outside Blueprint, 50ms
  stagger); Studio's rail fill scales from the top over 440ms with 200ms delay
  and finished discs settle from scale .5. Switching views replays row
  entrances.

Remaining gaps: the measured body-height animation between views on switch
(Solid2 animates height from the previous body height), the Studio
`dm-just`/`dm-next-in` ring delay choreography, the exact CSS ring spinner
geometry (`ui.Spinner` spokes differ), live `reading` chip shimmer, and brand
Figma/TS source icons (neutral glyphs used). Residual static mismatch is
0.49–0.51% Soft/Blueprint and 0.83–0.87% Studio.
