# context-menu parity

Upstream: `components/context-menu.md`, `components/context-menu.html` and
`packages/react/src/components/context-menu/{ContextMenu.tsx,context-menu.css}`
at the pinned `bydesignme/designme-dev` commit.

## Matched anchors

- The agent reply: a four-dot mark on a pale accent tile, "Agent", "2:14 pm",
  the settled paragraph, a Pinned chip and the action note with a green tick.
- Menu items and copy: Copy text ⌘C, Quote in reply R, Pin to thread P,
  Ask the agent with Explain / Summarise / Rewrite shorter, Follow replies
  (checkable), and Delete reply ⌫ with a second "Press again to delete" press.
- Opening at the pointer on a right-click, clamped inside the 440px card, and
  at the reply's corner with Shift+F10 or the Menu key.
- Ask the agent opens a second menu; choosing an answer shows the matching
  title and text under the reply.
- Copy and Quote notes, the Pinned chip, delete with Undo, and `OnSelect` for
  every choice.
- Menus are `RoleMenu` with menu item roles; the checkable item uses
  `RoleMenuItemCheckBox` and a checked state.

## Differences (not hidden)

- Long-press on touch is not handled.
- Up/Down/Home/End movement, letter typeahead and Left/Escape focus return
  inside the menus are not implemented; Escape on the component closes them.
- Clicking outside does not close the menu.
- The submenu sits at a fixed offset beside the main menu rather than being
  measured against the row; it flips left when there is no room.
- Pin's row label does not become "Unpin"; the Pinned chip still toggles.
- The agent's answer appears complete instead of streaming, and the reply does
  not grow or shrink with an animation when it is deleted or restored.
