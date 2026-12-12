# terminal-stream parity

Upstream: `packages/react/src/components/terminal-stream/{TerminalStream.tsx,terminal-stream.css}`
at `bydesignme/designme-dev@4af23ba27e97c8df09dd8acde2e8dd5f71e11771`.
Baselines: [`reference/upstream/terminal-stream/`](../../../reference/upstream/terminal-stream/)
with [`provenance.json`](../../../reference/upstream/terminal-stream/provenance.json).
Native: [`shots/terminal-stream/`](../../../shots/terminal-stream/).

Validated moment: the story's `Passed` state — install, build, a failed test,
the agent's fix, the passing test, and “Ran 3 commands” at the foot. The log is
scrolled to its newest line, as upstream's `pinned` scroll does.

## Static comparison

| State | Blueprint L/D | Soft L/D | Studio L/D | Native |
| --- | --- | --- | --- | --- |
| header | reference images | reference images | reference images | 63px / 61px Studio, 16px padding, `--dm-line` hairline |
| passed tag | reference images | reference images | reference images | green `--dm-ok-bg` chip, 22px tall |
| commands | reference images | reference images | reference images | 22px rows, 16px `$` column, mono 12px |
| folded output | reference images | reference images | reference images | last 4 lines, “Show N more lines” |
| note / edit | reference images | reference images | reference images | spark mark, +/− counts, tinted diff lines |
| footer | reference images | reference images | reference images | “Ran 3 commands” with a green check |
| rail | 1px marching dashes | 2px accent on run | none | 1px/2px, no Studio rail |

## Text audit

| Node | Native | Upstream |
| --- | --- | --- |
| Directory | `FontSize(12.5)`, `t.FG2` | `terminal-stream.css:17` |
| Tag | `FontSize(12)`, `t.FG2`/`OK`/`Bad` | `terminal-stream.css:18`, `94-95` |
| `$` and command | mono 12px, weight 500, `t.FG`, `t.AccentFG` | `terminal-stream.css:40`, `45-46` |
| Output | mono 12px `FixedLineHeight(21.6)`, `t.FG2` + tones | `terminal-stream.css:34`, `40`, `53-55` |
| Note | 12.5px `FixedLineHeight(19)`, `t.FG2` | `terminal-stream.css:82` |
| Summary | 13px, `t.FG` | `terminal-stream.css:87` |

`FixedLineHeight` is used because upstream specifies pixel line heights while
MyGo's `LineHeight` is a multiplier.

## Differences (not hidden)

- The log viewport is a fixed 295px with `FollowEnd()` instead of a measured
  `grow()` container; at 1440×900 it shows the same newest-line region but the
  first build lines are scrolled out rather than animating in.
- The terminal mark, `$`, spark and pencil are locally drawn neutral glyphs;
  no third-party icon set is embedded.
- Output lines are plain text with `white-space: pre-wrap`; exact monospace
  rasterization differs by the bundled JetBrains Mono face at 12px.
- Blueprint's marching header dashes are approximated by the existing
  hairline; the block cursor and scroll pulse are not in this batch.

## Motion proof

Upstream's strip captures the auto-play run; its timing.json holds the 60Hz
WAAPI samples of the scripted fold/copy interaction. Native shows scripted
fold/copy frames.

| Scenario | Upstream | Native |
| --- | --- | --- |
| fold + copy | [`strip`](../../../proof/motion/upstream/terminal-stream/fold-copy/strip.png) · [`timing`](../../../proof/motion/upstream/terminal-stream/fold-copy/timing.json) | [`strip`](../../../proof/motion/native/terminal-stream/fold-copy/strip.png) · [`timing`](../../../proof/motion/native/terminal-stream/fold-copy/timing.json) |
| reduced motion | — | [`strip`](../../../proof/motion/native/terminal-stream/fold-copy-reduce/strip.png) |

Upstream folds over `--dm-t-fast` and copies with a crossfade
(`terminal-stream.css:70-77`); native uses `motion.Transition(t, "fast")`.
The upstream timing JSON records 60Hz WAAPI samples; its strip is a Playwright
screenshot sequence, so no 60fps claim is made for the strip itself.

## License / brand

Copy and log text are upstream MIT demo text. No brand artwork is embedded.

## Per-node font audit (E0 basis)

`ui.NewTester` renders the real `terminalstream.StageDemo`; `tt.Find`
locates each node and ink/mean-stroke are compared with the upstream
soft/light crop at 190 and 220. Full table, crops and outline hashes:
[`proof/font/lane4-audit.md`](../../../proof/font/lane4-audit.md).

| Node | Up 190 / real | Δ190 | Up 220 / real | Δ220 | Result |
| --- | --- | --- | --- | --- | --- |
| Passed 12px/400 | 154/17.11 vs 207/23.00 | +34.4%/+34.4% | 194/19.40 vs 588/42.00 | +203.1%/+116.5% | reported¹ |
| Exit tag 11.5px/500 | 0/0.00 vs 0/0.00 | — | 45/5.62 vs 55/6.11 | +22.2%/+8.6% | reported¹ |
| fold button 12px/400 | 269/29.89 vs 324/36.00 | +20.4%/+20.4% | 345/38.33 vs 411/45.67 | +19.1%/+19.1% | FAIL |
| agent note 12.5px/400 | 1746/54.56 vs 2034/63.56 | +16.5%/+16.5% | 2189/68.41 vs 2351/73.47 | +7.4%/+7.4% | FAIL ink 190 |
| summary 13px/400 | 288/32.00 vs 460/46.00 | +59.7%/+43.8% | 344/38.22 vs 502/50.20 | +45.9%/+31.3% | FAIL |

¹ Tinted chip backgrounds have a red channel below 220 and are counted as
ink; those rows are evidence, not gated. The upstream `Passed` text computes
to `--dm-fg2` in the live page while native uses `--dm-ok` per
`terminal-stream.css:94`; recorded, not tuned.

The isolated Inter 400 render equals the real fold/summary nodes exactly at
220; the bundled Inter 400/500 WOFF2 outline hashes match, so the FAIL rows
are rasterization and tabular-numeric differences, not a face mismatch. The
`Exit 1` tag was corrected to upstream `designme.css:206` (11.5px/500).
