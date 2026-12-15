# context-menu parity

Upstream / Solid 2 template: `web/src/components/context-menu/{ContextMenu.tsx,context-menu.css,Demo.tsx}`
(the calibrated template), validated against `/tmp/ref-all/context-menu`.

## Matched anchors

- Reply card: 16px padding, 8px gaps, 13.5px body on 21px lines; panel
  surface/radius/shadow with open-menu chip fill (3% FG in Studio); 22px
  accent-tinted spark tile, Agent 13/500 and 2:14 pm 12 muted on one baseline.
- Confirmation line (Copied, Quoted, Following replies) uses a green tick and
  muted 12px words at the head's right; pinning shows a plain 12px "Pinned"
  icon + label (no chip) and the pin row's label becomes "Unpin"; pinning and
  deleting do not put a visible line on the head.
- Raised menu popovers: 6px padding, 220px main / 180px submenu, popover
  radius and shadow, 7px × 8px rows with 10px gaps, 12.6–15.3px row radii,
  shortcut/chevron/check at the right. The submenu overlaps the main menu by
  4px and aligns its first row with the Ask row (estimated at 113.5px).
- Asking the agent after a 900ms pause writes the answer word by word every
  55ms under a 12px muted label ("Writing a summary" while busy, then the
  answer's title) with a 13px/20 body; the label icon is accent in Soft and
  Blueprint, grey in Studio. Menus and results fade/scale or rise in and out.
- Delete asks a second press; the row takes the danger tint (`BadBg`, or the
  row fill in Studio); deleting swaps to a centred muted "Reply deleted" + Undo
  ghost row that enters with a rise.
- Opening at the pointer clamped inside the 440px card, Shift+F10 / Menu key at
  the reply's corner, Escape closing, and `OnSelect` for every choice,
  including submenu items.
- Verified against `/tmp/ref-all`: all themes ≤ 1.02% (soft-light 0.78%,
  soft-dark 0.79%).

## Differences (not hidden)

- Long-press on touch is not handled; clicking outside does not close the menu.
- Up/Down/Home/End movement, letter typeahead, Left/Escape focus return inside
  the menus and focusing the first item on keyed open are not implemented.
- The submenu's vertical alignment uses a computed row offset rather than
  measuring the Ask row; resized rows would drift.
- The answer streams word by word in place via a text content transition; the
  card does not ease its height as it grows, and words do not individually
  blur/fade like `dm-tkword`.
- Delete and restore swap immediately (with enter rise) rather than easing
  height; menus scale/fade without the template's blur filter.
