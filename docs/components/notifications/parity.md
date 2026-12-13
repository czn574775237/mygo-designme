# notifications parity

Upstream: `components/notifications.md`, `components/notifications.html` and
`packages/react/src/components/notifications/{Notifications.tsx,notifications.css}`
at the pinned `bydesignme/designme-dev` commit.

## Matched anchors

- "Inbox" head with the bell tile, unread count and "Mark all read"; the count
  is labelled "N unread" and hides at zero.
- Underline filter tabs All / Agent / Mentions on a hairline; the active tab
  uses the accent line and text colour.
- The four settled items: Pricing audit finished, Maya's mention, Token export
  paused at the $5 cap, and Jon's review request (read).
- Agent items show a circled status glyph on its pale tint (ok, warn, bad,
  accent, neutral); people show their initials on a pale tint of their avatar
  colour.
- Clicking a row marks it read and calls `OnOpen`; read rows show a hollow
  "Mark as unread" button.
- An empty filter shows the sketch, "Nothing here yet" and "New updates and
  mentions show up here".

## Differences (not hidden)

- New items do not drop in with the stagger, the unread count does not bump,
  and Mark all read clears the dots one after another immediately rather than
  row by row.
- Mark as unread is hidden at rest and appears on row hover or focus, matching
  upstream; without photographs, people's avatars are initials on a pale tint.
- The Studio hover highlight does not glide between rows.
- The tabs use plain buttons with selected/role semantics; Left/Right arrow
  navigation between tabs is not implemented.
