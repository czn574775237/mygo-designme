# profile-menu parity

Upstream / Solid 2 template: `web/src/components/profile-menu/{ProfileMenu.tsx,profile-menu.css,Demo.tsx}`
(the calibrated template), validated against `/tmp/ref-all/profile-menu`.

## Matched anchors

- 400px centred root that always reserves room for its menu below the bar
  (446px for the three-workspace demo, +52px per extra workspace), so the bar
  stays at the top of the reserved area as the menu opens and closes, matching
  the template's settled bar position.
- Bar: 64px min height, 16px padding, 28px workspace tile (avatar fills; grey
  with a hairline in Studio), workspace name (13.5/18, 500) and "Pricing
  refresh" (12/16 muted). The avatar trigger is 32px high, 26px avatar, 12px
  chevron that rotates 180° with the base transition; hover/open fill is 5%
  FG over surface. The workspace name uses a content crossfade when it
  changes.
- Menu: 256px raised popover aligned to the content's right edge at 70px from
  the root top, 6px padding, template popover radius/shadow; scale .98 + 6px
  rise enter and fade/rise exit. The signed-in row has a 32px avatar and
  13.5/12 text.
- Workspace rows: 7px × 8px padding, 10px gaps, 24px tiles, name 13 + detail
  12 muted, 15.3px radius in Soft / 12.6px in Studio / square in Blueprint;
  the picked row shows its tick (no selection fill), and its name takes the
  medium weight.
- Theme row: moon icon, label, and a three-way icon track with a 32×24 knob
  that slides on a base-duration position transition (`left = 2 + index*32`).
- Keyboard shortcuts row with `?` key cap; Sign out row; separators at 4px
  vertical / 2px side margins.
- Shortcuts card under the bar folds with `s.Collapse` + base Size/Opacity
  transition; 16px padding, four shortcut rows with 88px key columns, Studio
  strip head with a 28px close button 16px from the edges.
- Escape closes the menu, `?` while the component is focused toggles the
  shortcuts card, workspace/theme/sign-out changes update a polite SR-only
  status line.
- Verified against `/tmp/ref-all`: offset -195px → 0; all themes ≤ 0.34%.

## Differences (not hidden)

- The reserved room uses a deterministic estimate from the workspace count
  instead of measuring the popover at runtime.
- Arrow-key navigation through menu rows, Home/End, Tab-to-close and moving
  focus to the first item are not implemented; only Escape and `?` are
  handled at the root.
- Clicking outside the menu does not close it.
- The theme knob position is derived from the fixed 32px segments rather than
  measured button positions; resizing button widths would need measurement.
- Sign-in/out swaps the trigger without a height animation; the shortcuts card
  fold uses local collapse animation rather than a measured grid row fade.
