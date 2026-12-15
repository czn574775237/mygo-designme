# Knowledge sources — parity

## Upstream source

- Page: `components/knowledge-sources.md`.
- Solid 2 template: `web/src/components/knowledge-sources/{KnowledgeSources.tsx,knowledge-sources.css,Demo.tsx}`.
- React: `packages/react/src/components/knowledge-sources/KnowledgeSources.tsx` and `knowledge-sources.css` in `/tmp/designme-dev` (4af23ba).

## Matched anchors

- Panel: 440px; Soft/Blueprint 16px padding with list rows extended 8px into the padding (`margin: 0 -8px`, 424px list); Studio padding 0 with an 8px-padded list inside edge-to-edge 61px `--dm-strip` head/foot strips (16px vertical, `t.Line` hairline).
- Head: 28px header tile (12px book glyph, Soft rk-m radius / Blueprint square / Studio 10px surface + hair), 14px/500 title with 12px/18 status line under it.
- Rows: 8px padding, radius `--dm-r-in`; 28px type tile (12px glyph, avatar colour for file/web/folder; Studio neutral tile with hair + 10px radius), 13px/20 names, 12px/18 detail line with 12px state mark, 56×4 indexing bar with accent mark, failed reason wraps with 3px top-aligned alert.
- Add source / menus: 32px ghost button in Soft/Blueprint with a 28px icon column and 12px glyph, 4px top margin; Studio 28px flat secondary on the strip (gap 6, 10/12 padding, `--dm-btn2` depth/hover); foot hairline in Soft/Blueprint at 10px top, -6px bottom; empty state padded 16/16/20 (Studio 28/16/30) with card sketch using `--dm-shadow`.
- Upstream copy is exact: Product docs, Sales playbooks, Brand book 2024.pdf, sizes, "2m ago"/"1h ago", "1 of 24 pages", "Add source", "No sources yet", "Add files, a website or a folder, and the agent reads them.", upload/website/folder entries, folder names/details, "Re-sync", "Remove", "All folders connected", "example.com/docs".
- Blueprint squares all corners and uses the ring-only card shadow; Studio uses its smaller card shadow.

## Motion

- Source status/detail text morphs when a state changes (`ContentTransition`); the indexing bar width transitions on `--dm-t-fast`; row and menu colors transition with the theme durations.
- Menus animate open/close through the shared Enter/Exit transition; timer-driven indexing updates stay live.

## Honest gaps

- The indexing count does not shimmer; the status line does not crossfade; rows do not stagger in on first paint.
- A source's menu rows do not animate in one after another, and there is no Studio hover glide between source rows.
- The empty-state sketch is built from native boxes as an approximation of upstream's small list drawing.
- Add source's menu grows downwards only; the upstream upward flip when there is no room is not reproduced.
- The card grows and shrinks without the spring resize.
- New sources are the caller's: Add source, Re-sync, Remove and Fix only call back; the package does not mutate the list.
- The package cannot open a native file picker, so "Upload files" calls `OnUpload`.
- Soft radii use circular `tokens.Theme` values; the upstream reference browser draws squircles.
