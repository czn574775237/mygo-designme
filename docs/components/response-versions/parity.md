# response-versions parity

Upstream: `packages/react/src/components/response-versions/{ResponseVersions.tsx,response-versions.css}`
and `designme.css` at `4af23ba27e97c8df09dd8acde2e8dd5f71e11771`.
Baselines: [`reference/upstream/response-versions/`](../../../reference/upstream/response-versions/),
native: [`shots/response-versions/`](../../../shots/response-versions/).

## Static baseline

The settled demo frame shows version `2 / 2` of the pricing headline answer,
with the prompt bubble above and no status text.

| State | Style | Theme | Upstream | Native |
| --- | --- | --- | --- | --- |
| second version | blueprint | light | [frame](../../../reference/upstream/response-versions/blueprint-light.png) | [frame](../../../shots/response-versions/blueprint-light.png) |
| second version | blueprint | dark | [frame](../../../reference/upstream/response-versions/blueprint-dark.png) | [frame](../../../shots/response-versions/blueprint-dark.png) |
| second version | soft | light | [frame](../../../reference/upstream/response-versions/soft-light.png) | [frame](../../../shots/response-versions/soft-light.png) |
| second version | soft | dark | [frame](../../../reference/upstream/response-versions/soft-dark.png) | [frame](../../../shots/response-versions/soft-dark.png) |
| second version | studio | light | [frame](../../../reference/upstream/response-versions/studio-light.png) | [frame](../../../shots/response-versions/studio-light.png) |
| second version | studio | dark | [frame](../../../reference/upstream/response-versions/studio-dark.png) | [frame](../../../shots/response-versions/studio-dark.png) |

`provenance.json` records the fixed commit, URL, capture time, sha256, expected
text and validation for this component only.

## Type and color provenance

All sizes and colors below are copied from upstream CSS. Weights are the
computed weights on the settled page; the ±15% ink/mean-stroke check is at that
same size and weight only and never changes a size or a color.

| Node | Size / line-height | Weight | Color | Source |
| --- | --- | --- | --- | --- |
| prompt bubble | 14px / 20.3px | 400 | `--dm-fg` on `--dm-hover` | `designme.css:280` |
| answer | 14px / 23.1px | 400 | `--dm-fg` | `designme.css:281` |
| version count | 12px / 18px | 400 | `--dm-muted` | `response-versions.css:26` |
| status | 12px / 18px | 400 | `--dm-muted` (`--dm-faint` while shimmering) | `response-versions.css:29` |
| Studio answer padding | 16px | — | `--dm-surface`, hairline `--dm-line` | `response-versions.css:40-42` |

Native glyphs use the same weights through `tokens.Font(t, weight)`.
The hard gate is **real node vs isolated Inter at the same size/weight/color**,
measured at both 190/255 and 220/255 (≤15% on ink and mean stroke), plus pinned
TTF outline hashes, layout height and settled-state text checks; see
`proof/font/lane2-audit.md`. Upstream raw ink differences from Chromium WOFF2
vs CoreText TTF are raster-only observations and are not a PASS/FAIL gate.

### Actual node audit (Soft/Light, real GalleryDemo)

| Node | Size / weight | 190 real / isolated | Δink / Δavg | 220 real / isolated | Δink / Δavg |
| --- | --- | --- | --- | --- | --- |
| Write a headline for the pricing page | 14.0 / 400 | 1142 / 1058 | +7.9% / +7.9% | 1278 / 1196 | +6.9% / +6.9% |
| One (answer) | 14.0 / 400 | 126 / 123 | +2.4% / +2.4% | 140 / 136 | +2.9% / +2.9% |
| 2 / 2 | 12.0 / 400 | 66 / 65 | +1.5% / +1.5% | 82 / 76 | +7.9% / +7.9% |

All deltas ≤15%; no size, weight or color was changed to pass. Reproduce with
`go test -run TestLane2NodeFontWeights -v ./proof/font`.

## Differences (not hidden)

- Upstream's per-word fade/blur uses CSS animations with a 12ms stagger;
  native applies a per-word opacity transition with the same 12ms delay and
  the same duration token while streaming (0.45s, 0.44s without blur in
  Studio). Paging swaps versions without upstream's 240ms exit/blur, still a
  motion gap.
- The prompt is a direct root child (no 16px inset wrapper) and the answer
  group has upstream's 8px gap outside Studio (0 inside Studio); the Studio
  card uses a local upstream `--dm-shadow` because `tokens.Theme.ShadowAttr()`
  is not Studio light's card shadow.
- Calibration mismatch against `/tmp/ref-all`: blue/dark 0.66→0.41,
  blue/light 0.54→0.39, soft/dark 0.66→0.41, soft/light 0.54→0.39,
  studio/dark 0.86→0.41, studio/light 1.24→0.45.
- The native answer is a wrapping row of word nodes. Upstream's `aria-live`
  on the paragraph is not available on MyGo text nodes; the shown version is
  still announced through the native text tree.
- Copy/Regenerate/Pager icons are locally drawn neutral paths; no DesignMe
  artwork or third-party icon set is embedded.
- Upstream tooltips and Copy's green check are implemented as native labels
  and a green icon state; no hover overlay is drawn.
- Studio order follows `response-versions.css:43-45`: pager, status, then
  Regenerate and Copy to the right.

## Motion

| Scenario | Upstream | Native |
| --- | --- | --- |
| hover / press | [video](../../../proof/motion/upstream/response-versions/hover-press/video.mp4) · [strip](../../../proof/motion/upstream/response-versions/hover-press/strip.png) · [timing](../../../proof/motion/upstream/response-versions/hover-press/timing.json) | [video](../../../proof/motion/native/response-versions/hover-press/video.mp4) · [strip](../../../proof/motion/native/response-versions/hover-press/strip.png) · [timing](../../../proof/motion/native/response-versions/hover-press/timing.json) |
| focus | [video](../../../proof/motion/upstream/response-versions/focus/video.mp4) · [strip](../../../proof/motion/upstream/response-versions/focus/strip.png) | [video](../../../proof/motion/native/response-versions/focus/video.mp4) · [strip](../../../proof/motion/native/response-versions/focus/strip.png) |
| version enter / exit | [video](../../../proof/motion/upstream/response-versions/enter-exit/video.mp4) · [strip](../../../proof/motion/upstream/response-versions/enter-exit/strip.png) | [video](../../../proof/motion/native/response-versions/enter-exit/video.mp4) · [strip](../../../proof/motion/native/response-versions/enter-exit/strip.png) |
| fold / status | [video](../../../proof/motion/upstream/response-versions/collapse/video.mp4) · [strip](../../../proof/motion/upstream/response-versions/collapse/strip.png) | [video](../../../proof/motion/native/response-versions/collapse/video.mp4) · [strip](../../../proof/motion/native/response-versions/collapse/strip.png) |
| state loop | [video](../../../proof/motion/upstream/response-versions/state-loop/video.mp4) · [strip](../../../proof/motion/upstream/response-versions/state-loop/strip.png) | [video](../../../proof/motion/native/response-versions/state-loop/video.mp4) · [strip](../../../proof/motion/native/response-versions/state-loop/strip.png) |
| interrupt | [video](../../../proof/motion/upstream/response-versions/interrupt/video.mp4) · [strip](../../../proof/motion/upstream/response-versions/interrupt/strip.png) | [video](../../../proof/motion/native/response-versions/interrupt/video.mp4) · [strip](../../../proof/motion/native/response-versions/interrupt/strip.png) |
| reduced, no preference | [strip](../../../proof/motion/upstream/response-versions/reduced-no-preference/strip.png) | [strip](../../../proof/motion/native/response-versions/reduced-no-preference/strip.png) |
| reduced motion | [strip](../../../proof/motion/upstream/response-versions/reduced-reduce/strip.png) | [strip](../../../proof/motion/native/response-versions/reduced-reduce/strip.png) |

Upstream timing files record their measured CDP frame rate; native timing
files record the virtual 60Hz tester clock. The old-text fade is 0.3s and the
regenerate spin 0.7s, from `response-versions.css:16-17,28`.

## Icon parity (structure gate)

Generic icons render upstream `SHAPES` markup verbatim from
`packages/react/src/lib/icons.tsx` at the pinned commit (14/14 lane-2 names
compared against `internal/lane2/icons.go`); viewBox `0 0 24 24`, stroke 1.7px
(`designme.css:152`) and 1.5px in Studio (`designme.css:656`). No brand mark is
used.

| Icon / semantics | Upstream SVG and source | Native | Size / stroke |
| --- | --- | --- | --- |
| Previous / next version | `<path d="m15 6-6 6 6 6"/>` / `<path d="m9 6 6 6-6 6"/>` — `icons.tsx:13,12`, `ResponseVersions.tsx:90,92` | `lane2.Icon("chev-l"/"chev-r")` | 16px |
| Regenerate | `<path d="M20 12a8 8 0 1 1-2.4-5.7M20 4v4.5h-4.5"/>` — `icons.tsx:44`, `ResponseVersions.tsx:94` | `lane2.Icon("refresh")` | 16px |
| Copy / copied | `<rect x="8.5" y="8.5" width="11" height="11" rx="2"/><path d="M15.5 8.5V6a2 2 0 0 0-2-2h-7a2 2 0 0 0-2 2v7a2 2 0 0 0 2 2h2"/>` ↔ `<path d="m5 12.5 4.5 4.5L19 7.5"/>` — `icons.tsx:45,11`, `ResponseVersions.tsx:95` | `lane2.Icon("copy"/"check")` | 16px |

## Structure checklist

| Element | Upstream | Native | Evidence |
| --- | --- | --- | --- |
| Badge | none (version count is 12px text, `.dm-rvx-n`) | none; same count text | `response-versions.css:26`, `responseversions.go:225` |
| Connector / divider | Studio card bar top 1px `--dm-line` (`response-versions.css:41`) | 1px top border on the bar | `responseversions.go:161` |
| Background block | Studio answer card: surface, radius, shadow (`response-versions.css:40`) | same card | `responseversions.go:140` |
| Chevron / fold | pager chevrons; no fold control (`ResponseVersions.tsx:90,92`) | pager chevrons | `responseversions.go:212-220` |
| Icon vectors | chevrons, refresh, copy/check (table above) | local SVG nodes | `responseversions.go:187,212,219,250,252` |
| Question bubble | host page, not this component | demo host | `demo.go`, gallery baseline |

Component-level side-by-side crops (upstream left, native right): [blueprint light](../../../proof/structure/response-versions/blueprint-light.png), [blueprint dark](../../../proof/structure/response-versions/blueprint-dark.png), [soft light](../../../proof/structure/response-versions/soft-light.png), [soft dark](../../../proof/structure/response-versions/soft-dark.png), [studio light](../../../proof/structure/response-versions/studio-light.png), [studio dark](../../../proof/structure/response-versions/studio-dark.png).
