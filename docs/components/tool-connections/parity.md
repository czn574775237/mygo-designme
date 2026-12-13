# Tools and connections — parity

## Upstream source

- Page: `components/tool-connections.md`.
- Settled markup: `components/tool-connections.html`, the `DM.def('tool-connections', …)` block.
- React: `packages/react/src/components/tool-connections/ToolConnections.tsx` and `tool-connections.css` in `/tmp/designme-dev`.

## Matched anchors

- Panel: 440x375 in the 1440x900 stage, 16px padding, 28px header tile, 14px/500 title, 28px row tiles, 13px names, 12px detail lines, 6px status dots; Studio header/footer strips and neutral tiles.
- Upstream demo copy is exact: Figma, GitHub, Slack, Analytics, Web search and their details, permissions and the "Read only, last 90 days" / "Any public site" lines; Google Sheets, Linear and Gmail under Connect a tool; "Just connected", "Test all", "Testing", "Reconnect", "Reconnecting", "All tools connected", "Agent cannot use it", "Agent asks first", "Agent uses it freely".
- Three-way switch on a chip track, defaulting to Ask; off rows dim the tile and name and drop the dot; error rows replace the switch with Reconnect.
- Test all is 28px and spins while `Testing`; the status line sits at the right of the foot beside Connect a tool, with a green tick when `Healthy`.
- Rows are list items; the permission switch is a group labelled "<tool> permission"; the menu has `menuitem` rows.

## Honest gaps

- Service logos are neutral 18px monogram tiles in a tinted chip, centered in the marks' 28px column, never third-party artwork. Tools without a logo use the requested local icon on an avatar-colour 28px tile, with that colour's ink.
- The knob does not slide between Off / Ask / Allow: the selected option is painted with the knob's surface and shadow, so a change lands in place.
- Test all does not ease to its new width; the spinner replaces the refresh glyph without a width animation.
- The testing status line does not shimmer, and rows do not stagger in on first paint or re-enter after Reconnect.
- Connect a tool's menu always opens below its button; the upstream flip above when there is no room is not reproduced, and no hover highlight glides between rows.
- The card grows/shrinks without the spring resize.
