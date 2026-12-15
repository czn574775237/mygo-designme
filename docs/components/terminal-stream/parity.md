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

- The panel is 420px tall with a scrollable log and `FollowEnd()`; it does not
  shrink to a short run, and streaming lines do not run the open/shut keyframes.
- The terminal mark, `$`, spark and pencil are locally drawn neutral glyphs;
  no third-party icon set is embedded.
- Output lines are plain text with `white-space: pre-wrap`; exact monospace
  rasterization differs by the bundled JetBrains Mono face at 12px.
- Blueprint's marching header dashes and the live block cursor/sweep are not in
  this batch.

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

## Per-node font audit (product gate)

`ui.NewTester` renders the real `terminalstream.StageDemo`, `tt.Find` locates
each node, and the node is compared with an isolated Inter render at the
same size/weight/color at 190 and 220 (±15% ink and mean stroke). Full table
and outline hashes: [`proof/font/lane4-audit.md`](../../../proof/font/lane4-audit.md).

| Node | Real 190 | Isolated 190 | Δ190 | Real 220 | Isolated 220 | Δ220 | Upstream raw 190/220 | Gate |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Passed tag 12px/400 | 109/12.11 | 98/10.89 | +11.2% | 109/12.11 | 98/10.89 | +11.2% | 0/0.00 / 0/0.00 | PASS |
| Exit tag 11.5px/500 | 0/0.00 | 0/0.00 | +0.0% | 55/6.11 | 57/6.33 | +3.5% | 0/0.00 / 45/5.62 | PASS |
| fold button 12px/400 | 263/29.22 | 260/28.89 | +1.2% | 263/29.22 | 260/28.89 | +1.2% | 210/23.33 / 210/23.33 | PASS |
| agent note 12.5px/400 | 1371/44.23 | 1371/44.23 | +0.0% | 1371/44.23 | 1371/44.23 | +0.0% | 1116/36.00 / 1116/36.00 | PASS |
| summary 13px/400 | 235/26.11 | 235/26.11 | +0.0% | 235/26.11 | 235/26.11 | +0.0% | 13/1.44 / 13/1.44 | PASS |

Upstream raw ink is raster-only evidence, not a pass/fail criterion. The
color mask excludes tinted chip backgrounds from ink counts. `Exit 1` was
aligned to upstream `designme.css:206` (11.5px/500); no other parameter was
tuned. The observed upstream `Passed` computed color is recorded as an
evidence note in `proof/font/lane4-audit.md`.

## Structure checklist (1:1)

Component-level side-by-side crop:
[`lane4-terminal-stream-soft-light-pair.png`](../../../proof/structure/lane4-terminal-stream-soft-light-pair.png).

Build-row crop from the upstream static baseline:
[`lane4-terminal-stream-upstream-build-block-soft-light.png`](../../../proof/structure/lane4-terminal-stream-upstream-build-block-soft-light.png),
[`soft-dark`](../../../proof/structure/lane4-terminal-stream-upstream-build-block-soft-dark.png).

| Structure | Upstream | Native |
| --- | --- | --- |
| header icon | 14px terminal box with `>_` | local `terminalGlyph()` SVG, 14px stroke 1.4 |
| copy icon | 14px two-sheet copy mark | local `copyGlyph()` SVG, 14px stroke 1.4 |
| build rows | four `dist/...` rows at y=303-381, mono 12px/21.6px, 40px left inset, 1px rail | same rows at y=303-381; static stage pins the log at 121px (`Props.PinScroll`) with the foot folded, so the block is visible in all six states |
| folded build output | `--dm-row` tint, `--dm-r-sm` radius, 8px side padding, 21.6px line height | rounded `t.Row` block at 16px inset with `s.Padding(0, 8)`; fold button hover uses 4% FG |
| diff line background | add 10% green, delete 10% red, 1px/8px padding, clipped block | `alpha(t.OK, 0.10)` / `alpha(t.Bad, 0.10)`, `s.Padding(1, 8)`, `s.Clip` |
| diff line text | first letter in the tone, rest `--dm-fg2`, mono 12px | first rune in `t.OK`/`t.Bad`, remainder `t.FG2`, mono 12px |
| rail / command rows | 1px rail, 22px command rows, 16px `$` column | unchanged, no layout flattening |

Only structure was added; sizes, weights, colors and the shared renderer were
not touched.

## Solid 2 calibration

Calibrated against `web/src/components/terminal-stream/{TerminalStream.tsx,terminal-stream.css,Demo.tsx}`.
`StageProps`, `GalleryDemo` and `StageDemo` all use the settled run now: the
passing test and “Ran 3 commands” at the foot, with the log pinned to its newest
line. The old `Summary: "-"`/`PinScroll` stage is no longer used by the demo.

- Panel: `t.CardStyle()` adds the panel surface shadow/radius.
- Studio: header and foot use the off-white strip (`lane1tokens.Strip`), 28px
  copy button, 12px body padding, footer 28px line-height at 12.5px, and the
  footer mark is the 80/20 mix of `OKMark` and `OK`.
- Header: 30px copy button (28px Studio) with hover, Stop is a ghost 28px pill
  with the 12px stop glyph, status tag uses chip-fill / chip and 12px check.
- Body: entries now use unique keys (kind, command, status, duration, file and
  note text) so the two `npm test` entries both render. Notes align their icon
  in the 16px marks column. Commands draw the 2px rail (1px Blueprint), check
  marks are 12px, Exit/Stopped tags follow Blueprint's 19px uppercase tag, and
  durations are tabular.
- Folded output: the old tinted row block is gone. “Show N more lines” is the
  plain 22px button inset to the 32px output column with a rotating chevron; the
  hidden lines open in a height/opacity fold at the same 40px text column.
- Edit diffs wrap inside the panel with `--dm-add`/`--dm-del` (measured light
  `#187633`/`#c7212c`, dark `#63d998`/`#ffa9ae`) at 10% tint; the pencil sits in
  the 16px marks column; the footer mark is the local circle-check glyph.

Remaining gaps: streaming entry/line open-shut keyframes (`dm-tmxopen`), the
live header sweep and block cursor, the note shimmer, and the copy-icon swap
crossfade are not animated; the panel stays at its 420px max height rather than
growing from a short run; `PinScroll` remains as a legacy prop. The `/tmp/ref-all`
shots capture upstream mid-stream (the header tag mid-swap and the foot folded),
so the settled native frame intentionally differs there.
