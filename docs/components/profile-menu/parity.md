# profile-menu parity

Upstream: `components/profile-menu.md`, `components/profile-menu.html` and
`packages/react/src/components/profile-menu/{ProfileMenu.tsx,profile-menu.css}`
at the pinned `bydesignme/designme-dev` commit.

## Matched anchors

- Bar: workspace tile (pb/pl/pm/pp/pr/py/pk/pt avatar fills, grey in Studio),
  workspace name, "Pricing refresh" and the Maya Kim avatar trigger.
- Menu: Maya Kim / maya@northwind.studio, the Workspaces group with Northwind,
  Acme Labs and Personal as radio items with ticks, the Theme row with
  monitor/sun/moon choices, Keyboard shortcuts with `?`, and Sign out.
- Picking a workspace updates the bar name, closes the menu and announces
  "Switched to …" through a polite live region.
- The theme pick reports `system`/`light`/`dark` and keeps the menu open.
- Keyboard shortcuts opens a card listing the four upstream shortcuts; `?` on
  the component does the same; Escape closes the menu.
- Sign out swaps the avatar for a Sign in button, which restores it.

## Differences (not hidden)

- Arrow-key navigation inside the menu, Home/End, Tab-to-close and moving the
  focus to the first item are not implemented; only Escape and `?` are.
- A click outside the menu does not close it.
- The menu opens over the bar from a right-aligned absolute panel rather than
  a measured popover; the root reserves room while it is open.
- The segmented theme pick has no sliding knob; the selected choice is drawn
  with a surface fill.
- The bar name crossfade and Studio's strip head are not reproduced.
