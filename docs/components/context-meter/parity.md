# context-meter parity

Upstream: `packages/react/src/components/context-meter/{ContextMeter.tsx,context-meter.css}`
and `components/context-meter.{md,html}` in `bydesignme/designme-dev`.

## Matched anchors

- 32px pill with a 20px ring, `Context, N% used` label, panel max width 340,
  16px content inset, `In context` head, 8px rail split by kind, legend rows
  with swatch, label and value, message line and 28px Compact/Undo pill.
- Default palette: accent mark, `#7c4dff` (dark `#9b7bff`), `#00a2bf` (dark
  `#22cce8`) and the neutral muted colour.
- Warning at 85%: ring and arc in `WarnMark`, warning notice with tint and
  warning sign; a done line uses the green check.
- Busy state: spinner and "Compacting…" replace the button; the hint becomes
  `BusyHint`.
- Accessibility: expanded pill, labelled region, status message, and per-part
  items on tooltips.
- Studio: round card, off-white head and foot strips, 6px bar, strip-aligned
  Compact button. Blueprint: square pill and button.

## Honest gaps

- The ring is painted with a conic gradient. The upstream highlight sweep,
  1.06 lift and nudge, the warning colour wipe, and the counting numbers are
  not animated; values change at once.
- Opening and shutting the panel does not ease its height or scale from the
  pill; the panel appears or disappears. The automatic top/bottom placement
  fallback is not measured.
- The legend hover glides and dims the other bars only through the native row
  hover; the moving highlight and share highlight are not reproduced.
- The message does not open with a height transition, and Compact does not
  ease to its new word width.
- Studio's pill gradient/depth is approximated with a hairline shadow rather
  than the upstream secondary-button gradient.
