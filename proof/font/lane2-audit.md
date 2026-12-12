# Lane 2 per-node font audit

Scope: `attachment-tray`, `answer-action-bar`, `response-versions`.
Reproduce with `go test -run TestLane2NodeFontWeights -v ./proof/font`.

## Method (same gate as E0, on the real nodes)

1. `fonts.Register()`, then `ui.NewTester` renders the actual exported
   `GalleryDemo` of each component in the same 1440×900 page with the 440px
   stage used for the native baselines, theme Soft/Light.
2. Every audited string is located with `tt.Find(text)` on that real frame.
   Its rect is measured with core-ink threshold **190/255**; ink is the count
   of pixels darker than the threshold, mean stroke is `ink / ink-height`.
3. The same string is rendered alone through `ui.Text` with
   `s.Font("Inter")`, the upstream CSS size, the weight fixed by the computed
   upstream style, and the upstream CSS color. Its 190/255 ink and mean stroke
   are compared with the real node: both deltas must be ≤15%.
4. The strict **220/255** threshold repeats the comparison against the
   isolated Inter face at the same weight. For 400-weight nodes it also
   compares against isolated Inter 500 as face evidence.

Font size and color were **not** tuned. Each row names the upstream CSS
file:line the value comes from; the audit only checks whether the wired weight
produces the expected rasterization at that fixed size and color.

## Results

| Component | Node | CSS source | Size / weight | 190 core ink: actual / isolated | Δink / Δavg | 220 strict: actual / isolated same weight | Δink / Δavg | 220 vs other weight |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| attachment-tray | Drop files here | attachment-tray.css:8 | 13.5 / 500 | 453 / 437 | +3.7% / +3.7% | 499 / 485 | +2.9% / +4.5% | vs 400: +10.9% / +3.0% |
| attachment-tray | add sample files | attachment-tray.css:34 | 13.5 / 500 | 536 / 535 | +0.2% / +0.2% | 614 / 597 | +2.8% / +2.8% | vs 400: +12.9% / +12.9% |
| attachment-tray | brief.pdf | attachment-tray.css:40 | 13.0 / 400 | 250 / 245 | +2.0% / +5.8% | 287 / 276 | +4.0% / +4.0% | vs 500: +2.0% / +9.6% |
| attachment-tray | 2.4 MB · 12 pages | attachment-tray.css:42 | 12.0 / 400 | 334 / 321 | +4.0% / +4.6% | 421 / 397 | +6.0% / +2.8% | vs 500: +3.0% / +11.1% |
| attachment-tray | The agent can read 3 files now | attachment-tray.css:55 | 12.5 / 400 | 612 / 583 | +5.0% / +3.1% | 724 / 694 | +4.3% / +3.7% | vs 500: +7.3% / +14.4% |
| answer-action-bar | How much do people save on the yearly Pro plan? | designme.css:280 | 14.0 / 400 | 1454 / 1372 | +6.0% / +1.6% | 1639 / 1521 | +7.8% / +0.1% | vs 500: +0.3% / +6.9% |
| answer-action-bar | Pro | designme.css:281 | 14.0 / 400 | 99 / 96 | +3.1% / +3.1% | 113 / 107 | +5.6% / +5.6% | vs 500: +7.4% / +7.4% |
| answer-action-bar | 2 / 2 | answer-action-bar.css:40 | 12.0 / 400 | 65 / 65 | +0.0% / +0.0% | 76 / 76 | +0.0% / +0.0% | vs 500: +18.3% / +18.3% |
| answer-action-bar | Sonnet 5.5 · 4.8s | answer-action-bar.css:51 | 12.0 / 400 | 302 / 289 | +4.5% / +4.5% | 369 / 356 | +3.7% / +3.7% | vs 500: +6.3% / +6.3% |
| answer-action-bar | Fixes the saving: 21%, not 15% | answer-action-bar.css:62 | 12.5 / 400 | 582 / 554 | +5.1% / +3.0% | 720 / 691 | +4.2% / +3.8% | vs 500: +7.1% / +14.2% |
| response-versions | Write a headline for the pricing page | designme.css:280 | 14.0 / 400 | 1142 / 1044 | +9.4% / +1.6% | 1278 / 1181 | +8.2% / +0.5% | vs 500: +1.3% / +6.0% |
| response-versions | One | designme.css:281 | 14.0 / 400 | 126 / 123 | +2.4% / +2.4% | 140 / 136 | +2.9% / +2.9% | vs 500: +6.7% / +6.7% |
| response-versions | 2 / 2 | response-versions.css:26 | 12.0 / 400 | 66 / 65 | +1.5% / +1.5% | 82 / 76 | +7.9% / +7.9% | vs 500: +11.8% / +11.8% |

No node exceeds 15%. Maximum core-ink delta is **+9.4%**, maximum mean-stroke
delta **+5.8%**; at the strict 220 threshold the maxima are **+8.2%** ink and
**+7.9%** mean stroke. There is nothing to report as over-tolerance.

## Face evidence

- `docs/font-parity.md:15-30` records the bundled faces' `usWeightClass`
  (Inter Regular 400, Medium 500, SemiBold 600, Bold 700) and the registered
  Core Text weight mapping; `fonts/face_probe_test.go` measures the four
  isolated faces at 1249 / 1381 / 1568 / 1704 ink for the same string.
- Every audited real node matches the isolated Inter render at the **same**
  weight under the strict 220 threshold (max +8.2% ink, +7.9% mean stroke),
  so the actual node is that face, not a system fallback.
- For 400-weight nodes the 220 comparison with isolated Inter 500 shows mean
  stroke separation from +3.0% to +14.4%; for short strings raw ink alone is
  not a reliable face discriminator, so both metrics are required. The
  upstream computed weights (400/500) remain the authority for which face is
  wired in; the audit verifies the render, not a guessed weight.
- E0's `fonts/font_weight_pixels_test.go` remains the upstream-crop gate for
  the E0 components; this audit is the equivalent gate on lane-2 real nodes.
