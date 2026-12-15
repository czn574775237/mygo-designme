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

- The ring arc eases over 420ms, the total and per-row counts tween over
  900ms, and the warning mark wipes over the accent in 200ms (and back). The
  upstream highlight sweep, 1.06 ring lift and pill nudge are still not
  drawn.
- Opening/shutting the panel now transitions opacity and a 0.98 scale from the
  pill's corner; the grid 0fr/auto height fold is not reproduced, and the
  automatic top/bottom placement fallback is still not measured.
- Legend hover/focus dims the other bar segments (0.25 opacity) and highlights
  the hovered row; the gliding single highlight is not reproduced.
- The message fades/rises in, and Compact/Undo crossfades its label with a
  360ms opacity/width transition; the spring width measurement is not native.
- Studio's pill gradient/depth is approximated with a hairline shadow rather
  than the upstream secondary-button gradient.
