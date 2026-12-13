# command-palette parity

Upstream: `packages/react/src/components/command-palette/{CommandPalette.tsx,command-palette.css}`
at `bydesignme/designme-dev@4af23ba27e97c8df09dd8acde2e8dd5f71e11771`.
Behavioural reference: `components/command-palette.md` and the settled demo
data in its example; markup reference: `components/command-palette.html`.

## Matched anchors

| Anchor | Upstream | Native |
| --- | --- | --- |
| Panel | 440px stage, 1px pop shadow, card radius, 16px content inset | 440px fixed card, `CardStyle`, `RadiusCard`, 16px padding; glass inset 21px as upstream's 16px + 5px margin |
| Search row | 12/16px padding, hairline under it, 24px glass column | same, `t.Line` at 50% |
| Rows | 36px tall, 10px gap, 10px radius (Studio: card radius minus 8) | same |
| Tiles | 24px, 7px radius, tone ink/fill; Studio chip grey | same; Studio selection turns a tile white |
| Group heading | 11.5px muted | same |
| Hint | 12.5px muted, `FG2` on the highlighted row | same |
| Keys | 11px, 1px 5px padding, tiny radius | same; Studio chips on the surface |
| Ask row | accent tile, "Ask the agent" + `“query”`, Enter on highlight | same; Studio ink tile |
| Footer | 16px, hairline above, dot + result at the left, `↑ ↓ move`, `↵ run` | same; Studio off-white foot strip |
| List height | content height, max 236px (226 Studio) | computed from rows/headings, same caps, scrolls |
| Mark | query run in accent (Studio `FG`, 500) | same |
| Filter | letters in order anywhere | same subsequence rule |
| Empty query | no ask row | same |
| Row pitch | 36px rows with the demo page's 2px spacing (38px pitch) | same |
| Edge | last row fades over 32px while more wait below | same gradient overlay |
| Card | 440×336, centred in a 1440×900 stage at y=282 | same measured bounds |

## Honest gaps

- Icons are package-local 16px paths. The demo's Figma file icon is drawn as a
  neutral frame (`frame`), not the Figma brand mark.
- The highlight snaps between rows; upstream glides it and reflows rows with a
  blur/rise entrance. Key chips dip by swapping to `Press` for 140ms.
- Hovering a row does not move the highlight (only ↑/↓ do); upstream sets it on
  pointer enter.
- The list height changes instantly; upstream eases the box to its new height.
- The edge fade is a 32px gradient of the surface drawn over the list, not a
  CSS mask; a row under it keeps its top part tappable.
- `role="listbox"`/`option` and `aria-activedescendant` have no mygo beta.12
  equivalents; rows are labelled buttons.
- Studio's footer key chips use the surface fill and hairline; the measured
  `.dm-kbd.dm-kp` press fill is approximated with `Press`.
