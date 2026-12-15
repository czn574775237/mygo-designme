# Tools and connections — parity

## Upstream source

- Page: `components/tool-connections.md`.
- Solid 2 template: `web/src/components/tool-connections/{ToolConnections.tsx,tool-connections.css,Demo.tsx}`.
- React: `packages/react/src/components/tool-connections/ToolConnections.tsx` and `tool-connections.css` in `/tmp/designme-dev` (4af23ba).

## Matched anchors

- Panel: 440px, 16px padding in Soft/Blueprint; Studio pads 0 and uses 61px `--dm-strip` head and foot bands (16px vertical padding, `t.Line` hairlines, card-radius ends); 28px header tile (12px glyph, Studio 10px radius/surface/hair), 14px/500 title.
- List: 8px/16px padding in Studio; rows 8px vertical padding, 28px marks, 13px/20 names, 12px/18 detail lines, 6px dots (square in Blueprint), Off dims tile to 50% and mutes the name.
- Marks: brand tools are neutral 11px monograms on a 28px Surface tile with a 50% line hairline (Studio hair + 10px radius), not third-party logos; icon tools use an avatar-colour 28px tile with a 12px local glyph, Studio neutral tile.
- Switch: 2px-padded chip track (`t.Chip`, Studio track ring), 24px options, 11.5px labels, selected Surface + shadow, square in Blueprint.
- Test all: 28px ghost pill in Soft/Blueprint, Studio flat secondary (`--dm-btn2-*` depth/hover, no extra border); spinner 11px while testing; status line sits right in the foot with green tick when healthy.
- Reconnect: primary pill, Studio ink primary; busy shows Reconnect ring with label Reconnecting.
- Foot: Soft/Blueprint hairline at 10px top, -6px bottom margin; Studio 61px strip with 16px padding; Connect a tool starts on the marks column, 12px glyph, 28px Studio secondary (10px left / 12px right padding, gap 6).
- Upstream copy is exact: Figma, GitHub, Slack, Analytics, Web search and details, Google Sheets, Linear, Gmail, "Just connected", "Test all", "Testing", "Reconnect", "Reconnecting", "All tools connected", permission tips.
- Blueprint squares all corners (pill helper returns 0); card shadow uses `--dm-shadow` (ring only in Blueprint, smaller Studio card shadow).

## Motion

- Row detail text morphs (`ContentTransition`) when a tool connects or its note changes; Off/Testing/time state colors transition on `--dm-t-fast`; tile opacity transitions; menu reveal uses the shared Reveal transition and hover/selection colors animate.
- Reconnect/Test all text and spinner swap without layout jump; the timer-driven Testing spinner still runs while the test is live.

## Honest gaps

- The permission knob does not slide between Off / Ask / Allow: the selected option is painted with the knob's surface and shadow, so a change lands in place.
- Test all does not ease to its new width; the spinner replaces the refresh glyph without a width animation.
- The testing status line does not shimmer, and rows do not stagger in on first paint or re-enter after Reconnect (static captures stay settled).
- Connect a tool's menu always opens below its button; the upstream flip above when there is no room is not reproduced, and rows do not animate in one after another or carry a Studio hover glide.
- The card grows/shrinks without the spring resize.
- The menu and empty states use local neutral glyphs; upstream brand artwork is deliberately not copied.
- Soft radii use circular `tokens.Theme` values; the upstream reference browser draws squircles.
