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

See the calibration section below for what is closed and the few remaining differences.

## Solid 2 calibration

Calibrated against `web/src/components/citation-hover-card/{CitationHoverCard.tsx,citation-hover-card.css,Demo.tsx}`.
The settled demo opens the first source (`Open: 0`), matching Solid's Demo.

- Paragraph: 14px on 1.8 line-height (the `.dm-msg` base size), word/citation
  cells with a break before a citation so long lines wrap like inline boxes.
- Citation chip: 18px min-width and height, padding 0 5, margin 0 1 0 3,
  11px tabular figures, Blueprint square, Soft/Studio 6px × rk radius.
- Card: 290px wide, absolutely anchored 6px below its citation (and flipping
  above when there is no room) through `ui.PopoverBase`; surface, card radius and
  pop shadow. It is no longer in flow, so it overlays the answer.
- Passage highlight uses `--dm-sel` (accent 6%/9% Soft, 7%/10% Blueprint) rather
  than `--dm-accent-bg`; the quote's left rule is a 2px inset shadow so the text
  keeps its 10px padding.
- Studio foot is the full-bleed off-white strip (`--dm-strip`), 16px in and
  21px top/bottom, with the card clipped to its bottom radius.
- Hover, focus and tap open a source (only the first citation of each source is
  an anchor); leaving waits a 140ms grace, the card hover cancels it; Escape and
  an outside press dismiss through the popover layer.

Remaining gaps: moving directly from one citation to another swaps the popover
rather than gliding its box via a matched-geometry animation; the 90ms
hover-open delay is omitted; Enter/Space does not move focus onto the card's
link; `Href` still has no browser tab to open. The reference images for
Blueprint and Studio were captured with the card closed, so the native open
card (Solid's settled Demo) intentionally differs there.
