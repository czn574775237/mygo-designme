# file-explorer parity

Upstream: `packages/react/src/components/file-explorer/{FileExplorer.tsx,file-explorer.css}`,
the page copy in `components/file-explorer.md` and the settled markup in
`components/file-explorer.html`, at `bydesignme/designme-dev` (pinned commit
in `reference/upstream/provenance.json`).

## Matched anchors

| Upstream | Native |
| --- | --- |
| `.dm-fxp` card: 16px padding, 8px gaps | `t.Space4`, `t.Space2` |
| Filter field: 32px, 10px inset, search glyph, 13px text | same, `t.RadiusField`, inset `FieldLine` at 50% |
| Header hairline, 16px under it (Soft/Blueprint) | border bottom `alpha(t.Line, .5)`, `Space4` padding |
| Only changed: 28px square, filter glyph, accent tint when pressed | `ToggleBase`, 28px, `t.AccentBG` / `t.AccentFG` |
| Rows: 30px, 6px gaps, 9px left inset + 14px per level, 8px right | same |
| Chevron 14px, folder/file icon 16px, name 13px, 14px letter column | same; `Deleted` names struck through and muted |
| Letters `M`/`A`/`D` in warn/ok/bad; folder dot 6px in the accent mark | same tokens (`t.Warn`, `t.OK`, `t.Bad`, `t.AccentMark`) |
| Selected row accent tint; Studio row fill | `t.AccentBG` (Studio `t.Hover`), `t.FG` text |
| Tree role/labels: tree "Files", items with expanded/selected, letters worded Modified/Added/Deleted | same |
| Empty state: small card sketch, "No matching files", `Nothing in the project is called “…”.`, Clear filter pill | same copy; the sketch is three ghost rows |
| Footer: selected path or summary under a hairline; Studio foot strip | same with `lane1tokens.Strip` |
| Studio: 10px rows and fields, 16px content, foot strip | same |
| Card widths and copy ("Filter files", "Only changed", "Clear filter") | exact |

`Demo`/`StageProps` reproduce the demo tree exactly: 6 changed files
(PlanCard.tsx M, PriceTag.tsx A, LegacyCTA.tsx D, tokens.css M,
pricing.mdx M, og-pricing.png A).

## Honest gaps

- **Reflow motion.** Upstream glides rows that stay, fades rows that go and
  lifts new ones in when the filter or Only changed changes. The port rebuilds
  the visible rows at once (the card still changes height).
- **Folder fold easing.** The children are added and removed from the flat
  list at once; there is no 1fr/0fr height transition.
- **Last-row fade.** The tree scrolls at 330px but does not paint the
  gradient mask over its last row while more is below.
- **Thin scrollbar.** The tree uses MyGo's scroll view; the 8px rail-grey
  thumb and Blueprint's square corners are not drawn.
- **Footer crossfade.** Selected path and summary swap without the 200ms
  crossfade.
- **Blueprint selection.** Upstream uses `--dm-bp-pick`, a lime-tuned tint not
  exposed by `tokens.Theme`; the port uses `t.AccentBG`.
- **Studio hover glide.** No highlight glides from row to row; rows keep a
  plain hover fill.
- **Icons.** Search, filter, chevron, folder, file, image, code and palette
  are drawn locally at 24px; they match upstream's shapes by eye, not
  pixel-for-pixel.
