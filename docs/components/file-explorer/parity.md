# file-explorer parity

Upstream: `packages/react/src/components/file-explorer/{FileExplorer.tsx,file-explorer.css}`,
Solid 2 `web/src/components/file-explorer/{FileExplorer.tsx,file-explorer.css,Demo.tsx}`, page copy in `components/file-explorer.md` at `bydesignme/designme-dev@4af23ba`.

## Matched anchors

| Upstream | Native |
| --- | --- |
| `.dm-fxp` card: 16px padding, 8px gaps, `--dm-shadow` | local `cardStyle` (Blueprint ring only, Studio card shadow); `t.Space4`, `t.Space2` |
| Filter field: 32px, 10px inset, 12px search glyph, 13px text | same, `t.RadiusField`, inset `FieldLine` at 50%; filter toggle 28px with 12px glyph |
| Header hairline and 16px under it (Soft/Blueprint) | border bottom `alpha(t.Line, .5)`, `Space4` padding; Studio removes it |
| Only changed: 28px square, 12px filter glyph, accent tint; Studio row-on | `ToggleBase`, `t.AccentBG` / Blueprint `--dm-bp-pick` / Studio `rowOn` |
| Rows: 30px, 6px gaps, 9px left inset + 14px per level, 8px right, 12px chevron/folder/file glyphs | same; `Chevron` 12px inside 14px column, icon 12px, name 13px, letter column 14px right-aligned |
| Letters `M`/`A`/`D` 11px/500 in warn/ok/bad; folder dot 6px accent mark | same tokens (`t.Warn`, `t.OK`, `t.Bad`, `t.AccentMark`), dot square in Blueprint through `pill()` |
| Selected row tint; Blueprint `--dm-bp-pick`; Studio row-on; hover row | `Checked` + selected background use the matching fill; row corners r-sm (Studio 10px, Blueprint square) |
| Tree roles/labels: tree "Files", items expanded/selected, letters worded Modified/Added/Deleted | same |
| Empty state: card sketch with `--dm-shadow`, "No matching files", Clear filter pill | same copy; `cardShadow`; pill squares in Blueprint |
| Footer: selected path or summary under hairline; Studio strip margin-top 8px, padding 21px 16px, 61px tall, bottom corners | same; root gap 8 in Studio |
| Studio: padding 0/16/0, 10px rows and fields, off-white footer strip | same |
| Card widths and copy ("Filter files", "Only changed", "Clear filter") | exact |

## Motion

- Chevron rotation animates 90° with a Pose transition (`--dm-t`) driven by the live open/query/Only-changed signals.
- Row background/selected colors transition on `--dm-t-fast`; footer text morphs (`ContentTransition`) when the selected path and summary swap.
- Studio hover/selected fills use `--dm-row`/`--dm-row-on` so the selected row stays a step stronger.

## Honest gaps

- Reflow motion: rows that stay do not glide, rows that go do not fade and new ones do not rise with blur when the filter or Only changed changes; the visible rows change at once (the card still changes height).
- Folder fold easing: children are added/removed from the flat list at once; there is no `grid-template-rows: 1fr/0fr` height transition (the chevron does rotate).
- Last-row fade: the tree scrolls at 330px but does not paint the gradient mask over its last row while more is below.
- Thin scrollbar: the tree uses MyGo's scroll view; the 8px rail-grey thumb and Blueprint's square corners are not drawn.
- Card grow and spring resize on open/filter are not ported.
- Studio has no gliding hover highlight between rows; rows keep their hover fill.
- Icons are drawn locally at 24px viewBox and scaled to 12px; they match upstream shapes by eye, not pixel-for-pixel.
- Soft radii use circular `tokens.Theme` values; the upstream reference browser draws squircles.
