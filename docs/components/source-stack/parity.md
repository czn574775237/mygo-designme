# source-stack parity

Upstream: `packages/react/src/components/source-stack/{SourceStack.tsx,source-stack.css}`
at `bydesignme/designme-dev@4af23ba27e97c8df09dd8acde2e8dd5f71e11771`.
This checkout: `components/source-stack.md` and `.html`.

## Matched anchors

| Anchor | Native |
| --- | --- |
| Answer | 14px / 1.6, 440px column, centered |
| Pill | 30px, 4/0 padding 6 left / 10 right, pill radius, 12.5px, chip fill |
| Marks | first four, 18px circles, 9px letters; Studio neutral chip |
| Count | exact “1 source” / “8 sources” wording |
| Chips | 24px, 12px, pill radius; All, Web, Files, Figma |
| Rows | 22px mark, 13px title, 12px muted host, 7/6 padding |
| Relevance | 36×4 track with accent mark, meter role and “Relevance N%” tooltip |
| Open | 24px icon button, “Open source”, ext glyph, 50% until the row is hovered |

## Measured anchors

Avatar fills are upstream anchors tokens do not expose: blue `#126fe6`, red
`#d73341`, green `#27cf86`, purple `#834ff5`, pink `#cf3288`, cyan `#28c9d8`,
yellow `#e9ac1a`. Mark ink is chosen by luminance: white above the threshold,
near-black below, which matches those seven upstream ink pairs. Studio's
`--dm-row-on` (`rgba(0,0,0,.065)` light, `rgba(255,255,255,.12)` dark) is not
a theme field.

## Honest gaps

- The list does not reflow, stagger, glide or ease to its new height when the
  filter changes; rows swap in place.
- Only one hover highlight exists at a time; there is no highlight that glides
  between rows.
- Studio's filter chips use the selected surface fill and a hairline ring, not
  the stacked inset overlay.
- Rows are not clipped to overflow while changing height, and the relevance
  bar does not animate from zero.
- Marks use luminance for their ink rather than per-avatar ink tokens.
