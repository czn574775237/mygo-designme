# Knowledge sources — parity

## Upstream source

- Page: `components/knowledge-sources.md`.
- Settled markup: `components/knowledge-sources.html`, the `DM.def('knowledge-sources', …)` block.
- React: `packages/react/src/components/knowledge-sources/KnowledgeSources.tsx` and `knowledge-sources.css` in `/tmp/designme-dev`.

## Matched anchors

- Panel: 440x278, 16px padding, a neutral 32px header tile, 14px/500 title with a 12px status line under it, 28px source tiles, 13px names and 12px detail lines. The third demo row indexes: a small bar and "1 of 24 pages".
- Upstream demo copy is exact: Product docs, Sales playbooks, Brand book 2024.pdf, their sizes and "2m ago" / "1h ago"; "1 of 24 pages", "Add source", "No sources yet", "Add files, a website or a folder, and the agent reads them.", "Upload files", "Add a website", "Connect a folder", "Design specs" (Google Drive), "Research notes" (Notion), "Re-sync", "Remove", "All folders connected" and "example.com/docs".
- Type tiles use the upstream avatar colours for files (orange), web (blue) and folders (green); Studio substitutes its neutral tile with a hairline.
- The detail line leads with its state mark: an outlined green check for ready, clock for queued, alert for failed; indexing swaps it for a 56px bar and an "N of M pages" count.
- A failed source shows its reason in red, with its fix button and a Remove button under the row.
- Add source's website step normalises the address like upstream (no scheme, no trailing slash) and Connect a folder lists the offered folders.
- Rows are list items; the indexing bar is a progress bar with its count as the value; each row menu is named "Actions for <source>".

## Honest gaps

- The package cannot open a native file picker, so "Upload files" calls `OnUpload` and lets the host choose the files.
- The indexing count does not shimmer. The status line does not crossfade, and rows do not stagger in.
- The empty-state sketch is built from native boxes as an approximation of upstream's small list drawing.
- Add source's menu grows downwards only; the upstream upward flip when there is no room is not reproduced, and the menu's rows do not animate in one after another.
- The card grows and shrinks without the spring resize.
- New sources are the caller's: the package reports Add source, Re-sync, Remove and Fix through callbacks rather than mutating the supplied list itself.
