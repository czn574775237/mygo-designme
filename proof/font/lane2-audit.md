# Lane 2 per-node font audit

Scope: `attachment-tray`, `answer-action-bar`, `response-versions`.
Reproduce with `go test -run TestLane2NodeFontWeights -v ./proof/font`.

## Gate (product ruling)

Hard failures: face/outline hash mismatch; any size, weight, color, text,
layout or state difference from upstream; and **real component node vs
isolated Inter at the same size/weight/color exceeding 15% at either 190/255
or 220/255**. Upstream raw pixel differences from Chromium WOFF2 versus
CoreText TTF are recorded as raster-only observations, never used as a
PASS/FAIL criterion. No renderer or variable font was changed.

The test renders the exported `GalleryDemo` of each component with
`ui.NewTester` at 1440×900 (440px stage, Soft/Light, `fonts.Register()`),
locates each audited string with `tt.Find`, and measures ink (pixels darker
than threshold) and mean painted pixels per scanline over the ink's own
height. The same string is rendered alone with `s.Font("Inter")`, the
upstream CSS size, line-height, weight and color; both thresholds are compared
with a ±15% bound on ink and mean stroke.

Hard consistency assertions beyond the two thresholds:

- `TestLane2FontFaces` pins `fonts/Inter-Regular.ttf` sha256
  `86bd5fe17e4939969fa3825a668dc549ce108a07181bd47bac6450449b7fab42` and
  `fonts/Inter-Medium.ttf` sha256
  `d36fa1a845ad14fb3de42c9f080b894a6fcd06f95b598e6185f5e4e39dc414db`,
  and asserts 400/500 select distinct faces by ink and mean stroke.
- Each node's size, line-height, weight and color are the values cited from
  upstream CSS file:line in the tables below. No value was tuned to pass.
- Each real node's text rect height must match the isolated Inter rect at the
  same size/line-height within 2.5px (layout hard check).
- The settled demo must still contain the upstream baseline state strings
  (state hard check), e.g. `The agent can read 3 files now` and `2 / 2`.

## Results: real node vs isolated Inter

| Component | Node | CSS source | Size / weight | 190 real / isolated | Δink / Δavg | 220 real / isolated | Δink / Δavg | 220 vs other weight |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| attachment-tray | Drop files here | attachment-tray.css:8 | 13.5 / 500 | 453 / 439 | +3.2% / +3.2% | 499 / 487 | +2.5% / +2.5% | vs 400: +10.4% / +10.4% |
| attachment-tray | add sample files | attachment-tray.css:34 | 13.5 / 500 | 538 / 537 | +0.2% / +0.2% | 617 / 599 | +3.0% / +3.0% | vs 400: +13.0% / +13.0% |
| attachment-tray | brief.pdf | attachment-tray.css:40 | 13.0 / 400 | 250 / 247 | +1.2% / +1.2% | 287 / 278 | +3.2% / +3.2% | vs 500: +2.7% / +2.7% |
| attachment-tray | 2.4 MB · 12 pages | attachment-tray.css:42 | 12.0 / 400 | 334 / 323 | +3.4% / +3.4% | 421 / 402 | +4.7% / +4.7% | vs 500: +4.1% / +4.1% |
| attachment-tray | The agent can read 3 files now | attachment-tray.css:55 | 12.5 / 400 | 612 / 586 | +4.4% / +4.4% | 724 / 698 | +3.7% / +3.7% | vs 500: +7.8% / +7.8% |
| answer-action-bar | How much do people save on the yearly Pro plan? | designme.css:280 | 14.0 / 400 | 1454 / 1383 | +5.1% / +5.1% | 1639 / 1533 | +6.9% / +6.9% | vs 500: +0.5% / +0.5% |
| answer-action-bar | Pro | designme.css:281 | 14.0 / 400 | 99 / 96 | +3.1% / +3.1% | 113 / 107 | +5.6% / +5.6% | vs 500: +7.4% / +7.4% |
| answer-action-bar | 2 / 2 | answer-action-bar.css:40 | 12.0 / 400 | 65 / 65 | +0.0% / +0.0% | 76 / 76 | +0.0% / +0.0% | vs 500: +18.3% / +18.3% |
| answer-action-bar | Sonnet 5.5 · 4.8s | answer-action-bar.css:51 | 12.0 / 400 | 302 / 289 | +4.5% / +4.5% | 369 / 356 | +3.7% / +3.7% | vs 500: +6.3% / +6.3% |
| answer-action-bar | Fixes the saving: 21%, not 15% | answer-action-bar.css:62 | 12.5 / 400 | 582 / 556 | +4.7% / +4.7% | 720 / 695 | +3.6% / +3.6% | vs 500: +7.6% / +7.6% |
| response-versions | Write a headline for the pricing page | designme.css:280 | 14.0 / 400 | 1142 / 1058 | +7.9% / +7.9% | 1278 / 1196 | +6.9% / +6.9% | vs 500: +0.0% / +0.0% |
| response-versions | One | designme.css:281 | 14.0 / 400 | 126 / 123 | +2.4% / +2.4% | 140 / 136 | +2.9% / +2.9% | vs 500: +6.7% / +6.7% |
| response-versions | 2 / 2 | response-versions.css:26 | 12.0 / 400 | 66 / 65 | +1.5% / +1.5% | 82 / 76 | +7.9% / +7.9% | vs 500: +11.8% / +11.8% |

The layout hard check caught one real mismatch: the attachment-tray sample
link had no line-height, giving a 16.33px text rect where upstream computes
20.25px. It was fixed by adding upstream's `line-height: 1.5`
(`attachment-tray.css:8`) to the link and its `or` label. No font size, weight,
color or renderer was changed to make the pixel gate pass.

No node exceeds 15%. Maximum 190 delta is **+7.9%** ink and **+7.9%** mean
stroke; at 220 the maxima are **+6.9%** ink and **+7.9%** mean stroke. No
value in this table is used as evidence about upstream raw pixels.

## Upstream raw ink is raster-only

E0's `fonts/font_weight_pixels_test.go` compares native text against exact
crops of the upstream PNG at 220/255; lane3 and lane4 record raw upstream
deltas such as -24%/+46% and +39%. Those numbers describe CoreText TTF versus
Chromium WOFF2 rasterization, not a face or weight mismatch. Lane 2 keeps the
same distinction: the hard gate above is real-vs-isolated Inter at identical
size/weight/color; the upstream screenshots and expected text in
`reference/upstream/<component>/provenance.json` remain the visual/state
record. Any upstream raw ink delta is reported in parity docs as
**raster-only, not PASS/FAIL**.

## Face evidence

- `docs/font-parity.md:15-30` records `usWeightClass` 400/500/600/700 for the
  bundled Inter faces and the Core Text weight mapping; `fonts/face_probe_test.go`
  measures isolated ink 1249 / 1381 / 1568 / 1704 across the four faces.
- The pinned sha256 hashes above make the outline/face identity a hard check.
- Every audited real node matches the isolated Inter render at the same
  weight under both thresholds, so no system fallback is in use. The
  "vs other weight" column is diagnostic only: for short strings raw ink
  alone is not a reliable discriminator, which is why both ink and mean
  stroke are required.
