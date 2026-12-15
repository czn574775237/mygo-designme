# parallel-agents parity

Upstream: `packages/react/src/components/parallel-agents/{ParallelAgents.tsx,parallel-agents.css}`
at `bydesignme/designme-dev@4af23ba27e97c8df09dd8acde2e8dd5f71e11771`. Shared
tokens: `packages/react/src/designme.css`. Static baselines:
[`reference/upstream/parallel-agents/`](../../../reference/upstream/parallel-agents/)
with [`provenance.json`](../../../reference/upstream/parallel-agents/provenance.json).
Native renders: [`shots/parallel-agents/`](../../../shots/parallel-agents/).

## Size and color evidence (upstream `file:line`)

| Part | Size / geometry | Upstream | Color | Upstream |
| --- | --- | --- | --- | --- |
| Card padding | 16px sides/top, 4px bottom | `parallel-agents.css:9` | `--dm-surface` | `designme.css:17,555` |
| Header | gap 10, pad-bottom 8 | `parallel-agents.css:17` | icon `--dm-fg2`, finished `--dm-ok` | `parallel-agents.css:18-19` |
| Header title | 14px / weight 500 | `parallel-agents.css:20` (root 14px) | `--dm-fg` | `designme.css:16` |
| Time and step count | 12.5px | `parallel-agents.css:21-23` | `--dm-muted`; dot separator | `parallel-agents.css:22-23` |
| Lane row | 34px / 1.2fr / 1fr / auto, gap 12, pad 12×8 | `parallel-agents.css:46` | hover `--dm-row` | `parallel-agents.css:32`, `designme.css:17` |
| Badge | 34×34, radius 11 | `parallel-agents.css:47` | text `--dm-pb/pl/…`, bg `--dm-pb-bg/…` | `parallel-agents.css:47`, `designme.css:36-37,82` |
| Working badge | 34×34 + hairline | `parallel-agents.css:56` | `--dm-surface` + 22% hue | `parallel-agents.css:56` |
| Name | 13.5px / weight 500 | `parallel-agents.css:60` | `--dm-fg` | `designme.css:16` |
| Activity | 12.5px | `parallel-agents.css:61-62` | `--dm-muted`, live `--dm-fg2` | `parallel-agents.css:61-62` |
| Step track | gap 3, height 10 (Blueprint 8), radius tiny | `parallel-agents.css:64-65,104` | unfilled 16% hue on surface | `parallel-agents.css:65` |
| Step fill | scale 0→1 | `parallel-agents.css:66-67` | lane mark `--dm-aln-pb/pl/pm` | `parallel-agents.css:12-14` |
| Status tag | 20px high, pad 0×7, 11.5px/500 (Blueprint 10.5) | `parallel-agents.css:73`, `designme.css:206,501` | `--dm-chip-fill` / `--dm-fg2`, tinted per lane | `designme.css:206-209,220-221` |
| Status spinner | 9×9 | `parallel-agents.css:74` | inherited tag color | `parallel-agents.css:74` |
| Log rows | 12.5px, pad 3px 0, left 54, dot 5px | `parallel-agents.css:76-79` | `--dm-fg2`, time `--dm-muted` | `parallel-agents.css:76-79` |
| Hand-off row | 12.5px / line-height 18, pad 6×8/54 | `parallel-agents.css:82-84` | `--dm-fg2`, names in lane hues | `parallel-agents.css:82-84` |
| Relay line | 2px (Blueprint 1px dashed), left 24 | `parallel-agents.css:37,98,106` | `--dm-line` / `--dm-rail` | `parallel-agents.css:37,98` |
| Studio foot strip | 12.5px / line-height 20, min-height 45 | `parallel-agents.css:154` | `--dm-strip`, `--dm-fg2` | `parallel-agents.css:154`, `designme.css:555,599` |

Soft/light tone values are from `designme.css:36-37`, dark from
`designme.css:82`; the livelier light-mode marks are `parallel-agents.css:12`.
All eight hues are translated verbatim into `lightTones`/`darkTones`.

## Static comparison

| State | Blueprint L/D | Soft L/D | Studio L/D | Native result |
| --- | --- | --- | --- | --- |
| all done | baseline | baseline | baseline | green tags, filled badges, full step tracks; Studio foot |
| working / paused / waiting / queued | motion proof | motion proof | motion proof | spinner/warn/clock/plain tags and matching badge fills |
| hand-off line | motion proof | motion proof | motion proof | "Researcher handed the brief to Designer" with tone-colored names |
| expanded log | motion proof | motion proof | motion proof | 5px lane-colored dot, text and time |
| pause all | motion proof | motion proof | motion proof | Pause all ↔ Resume with play/pause glyph |
| reduced motion | `designme.css:419` | same | same | mygo `MotionReduced` |

## Motion proof

| Scenario | Upstream | Native | Evidence |
| --- | --- | --- | --- |
| badge breathe | 2.4s `--dm-ease-io` (`parallel-agents.css:49-50`) | declared native keyframes | [`upstream`](../../../proof/motion/upstream/parallel-agents/badge-breathe/timing.json) · [`native`](../../../proof/motion/native/parallel-agents/badge-breathe/timing.json) |
| step sheen | 1.6s linear (`parallel-agents.css:68-71`) | gradient + low-motion-safe fill | [`upstream`](../../../proof/motion/upstream/parallel-agents/step-sheen/timing.json) · [`native`](../../../proof/motion/native/parallel-agents/step-sheen/timing.json) |
| relay draw | 800ms `cubic-bezier(.65,0,.35,1)` (`ParallelAgents.tsx:191`) | `ui.Animation` on the lit stroke | [`upstream`](../../../proof/motion/upstream/parallel-agents/relay-draw/timing.json) · [`native`](../../../proof/motion/native/parallel-agents/relay-draw/timing.json) |
| hand-off open/close | `--dm-t-slow` 700/440/560ms (`parallel-agents.css:81`) | `ui.Show` + `s.Enter/Exit` | [`upstream`](../../../proof/motion/upstream/parallel-agents/handoff-fold/timing.json) · [`native`](../../../proof/motion/native/parallel-agents/handoff-fold/timing.json) |
| badge ping | 900ms (`parallel-agents.css:52-53`) | declared native keyframes | [`upstream`](../../../proof/motion/upstream/parallel-agents/badge-ping/timing.json) · [`native`](../../../proof/motion/native/parallel-agents/badge-ping/timing.json) |
| pause / status switch | `--dm-t-fast` and 300–400ms tag/badge color (`parallel-agents.css:47,73`) | `ui.DynamicOn` on status + `ui.Animate` | [`upstream`](../../../proof/motion/upstream/parallel-agents/pause-switch/timing.json) · [`native`](../../../proof/motion/native/parallel-agents/pause-switch/timing.json) |
| log fold / interrupt | hand-off cancels with the component (`ParallelAgents.tsx:164`) | `ui.Show` keyed by expanded set | [`upstream`](../../../proof/motion/upstream/parallel-agents/log-fold/timing.json) · [`native`](../../../proof/motion/native/parallel-agents/log-fold/timing.json) |
| reduced motion | `designme.css:419` | `ui.MotionReduced` | [`upstream`](../../../proof/motion/upstream/parallel-agents/reduced-motion/timing.json) · [`native`](../../../proof/motion/native/parallel-agents/reduced-motion/timing.json) |

## Differences (not hidden)

- The relay line is drawn with native 1–2px boxes, including Blueprint's
  dashed variant, instead of a CSS pseudo-element; it stops 4px short of each
  badge as upstream does.
- Lane icons are neutral local glyphs sized 17px; upstream's search/palette/
  eye icons are licensed icon set artwork. No brand asset is embedded.
- The working badge breathe and hand-off ping are declared in the timing JSON;
  mygo's less-motion setting collapses them rather than replaying an infinite
  CSS keyframe.
- Studio's foot strip places Pause all inline at the right; upstream pins it
  in the strip corner. The text, size and color are the same.
- The static gallery state is the finished run from
  `components/parallel-agents.md:69-73` at 0:21, matching the settled upstream
  preview; the scripted beats themselves are external to the component.

## Font gate (product ruling)

`ui.NewTester` renders the real agents view; `tt.Find` locates each node; the
isolated Inter reference uses the same size/weight/color/text/subpixel origin.
The hard gate is real-vs-isolated at both 190 and 220; WOFF2/TTF outlines
hash identically over 518 glyphs. Sizes/colors stay at upstream values
(`parallel-agents.css:20-23,61`).

| Node | Gate 190 Δink/Δavg | Gate 220 Δink/Δavg | PASS | Raster-only upstream Δink/Δavg |
| --- | --- | --- | --- | --- |
| header title, 14px/500/`--dm-fg` | 0.0% / 0.0% | 0.0% / 0.0% | yes | +10.5% / +19.0% |
| step count, 12.5px/400/`--dm-muted` | 0.0% / 0.0% | 0.0% / 0.0% | yes | +22.6% / +22.6% |
| lane activity, 12.5px/400/`--dm-muted` | 0.0% / 0.0% | 0.0% / 0.0% | yes | +38.8% / +38.8% |

Raw upstream differences are rasterization evidence only, not a pass/fail
criterion. No size, color or weight was tuned. See
[`proof/font/lane3-audit.md`](../../../proof/font/lane3-audit.md) and
[`proof/font/lane3-node-audit.json`](../../../proof/font/lane3-node-audit.json).

## Structure checklist (component-level)

Side-by-side component crops:
[`proof/structure/parallel-agents/`](../../../proof/structure/parallel-agents/)
(six style/theme pairs, upstream left / native right).

| Part | Upstream | Native |
| --- | --- | --- |
| Badge | 34×34, 11px radius; working `--dm-surface` + hue hairline, done tinted fill (`parallel-agents.css:47,56,58`); Blueprint inset hue ring (`:100-102`) | Same box/color states; working badge uses a border hairline instead of an inner box-shadow ring |
| Connector | Relay line 2px at left 24, short 8px cap, stops at last badge (`:37-42`); Blueprint 1px dashed (`:98`); lit stroke is a from→to gradient (`:89`) | Native boxes at left 24/24.5 with the same widths and dash; lit segments use the two lane hues as a gradient, no second line under it |
| Divider | Studio card strip border-top and 45px foot (`:115,154`); lane row has no divider | Same 1px `--dm-line` strip border and foot height |
| Background blocks | Card `--dm-surface` + shadow (`designme.css:162`); status tag tone tint (`:73`); step track 16% hue on surface (`:65`); Studio rail `--dm-rail` (`:175`) | Same tokens and radii; tone tables transcribe `designme.css:36-37,82` |
| Chevron / fold | Lane row toggles an expanded log with no chevron glyph (`ParallelAgents.tsx:116-135`) | Same: `ui.ButtonBase` toggles `ui.Show`; no chevron added |
| Icon vectors | Header `users`/`ok` 14px, lane `search`/`palette`/`eye` 17px, status `check`/`clock` 10px, pause/play `xs` (`ParallelAgents.tsx:212,118,101-107`) | Local neutral SVG, 16-unit viewBox, stroke 1.7 at those sizes; identical silhouettes and semantics |

No brand icon is embedded; the eight lane hues are plain CSS colors from the
upstream token table.

## Solid 2 calibration

Read against Solid 2 `web/src/components/parallel-agents/{ParallelAgents.tsx,parallel-agents.css,Demo.tsx}`.
Where this section conflicts with older notes above, this section wins.

- The root carries `line-height: 1.5`; rows use the upstream grid proportions
  (34px badge, 1.2fr who, 1fr track, 92px status column, 12px gaps, 12×8
  padding) over stable keyed lanes, so colour, status, activity and step
  progress update in place.
- Radii: row/lane `14px * --dm-rk-l` (Soft 23.8, Blueprint 14; Studio 14px),
  badge `11px * --dm-rk-l` (Studio 13px·1.3), track 5px fallback / 4px Studio.
  Badges are 34px; lane icons are 14px (default icon size), not 17px.
- Relay line: Soft 2px at left 24, Blueprint 1px dashed at 24.5, Studio 1.5px
  at 24.25 (`--dm-faint`) with top 46 and 12px cap. A delivered hand-off hides
  the grey under its stretch and draws one from→to gradient stroke (Blueprint:
  solid `--dm-to`) from badge to badge; incoming/outgoing caps are hidden when
  lit.
- Studio panel is a card with a 61px `--dm-strip` foot strip (`--dm-strip-y`
  16px), top `--dm-line` border, content 16px in, rows inset 8px with 16/16
  header padding. Footer summary includes `· N hand-off(s)` from the lit
  stretches; finished icon is the 12px check at mix(ok-mark 85%, ok).
- Status tags: 20px height, 0 7px padding, 5px gap, 11.5/500; Blueprint 19px,
  uppercase 10.5/500 with 0.03em tracking; done `--dm-ok-bg`/`--dm-ok`;
  working lane tint; paused warn; queued/waiting use `--dm-hover` outside
  Studio and `--dm-chip` in Studio. Tags enter with upstream's 6px rise/blur
  when status changes.
- Motion: hand-off opens its line, waits 500ms, draws its lit stroke over
  800ms with `cubic-bezier(.65,0,.35,1)`, appends to the lit stretches and
  rings the receiving badge (900ms) for 950ms — all skipped/shortened under
  reduced motion. Step fills transition with `scaleX` (250ms linear; 600ms
  landing without explicit progress) using transform origin left; working
  badges breathe with a 2.4s 4px ring; pull-down logs use `Collapse` height +
  opacity with row entrance.

Remaining gaps: the activity shimmer (`dm-shim`) on working lanes, the 1.6s
step sheen sweep (working parts show a static fill/progress), Blueprint's
1.1s working-badge border blink, hover glide and hover-white tag in Studio,
and the local neutral lane glyphs. Residual static mismatch is 0.48–0.64%
Soft/Blueprint dark/light (studio ~0.81–0.98%).
