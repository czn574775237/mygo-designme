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
  the same duration token (0.45s, 0.44s without blur in Studio).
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
