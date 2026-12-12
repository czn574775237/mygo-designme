# Lane 4 font audit — toast, toast-stack, terminal-stream

Upstream: `bydesignme/designme-dev@4af23ba27e97c8df09dd8acde2e8dd5f71e11771`,
soft/light, 1440×900 stage-only baselines in `reference/upstream/<component>/soft-light.png`.

## Gate (product ruling)

- **Hard**: real component node vs isolated Inter render at the same
  size/weight/color, at **190** core-ink and **220** strict-ink cuts; both ink
  count and mean painted pixels per scanline within **±15%**.
- **Hard**: face/outline hash consistency, plus size, weight, color, text,
  layout and state taken from upstream CSS `file:line` (recorded in each
  `parity.md`; no parameter tuned to pass).
- **Not a criterion**: upstream raw ink deltas. Core Text rasterizing the
  bundled TTF and Chromium rasterizing the upstream WOFF2 produce different
  pixel statistics for the same outlines; those deltas are recorded below as
  raster-only evidence.

Method: `ui.NewTester` renders the real component (`toast.StageDemo`,
`toaststack.StageDemo`, `terminalstream.StageDemo`), `tt.Find(text)` locates
each node, and the isolated render uses `tokens.Font(t, weight)`, the same
`FontSize`, `TextColor` and the node's measured width/line height. A color
mask keeps tinted chip backgrounds out of the ink count. Assertions are in
`toast/font_audit_test.go`.

## Outline hashes (hard)

Canonical glyph outlines (`glyphName`, coordinate count, coordinates, end
points) for 73 characters, SHA-256. Recorded in
[`lane4-outline-hashes.json`](lane4-outline-hashes.json) and hard-asserted by
the test.

| Face | Upstream WOFF2 == bundled TTF SHA-256 | Match |
| --- | --- | --- |
| Inter 400 | `4ff2759fc6c1d2453bf401520d5e928a7e67e74fe4628f9d3d907a4ec6fc100a` | yes |
| Inter 500 | `86cc9e8d68dc3e66f401548019b3b706e08e2169e60f781d9de727078df5c60b` | yes |
| JetBrains Mono 500 | `1f0c3d594e22098462c154a79f41c16598bbfca3ddc4679026ccbaa58575e53c` | yes |

`unitsPerEm` / `usWeightClass` also match (2048/400, 2048/500, 1000/500).

## New gate table — real node vs isolated Inter (PASS)

`ink/avg` = dark pixel count / mean painted pixels per scanline. `Δ` is
`(real − isolated)/isolated`. Upstream raw columns are raster-only evidence.

| Component | Node | size/weight | Real 190 | Isolated 190 | Δ190 ink/avg | Real 220 | Isolated 220 | Δ220 ink/avg | Upstream raw 190/220 | Gate |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| toast | title | 13px/500 | 343/34.30 | 343/34.30 | +0.0%/+0.0% | 343/34.30 | 343/34.30 | +0.0%/+0.0% | 313/31.30 / 313/31.30 | PASS |
| toast | description | 12px/400 | 392/35.64 | 392/35.64 | +0.0%/+0.0% | 392/35.64 | 392/35.64 | +0.0%/+0.0% | 480/43.64 / 480/43.64 | PASS |
| toast | Skip | 12.5px/500 | 70/6.36 | 71/6.45 | +1.4%/+1.4% | 70/6.36 | 71/6.45 | +1.4%/+1.4% | 64/5.82 / 64/5.82 | PASS |
| toast-stack | top title | 13px/500 | 226/18.83 | 226/18.83 | +0.0%/+0.0% | 226/18.83 | 226/18.83 | +0.0%/+0.0% | 141/12.82 / 141/12.82 | PASS |
| toast-stack | top description | 12px/400 | 264/24.00 | 264/24.00 | +0.0%/+0.0% | 264/24.00 | 264/24.00 | +0.0%/+0.0% | 169/15.36 / 169/15.36 | PASS |
| toast-stack | Undo | 12.5px/500 | 76/8.44 | 73/8.11 | +4.1%/+4.1% | 76/8.44 | 73/8.11 | +4.1%/+4.1% | 46/5.75 / 46/5.75 | PASS |
| toast-stack | middle title | 13px/500 | 247/22.45 | 247/22.45 | +0.0%/+0.0% | 247/22.45 | 247/22.45 | +0.0%/+0.0% | 150/13.64 / 150/13.64 | PASS |
| toast-stack | middle description | 12px/400 | 370/33.64 | 370/33.64 | +0.0%/+0.0% | 370/33.64 | 370/33.64 | +0.0%/+0.0% | 202/18.36 / 202/18.36 | PASS |
| toast-stack | View diff | 12.5px/500 | 135/15.00 | 127/14.11 | +6.3%/+6.3% | 135/15.00 | 127/14.11 | +6.3%/+6.3% | 114/12.67 / 114/12.67 | PASS |
| terminal-stream | Passed tag | 12px/400 | 109/12.11 | 98/10.89 | +11.2%/+11.2% | 109/12.11 | 98/10.89 | +11.2%/+11.2% | 0/0.00 / 0/0.00 | PASS |
| terminal-stream | Exit tag | 11.5px/500 | 0/0.00 | 0/0.00 | +0.0%/+0.0% | 54/6.75 | 57/6.33 | +5.3%/+6.6% | 0/0.00 / 45/5.62 | PASS |
| terminal-stream | fold button | 12px/400 | 263/29.22 | 260/28.89 | +1.2%/+1.2% | 263/29.22 | 260/28.89 | +1.2%/+1.2% | 210/23.33 / 210/23.33 | PASS |
| terminal-stream | agent note | 12.5px/400 | 1371/44.23 | 1371/44.23 | +0.0%/+0.0% | 1371/44.23 | 1371/44.23 | +0.0%/+0.0% | 1116/36.00 / 1116/36.00 | PASS |
| terminal-stream | summary | 13px/400 | 235/26.11 | 235/26.11 | +0.0%/+0.0% | 235/26.11 | 235/26.11 | +0.0%/+0.0% | 13/1.44 / 13/1.44 | PASS |

Evidence note: the live upstream page computed the `Passed` tag text as
`rgb(82,82,82)` (`--dm-fg2`) when the text first appeared, while
`terminal-stream.css:94` specifies `--dm-ok` for the passed tag; native
uses `--dm-ok`. This is a color observation kept for manual review, not a
gate parameter.

All 14 nodes pass at both cuts; the worst real-vs-isolated deviation is
+11.2% ink/avg on the Passed tag. Nothing was tuned: the only fidelity fix
in this batch was `Exit 1` to upstream `designme.css:206` (11.5px/500, height
20, padding 0 7), and the isolated probe was given the real node's line
height so a wrapped note is compared line for line.

## Raster-only upstream differences

The upstream raw column above is kept for human review, not for pass/fail.
Examples: toast description native 392 vs upstream 480 ink at 190; stack
top title 226 vs 141; terminal fold button 260 vs 210. The earlier raw-gate
table (with deltas up to -24%/+46%) is superseded by this gate. The
renderer and font files are unchanged.

## Text / layout / state consistency

Size, weight and color for each row are transcribed from the upstream CSS
lines cited in `docs/components/<name>/parity.md`; demo text is the upstream
MIT demo copy; the baseline states are the validated soft/light moments
(upstream and native `shots/` are the same 3×2 state sets). Manual review of
layout, color and motion remains separate from this numeric gate.
