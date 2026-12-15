# command-palette parity

## Upstream source

- Solid 2 template: `web/src/components/command-palette/{CommandPalette.tsx,command-palette.css,Demo.tsx}`.
- React: `packages/react/src/components/command-palette/{CommandPalette.tsx,command-palette.css}`, page copy in `components/command-palette.md` at `/tmp/designme-dev` (4af23ba).

## Matched anchors

| Anchor | Upstream | Native |
| --- | --- | --- |
| Panel | 440px, card radius (Blueprint square), 16px inset, pop shadow | `CardStyle`, 440px fixed; list as tall as its content, max 236px (Studio 226px) |
| Search row | 12/16px padding, hairline under, 24px glass column, 14px input | same; input `MinHeight(24)` so the row is 48px |
| Rows | 36px tall, 2px gap only between adjacent rows, 10×rk-m radius (Studio card-8) | same; first row after a heading has no margin; 424px row width |
| Tiles | 24px, 7×rk-m radius (Blueprint square), tone ink/fill; Studio chip with hairline and Surface on selected | same; local 12px glyphs |
| Selected icon | Soft scales the tile 1.06; Blueprint/Studio do not | reactive `Scale`, `--dm-t-fast` pose transition |
| Highlight | one absolute row-height fill, glides on `--dm-t-glide` spring; Studio uses the fast curve | single absolute Box with reactive `Top` + `Transition{Position,Colors}` on the glide token |
| Hover | pointer enter moves the highlight | `OnHover` sets the same highlight index |
| Hint/mark | 12.5px muted → `FG2` on highlight; query run in accent (Studio `FG`, 500) | reactive colors; same subsequence marking |
| Keys | 11px chips on `--dm-chip-fill` (Soft/Blueprint hover grey, Studio chip), highlighted row chips Surface; Blueprint 1px inset hairline; Studio footer chips Surface + hair | same |
| Pressed keys | ↑/↓/↩/esc dip 1px and take press fill for 140ms | reactive `Y` + press/row-on fill, `Pose/Colors` fast transition |
| Ask row | accent tile, "Ask the agent" + `“query”`, right-aligned `↵` fading in on highlight | always laid out, `Opacity` transitions with the row highlight; Studio ink tile |
| Footer | 16px padding, hairline, dot + status left, `↑ ↓ move`, `↵ run`; Studio 61px `--dm-strip` padding 8/16 | same; 51px min-height in Soft/Blueprint, 61px in Studio |
| Empty query | no ask row; list scrolls, 32px bottom fade | same computed height; fade overlay |
| Demo | Solid 2 settled state: `defaultQuery="tok"` filtered to Export tokens + Ask row | `StageProps` uses `Query: "tok"`, `NoMotion: true` |

## Motion

- The highlight glides on `--dm-t-glide` (`Transition{Position,Colors}`) and snaps in Blueprint quickly via the theme curve; hover and arrow keys share it.
- List height eases with `Transition{Height}` when the query changes; Soft selected tiles scale; key caps dip; the Ask row's Enter chip fades.
- `NoMotion` keeps the spin/dip still for static captures.

## Honest gaps

- Row reflow (rows gliding to new positions, blur/rise entrance and fading ghosts when the list changes) is not ported; the new list appears at once and the box eases its height.
- The edge fade is a 32px gradient overlay rather than a CSS mask, so a row under it keeps its top part tappable.
- The active-row press deepens the highlight to `--dm-row-press` upstream via `:has(:active)`; the native highlight only changes with selection (clicking still runs the row).
- `role="listbox"`/`option` and `aria-activedescendant` have no MyGo beta.13 equivalent; rows are labelled buttons.
- Icons are package-local 16px paths; the Figma file icon is a neutral frame, not the brand mark.
- Studio's Ask tile is a flat ink fill rather than the two-stop `--dm-btn-1/2` gradient (no shared gradient token).
- `/tmp/ref-all/command-palette` is inconsistent across themes: Soft captures a mid-height-transition "tok" state (taller than settled) while Blueprint/Studio capture the empty query; the Solid 2 settled Demo is "tok", so Soft/soft-dark match and Blueprint/Studio intentionally differ from those stale frames.
