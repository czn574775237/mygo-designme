# banner parity

Upstream: `components/banner.md`, `components/banner.html` and
`packages/react/src/components/banner/{Banner.tsx,banner.css}` at the pinned
`bydesignme/designme-dev` commit.

## Matched anchors

- Region labelled "Announcement"; eyebrow, title, description and action copy
  from the settled demo ("New", "Memory that carries across threads", …,
  "Turn on memory", "What it keeps").
- Seven tones: accent tint of `tokens.Accent`, neutral `Chip`, blue/violet/
  green/amber from the tag palette, warning from `WarnBg`/`WarnMark` with the
  filled warning sign. Tints are mixed onto `Theme.Surface` at 10% (light) and
  14% (dark).
- Four drawings keep upstream's isometric composition, a dashed floor and a
  hairline weight. They are drawn locally; no DesignMe artwork is copied.
- Primary button rules: white with the text colour on coloured banners in
  light mode, accent in dark mode, accent on neutral, warning tint on warning.
  Blueprint squares every radius and adds a 1px edge in the tint's colour;
  Studio uses its 22px card radius.
- Dismiss is a real button labelled "Dismiss"; after it, a quiet
  "Banner dismissed" line keeps the place with an Undo button.

## Differences (not hidden)

- The drawings do not draw themselves in, do not pull apart under the pointer
  and switch instantly: no keyframe strokes or parallax. The settled state is
  the complete drawing.
- The stacked mode uses the narrow layout directly rather than a measured
  container query; the wide mode keeps the right-side drawing at its fixed
  240×160 size.
- Dismiss closes immediately rather than playing out over 320ms; the undo line
  is not height-matched to the dismissed card.
- Text does not crossfade when the eyebrow, title or description changes; the
  props are static and changes rebuild the component.
- The gallery demo leaves out the close button, matching the settled upstream
  card.
