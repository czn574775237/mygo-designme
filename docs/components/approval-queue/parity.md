# approval-queue parity

Upstream: `packages/react/src/components/approval-queue/{ApprovalQueue.tsx,approval-queue.css}`
at `bydesignme/designme-dev@4af23ba27e97c8df09dd8acde2e8dd5f71e11771`.
Baselines: [`reference/upstream/approval-queue/`](../../../reference/upstream/approval-queue/),
per-component [`provenance.json`](../../../reference/upstream/approval-queue/provenance.json).
Native frames: [`shots/approval-queue/`](../../../shots/approval-queue/).
Both sets are 1440×900 stage-only captures; upstream is a local static serve of
the pinned commit in Playwright, native is `ui.Render` with `GalleryDemo`.
The upstream demo's story is frozen at its initial, settled state so both
sides show the same START rows and clock values.

## Type: size / weight / colour — every value from upstream CSS

No size or colour below was tuned to a pixel metric. All text nodes set
`tokens.Font(t, weight)` (`s.Font(t.Sans)` + explicit `s.FontWeight`) so no
node inherits MyGo's system font.

| Text | Size | Weight | Colour | Source |
| --- | --- | --- | --- | --- |
| `Inbox` title | 14px | 500 | `--dm-fg` | `approval-queue.css:13` |
| Group name / count | 12px (Studio 11.5px) | 400 | `--dm-muted` | `approval-queue.css:15`, `:38` |
| Run title | 13px | 500 | `--dm-fg` | `approval-queue.css:18`, `:25` |
| Run detail | 12px | 400 | `--dm-muted`; `--dm-bad` when failed | `approval-queue.css:26`, `:27` |
| Agent first letter | 11px | 500 | avatar ink | `approval-queue.css:23`, `designme.css:43-44` |
| Clock / ended / buttons | 12.5px | 400 (buttons 500) | `--dm-fg2` | `approval-queue.css:28` |
| Done tick | — | — | `--dm-ok`; Studio `--dm-ok-mark` | `approval-queue.css:30`, `:39` |

Token colours resolve from `designme.css:34` (light) / `:81` (dark) and the
per-style overrides; the avatar colours and their ink are copied from
`designme.css:43-44`. `internal/lane1tokens.AvatarInk` holds those four values.

## Static comparison

| State | Blueprint L/D | Soft L/D | Studio L/D | Native result |
| --- | --- | --- | --- | --- |
| needs / Approve | reference images | reference images | reference images | filled pill; Studio uses ink primary |
| failed / Retry | reference images | reference images | reference images | red detail, white Retry; Studio uses its secondary pill |
| running / clock | reference images | reference images | reference images | 11px spinner, `m:ss`, 1s tick |
| done / tick | reference images | reference images | reference images | green tick, ended label; Studio vivid mark |
| empty groups | hidden | hidden | hidden | hidden |
| panel | square, hairline | rounded soft shadow | rounded card | `t.CardStyle()` per style |
| disabled button | hatch upstream | opacity | opacity | documented difference below |

## Interaction copy

`Needs you`, `Running`, `Done`, `Inbox`, `Approve`, `Retry`, `Waiting for your
approval`, `Failed: rate limited by Figma`, `Publish the pricing page`,
`Export tokens to CSS`, `Rework the plan cards`, `Compare 3 competitor pages`,
`Rewrite plan descriptions`, `Audit pricing contrast`, `12m ago`, `25m ago`,
`1:42`, `0:38` — all transcribed from `components/approval-queue.md`'s MIT
licensed demo example. Buttons are labelled `Approve <title>` / `Retry <title>`
for assistive technology.

## Motion proof

| Scenario | Upstream | Native |
| --- | --- | --- |
| hover/press | [`video`](../../../proof/motion/upstream/approval-queue/hover-press/video.mp4) · [`strip`](../../../proof/motion/upstream/approval-queue/hover-press/strip.png) · [`timing`](../../../proof/motion/upstream/approval-queue/hover-press/timing.json) | [`video`](../../../proof/motion/native/approval-queue/hover-press/video.mp4) · [`strip`](../../../proof/motion/native/approval-queue/hover-press/strip.png) · [`timing`](../../../proof/motion/native/approval-queue/hover-press/timing.json) |
| focus | [upstream](../../../proof/motion/upstream/approval-queue/focus/) | [native](../../../proof/motion/native/approval-queue/focus/) |
| enter/exit | [upstream](../../../proof/motion/upstream/approval-queue/enter-exit/) | [native](../../../proof/motion/native/approval-queue/enter-exit/) |
| group move | [upstream](../../../proof/motion/upstream/approval-queue/group-move/) | [native](../../../proof/motion/native/approval-queue/group-move/) |
| state loop | [upstream](../../../proof/motion/upstream/approval-queue/state-loop/) | [native](../../../proof/motion/native/approval-queue/state-loop/) |
| interrupt | [upstream](../../../proof/motion/upstream/approval-queue/interrupt/) | [native](../../../proof/motion/native/approval-queue/interrupt/) |
| reduced / no preference | [upstream](../../../proof/motion/upstream/approval-queue/reduced-no-preference/) | [native](../../../proof/motion/native/approval-queue/reduced-no-preference/) |
| reduced / reduce | [upstream](../../../proof/motion/upstream/approval-queue/reduced-reduce/) | [native](../../../proof/motion/native/approval-queue/reduced-reduce/) |

Upstream group move: 260ms fade for a new row, 420ms `translateY` ease with
`--dm-ease` for a moved row, 440ms raised fill for the row that changes group,
and a 0.55s panel grow. Native: `ui.Transition` colours plus `s.Enter` opacity,
panel height easing with `motion.Animation(t, "base")`; the 420ms/440ms
translate and raised fill are documented, not silently dropped. Upstream stage
frames are ~12fps screencasts; duration/easing come from 60Hz rAF
computed-style samples in `timing.json`.

## State × style × theme matrix

Each cell links the settled baseline and native frame. Clocks and every state
are exercised in the motion proofs.

| State | Blueprint L/D | Soft L/D | Studio L/D |
| --- | --- | --- | --- |
| needs | [up](../../../reference/upstream/approval-queue/blueprint-light.png)/[na](../../../shots/approval-queue/blueprint-light.png) | [up](../../../reference/upstream/approval-queue/soft-light.png)/[na](../../../shots/approval-queue/soft-light.png) | [up](../../../reference/upstream/approval-queue/studio-light.png)/[na](../../../shots/approval-queue/studio-light.png) |
| running | [motion](../../../proof/motion/native/approval-queue/state-loop/) | [motion](../../../proof/motion/native/approval-queue/state-loop/) | [motion](../../../proof/motion/native/approval-queue/state-loop/) |
| done | [motion](../../../proof/motion/native/approval-queue/group-move/) | [motion](../../../proof/motion/native/approval-queue/group-move/) | [motion](../../../proof/motion/native/approval-queue/group-move/) |
| failed / Retry | [motion](../../../proof/motion/native/approval-queue/interrupt/) | [motion](../../../proof/motion/native/approval-queue/interrupt/) | [motion](../../../proof/motion/native/approval-queue/interrupt/) |

The same three styles × light/dark are captured for every state in
`reference/upstream/approval-queue/` and `shots/approval-queue/`; the six
settled frames above are the static baseline for the needs/running/done mixed
demo state.

## Differences (not hidden)

- Upstream's per-row glide to a new group is measured after layout with
  `element.animate`; native rows use reactive enter/exit and height easing.
  Both are recorded in the motion proof; the 420ms translate and 440ms
  raised fill are not reproduced as a physical lift.
- Upstream's disabled primary uses `--dm-dis-hatch`; this component has no
  disabled row (no `disabled` prop upstream), so no hatch is drawn here.
- The upstream mail glyph is a locally drawn envelope (`internal/lane1icons`);
  no DesignMe artwork is embedded. Avatar letters use upstream's own colour
  tokens, not brand logos or portraits.
- Demo copy is MIT licensed upstream example code/ prose from
  `components/approval-queue.md`; no third-party assets are introduced.

## Font gate (product decision, 12 Dec)

The hard gate is **real node vs isolated Inter** at the same size, weight and
colour, asserted at both 190 and 220 thresholds in
`internal/lane1audit/font_pixels_test.go`. The rasterised outline mask is
hashed after normalising to its ink bounds: equal hashes between the real
node and isolated Inter prove the same face/outline, size and weight. Colour
is checked from the darkest painted pixel, text/state from `ui.NewTester`
copy assertions, and layout from stable native geometry plus the upstream
column x. Upstream Chromium raw ink is recorded as **raster-only** and is not
a pass/fail criterion (TTF vs WOFF2); no renderer or font was changed.

| Node (CSS cite) | t | Real vs isolated ink / mean stroke | Outline hash | Upstream raw Δ (raster-only) |
| --- | --- | --- | --- | --- |
| `Publish the pricing page` (`approval-queue.css:13`, 13px/500/`t.FG`) | 190 | 738 vs 738 / 41.00 vs 41.00 (0.0%) | `4c7a753ff9b9` | +6.6% ink |
| same | 220 | 793 vs 793 / 44.06 vs 44.06 (0.0%) | `9067c03f834f` | +6.2% ink |

Both hard thresholds are within ±15%. The raster-only upstream deltas come
from the exact baseline crop `reference/upstream/approval-queue/soft-light.png`;
the native raster uses the bundled Inter TTF and Chromium uses its WOFF2.

## Structure checklist (component-level, not just text)

| Element | Upstream shape / size / stroke | Native | Source |
| --- | --- | --- | --- |
| Header tile | 28×28, `--dm-r-sm`, chip fill, 16px mail glyph, 1.7 stroke | 28×28 tile + local envelope SVG | `approval-queue.css:12`, `designme.css:152` |
| Agent avatar | 28×28, `--dm-r-sm`, initial 11px/500 | 28×28 circle-tile, same ink keys | `approval-queue.css:23`, `designme.css:43-44` |
| Row | `8px 0`, 12px gap, `10px * var(--dm-rk)` radius, hover fill | same padding/gap/radius + hover | `approval-queue.css:18` |
| Badge connector | none between rows or groups | none | `approval-queue.css:15-18` |
| Divider | none; groups are labelled sections | none | `approval-queue.css:15` |
| Background block | panel `--dm-surface` + `--dm-shadow` | `t.CardStyle()` per style | `designme.css:162` |
| Chevron / fold | none | none | — |
| Retry button shell | 28px pill, `0 11px`, `--dm-on-tint-btn` ring, 12.5px/500, hover/press | explicit 1px border + pill radius + padding + icon inside button + hover states | `designme.css:173,205`, `approval-queue.css:31` |
| Icon vectors | mail 16px, refresh 12px, check 12px, 11px spinner; 1.7 stroke (1.5 Studio) | locally drawn, same sizes and stroke | `internal/lane1icons`, `internal/glyphs` |

Only the mail glyph is a neutral local substitute for a DesignMe vector;
its semantics (inbox) and geometry match upstream. No brand artwork is used.

## Solid 2 calibration

Read against Solid 2 `web/src/components/approval-queue/{ApprovalQueue.tsx,approval-queue.css,Demo.tsx}`.
Where this section conflicts with older notes above, this section wins.

- Root carries `line-height: 1.5`, so the six demo rows reproduce upstream's
  ~480px card height. Panel padding is 16/16/8/16; Studio uses the tight
  Studio shadow locally (the common token shadow is taller).
- Demo clocks follow Solid 2 `Demo.tsx`: `1:43` and `0:39` (103s/39s).
- Rows: 12px gap, 8px vertical padding, `10px * --dm-rk-m` radius; no hover
  fill in Soft/Blueprint (upstream says a run row is not a button); Studio
  keeps a quiet hover fill. Default (empty color) avatar uses accent fill and
  on-accent ink; named colors use `AvatarInk`. Avatar font 11/500.
- Done uses the 12px `ok` circle-check icon (`--dm-ok`, Studio `--dm-ok-mark`).
  Running uses an 11px 1.5px ring with a transparent right quadrant (270°
  arc), rotating 0.8s linear when live and pinned at phase zero for static
  captures.
- Buttons: Approve is `.dm-pill.dm-primary.dm-sm` (28px, 0 11px, 12.5/500);
  Studio uses its gradient ink primary (`--dm-btn-1/2`, on-btn ink, depth and
  press shadows, hover lightening). Retry is `.dm-pill.dm-sm` surface with the
  inset on-tint ring and refresh icon (14px→12px), Studio secondary gradient
  with `--dm-btn2-*` shadows. Both transition colours over `--dm-t-fast`.
- Detail lines cross-fade on change with a 170ms morph; `why` only creates a
  tooltip when present.

Remaining gaps: Solid2's FLIP measurement for a row moving groups (420ms
translate, 440ms raised surface fill), the new-row 260ms fade and panel grow
height spring, hover glide in Studio, and the brand/person tooltip styling.
Residual static mismatch is 1.08–1.19% Soft/Studio dark/light and ~1.99%
Blueprint-light (from font rasterization and the reference's captured spinner
phase/caption clock).
