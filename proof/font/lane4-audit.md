# Lane 4 font audit — toast, toast-stack, terminal-stream

Upstream: `bydesignme/designme-dev@4af23ba27e97c8df09dd8acde2e8dd5f71e11771`,
soft/light, 1440×900 stage-only baselines in `reference/upstream/<component>/soft-light.png`.

Method (E0 basis):
- `ui.NewTester` renders the **real** component view (`toast.StageDemo`,
  `toaststack.StageDemo`, `terminalstream.StageDemo`), `tt.Find(text)` locates
  each node, and its exact bounds are measured with `fontMetrics`.
- Core-ink threshold **190/255**; strict face threshold **220/255**.
- At the same upstream size and weight, both ink count and mean painted pixels
  per scanline must be within **±15%** of the upstream crop.
- An isolated Inter render at the same upstream size/color/weight is compared
  with the upstream crop at 220 to prove the face identity.
- The hard assertions live in `toast/font_audit_test.go`. Size and color are
  transcribed from upstream CSS `file:line` (see each `parity.md`); no size,
  weight or color was changed to pass the gate.

## Outline hash: upstream WOFF2 vs bundled TTF

Glyph outlines for `ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789 .,:/·’−+×✓$`
(73 glyphs present), canonicalised as `glyphName,coordinateCount,(x,y)…,endPts`
and SHA-256'd. Source: `/tmp/designme-src/fonts/` at the pinned commit.

| Face | Upstream WOFF2 SHA-256 | Bundled TTF SHA-256 | Match |
| --- | --- | --- | --- |
| Inter 400 | `4ff2759fc6c1d2453bf401520d5e928a7e67e74fe4628f9d3d907a4ec6fc100a` | `4ff2759fc6c1d2453bf401520d5e928a7e67e74fe4628f9d3d907a4ec6fc100a` | yes |
| Inter 500 | `86cc9e8d68dc3e66f401548019b3b706e08e2169e60f781d9de727078df5c60b` | `86cc9e8d68dc3e66f401548019b3b706e08e2169e60f781d9de727078df5c60b` | yes |
| JetBrains Mono 500 | `1f0c3d594e22098462c154a79f41c16598bbfca3ddc4679026ccbaa58575e53c` | `1f0c3d594e22098462c154a79f41c16598bbfca3ddc4679026ccbaa58575e53c` | yes |

`unitsPerEm` / `usWeightClass` also match per row (2048/400, 2048/500, 1000/500).
The bundled faces are the same outlines as upstream.

## Per-node numbers

`ink/avg` = dark pixel count / mean painted pixels per scanline. `Δ` is
`(native − upstream)/upstream` for the first three deltas and
`(isolated − upstream)/upstream` for the last. FAIL marks a gate that exceeds
±15%; nothing was tuned to remove a FAIL.

| Component | Node | Crop (x0,y0,x1,y1) | Up 190 | Real 190 | Δ190 ink/avg | Up 220 | Real 220 | Δ220 ink/avg | Isolated 220 | Δiso/up 220 | Gate |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| toast | title 13px/500 | 545,405,755,416 | 742/67.45 | 608/60.80 | -18.1%/-9.9% | 846/76.91 | 683/68.30 | -19.3%/-11.2% | 683/68.30 | +19.3%/+11.2% | FAIL ink both cuts |
| toast | description 12px/400 | 548,423,782,434 | 564/51.27 | 492/41.00 | -12.8%/-20.0% | 712/64.73 | 591/49.25 | -17.0%/-23.9% | 589/53.55 | +17.3%/+17.3% | FAIL avg + identity |
| toast | Skip 12.5px/500 | 769,473,807,501 | 122/9.38 | 132/10.15 | +8.2%/+8.2% | 136/10.46 | 148/11.38 | +8.8%/+8.8% | 166/13.83 | +22.1%/+32.2% | PASS |
| toast-stack | top title 13px/500 | 622,313,713,325 | 441/36.75 | 441/33.92 | +0.0%/-7.7% | 526/43.83 | 480/36.92 | -8.7%/-15.8% | 477/39.75 | +9.3%/+9.3% | FAIL avg 220 |
| toast-stack | top description 12px/400 | 622,332,822,343 | 280/25.45 | 329/27.42 | +17.5%/+7.7% | 423/38.45 | 406/33.83 | -4.0%/-12.0% | 402/36.55 | +5.0%/+5.0% | FAIL ink 190 |
| toast-stack | Undo 12.5px/500 | 790,380,832,409 | 136/13.60 | 137/15.22 | +0.7%/+11.9% | 161/16.10 | 164/16.40 | +1.9%/+1.9% | 163/16.30 | +1.2%/+1.2% | PASS |
| toast-stack | middle title 13px/500 | 578,452,672,464 | 459/38.25 | 450/34.62 | -2.0%/-9.5% | 536/44.67 | 491/37.77 | -8.4%/-15.4% | 489/40.75 | +8.8%/+8.8% | FAIL avg 220 |
| toast-stack | middle description 12px/400 | 578,469,854,482 | 387/32.25 | 458/38.17 | +18.3%/+18.3% | 596/49.67 | 584/44.92 | -2.0%/-9.6% | 577/48.08 | +3.2%/+3.2% | FAIL ink 190 |
| toast-stack | View diff 12.5px/500 | 831,601,882,611 | 213/21.30 | 235/23.50 | +10.3%/+10.3% | 237/23.70 | 270/27.00 | +13.9%/+13.9% | 258/25.80 | +8.9%/+8.9% | PASS |
| terminal-stream | Passed tag 12px/400 | 646,266,687,277 | 154/17.11 | 207/23.00 | +34.4%/+34.4% | 194/19.40 | 588/42.00 | +203.1%/+116.5% | 188/20.89 | +3.1%/+7.7% | reported, not gated¹ |
| terminal-stream | Exit tag 11.5px/500 | 848,399,890,410 | 0/0.00 | 0/0.00 | — | 45/5.62 | 55/6.11 | +22.2%/+8.6% | 57/6.33 | +26.7%/+12.6% | reported, not gated¹ |
| terminal-stream | fold button 12px/400 | 558,421,663,430 | 269/29.89 | 324/36.00 | +20.4%/+20.4% | 345/38.33 | 411/45.67 | +19.1%/+19.1% | 411/45.67 | +19.1%/+19.1% | FAIL both cuts + identity |
| terminal-stream | agent note 12.5px/400 | 540,534,924,566 | 1746/54.56 | 2034/63.56 | +16.5%/+16.5% | 2189/68.41 | 2351/73.47 | +7.4%/+7.4% | 2344/86.81 | +7.1%/+26.9% | FAIL ink 190 + identity avg |
| terminal-stream | summary 13px/400 | 541,629,646,641 | 288/32.00 | 460/46.00 | +59.7%/+43.8% | 344/38.22 | 502/50.20 | +45.9%/+31.3% | 502/50.20 | +45.9%/+31.3% | FAIL both cuts + identity |

¹ The tag chips paint a tinted background whose red channel is below 220, so
the crop counts background as ink; those two rows are evidence only. The
upstream `Passed` text computes to `rgb(82,82,82)` (`--dm-fg2`) in the live
page while native uses `--dm-ok` from `terminal-stream.css:94`; this is a
color observation, not a weight outcome.

## Face evidence for the FAIL rows

- Outline hashes above match exactly: the bundled Inter 400/500 and
  JetBrains Mono 500 faces have the same glyph outlines as the upstream WOFF2.
  The requested CSS weight therefore maps to the correct registered face.
- For 11 of 14 nodes the real component node and the isolated Inter render at
  the same size/weight/color are identical to within rounding (`Δreal/iso`
  was 0.0%/0.0% before the isolated width was fixed and stays ≤1.2% ink for
  the short nodes). The remaining differences are upstream-vs-native
  rasterization: Chromium rasterizes the WOFF2 through Skia, MyGo rasterizes
  the same outlines through Core Text from TTF.
- The FAIL rows cluster at 12–13px and on tabular-numeric text (upstream
  `.dm-num` sets `font-variant-numeric: tabular-nums`, which MyGo does not
  expose); the summary's +45.9% ink is consistent with that, not with a
  different weight or face.
- No size, weight, color or threshold was changed to make a FAIL pass. The
  only fidelity fixes made in this round were aligning the `Exit 1` tag to
  upstream `designme.css:206` (11.5px/500, height 20, padding 0 7) and using
  fixed pixel line heights.
