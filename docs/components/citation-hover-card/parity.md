# citation-hover-card parity

Upstream: `packages/react/src/components/citation-hover-card/{CitationHoverCard.tsx,citation-hover-card.css}`
at `bydesignme/designme-dev@4af23ba27e97c8df09dd8acde2e8dd5f71e11771`.
This checkout: `components/citation-hover-card.md` and `.html`.

## Matched anchors

| Anchor | Native |
| --- | --- |
| Paragraph copy | `Text` split on blank lines; exact upstream demo words and punctuation, 12.5px / 1.9 |
| Width | 440px passage column, centered |
| Citation chip | 12px superscript badge, 9px tabular figures, 1px side padding, raised 3px, flush to its word, `--dm-hover` → accent tint |
| Card | 290px, 16px padding, `CardStyle` surface and pop shadow, dialog role, “Source” |
| Source head | 20px mark, 6×RK radius, white or avatar ink; site 12px muted |
| Title | 13px medium |
| Quote | 12.5px / 1.55, 2px `--dm-faint` left rule, accent-tinted `Highlight` |
| Foot | 12px muted meta and “Open source” link with external mark |
| Studio | neutral chip marks with a hairline |

## Measured anchors

The source avatars are upstream anchors tokens do not expose: blue
`#126fe6`, red `#d73341`, purple `#834ff5`. Their letters are white. In
Blueprint the open citation uses `--dm-accent` at 32% (dark: `--dm-accent-mark`
at 12%); otherwise it uses `--dm-accent-bg`.

## Honest gaps

- The passage is 12.5px rather than upstream's 14px, with a 12px superscript
  badge, so the settled 440px paragraph takes three lines with “… beside it².”
  ending line two and “… update³.” ending line three.
- The card is laid out in flow under the answer rather than absolutely under
  its citation; it does not flip above when there is no room below, and it
  does not glide between citations.
- Leaving a citation keeps its card open, so the pointer can reach the card's
  link; there is no 140ms pointer-leave grace and no tap-outside dismissal.
  Escape closes it.
- Keyboard focus opens a card, but blur closes it and Enter does not move the
  focus onto the card's link. Escape closes it from inside the answer.
- `Href` is carried for parity; the native card calls `OnOpenSource` and has
  no browser tab to open.
- Studio's foot is drawn as a normal foot with a top hairline, not the full
  bleed off-white strip.
- Source mark ink is chosen by luminance rather than upstream's per-avatar
  ink tokens; the demo's blue, red and purple marks come out white.
