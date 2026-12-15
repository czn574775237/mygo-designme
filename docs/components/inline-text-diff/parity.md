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

## Solid 2 calibration

Calibrated against `web/src/components/inline-text-diff/{InlineTextDiff.tsx,inline-text-diff.css,Demo.tsx}`.
The body copy uses the exact 14px × 1.8 = 25.2px line box (soft-light mismatch
1.51% → 1.34%, soft-dark 1.56% → 1.36%, blueprint-light 1.78% → 1.59%); the
Studio light number rose slightly (1.40% → 1.43%) from the wider 25.2px line
spacing on its slightly different reference rasterization. The toolbar's 0.96
scale entrance now also animates its exit over 120ms.

Remaining gaps: the toolbar is still a slot under the copy inside the card,
not an absolutely positioned popover under the edit's last line (flipping above
when the stage has no room), so opening it still pushes the card height; click
outside close, focus return, arrow-key navigation between Accept/Reject, and the
theme-surface exclamation ink inside the warning sign remain as noted above.
