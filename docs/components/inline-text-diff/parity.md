# inline-text-diff parity

Upstream: `packages/react/src/components/inline-text-diff/{InlineTextDiff.tsx,inline-text-diff.css}`
at `bydesignme/designme-dev@4af23ba27e97c8df09dd8acde2e8dd5f71e11771`.
Demo copy: `components/inline-text-diff.md` and `components/inline-text-diff.html`.

## Matched anchors

| Element | Upstream | Native |
| --- | --- | --- |
| Card | 440px max width, 16px padding, panel radius, 12px gap | 440px, 16px padding, `t.CardStyle()`, 12px gap |
| Title | 14px / 500 | `tokens.Font(t, 500)`, 14px / 20px |
| Status | 13px muted, single line | same, ellipsis via `MaxLines(1)` |
| Header buttons | 28px ghost and primary pills | same; Studio ink primary |
| Body copy | 14px / 1.8 | 14px, 25px fixed line |
| Removed words | `t.Bad` on `t.BadBg`, struck with the bright mark | same colours, `Strikethrough(true)` |
| Added words | `t.OK` on `t.OKBg`; unsure on `t.Warn` / `t.WarnBg` | same |
| Open edit | `t.Hover` fill (Studio `row-on`) | `t.Hover`; Studio `fg @ 6.5%` light / `12%` dark |
| Toolbar | raised, `--dm-r-in`, pop shadow, 8px padding, max 260px | `t.Raised`, `t.RadiusIn` (Studio card), token pop shadow, 260px |
| Warning notice | warn tint, filled sign in the mark orange, note 12.5 / 18 | `Mix(WarnBg, Surface, 45%)`, local filled sign, 12.5 / 18 |
| Footer | 13px, green mark tick, 50% hairline; Studio strip | same; Studio 21px strip with bottom card radii |

Counting copy is upstream's: `N edits to review`, `N of M left`,
`A accepted, R rejected`, and the demo's `Saved to Pricing v4`.

## Honest gaps

- The toolbar is a slot under the copy inside the card, not an absolutely
  positioned popover under the edit's last line (or above its first when the
  stage has no room). It therefore pushes the card's end line down while open.
- The popover's measured placement, click-outside close and focus return are
  not ported. Escape closes it; each edit is a focusable button.
- Arrow keys between Accept and Reject in the toolbar are not implemented.
- Each edit is a `ui.Spans` run inside the paragraph with role `button`; it
  flows and wraps with the copy like upstream's inline boxes. Its accessible
  role is button, but it is a rich-text run rather than a `ui.ButtonBase`.
- The card's grow/shrink animation on opening and deciding is approximated by
  the root height transition; the toolbar plays a 0.96 scale entrance.
- The warning sign's exclamation is white rather than the theme surface, so
  the locally drawn SVG needs no per-theme reparse.
