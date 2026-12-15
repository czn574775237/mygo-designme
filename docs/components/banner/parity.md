# banner parity

Upstream / Solid 2 template: `web/src/components/banner/{Banner.tsx,art.tsx,banner.css,Demo.tsx}`
(the calibrated template), validated against `/tmp/ref-all/banner`.

## Matched anchors

- Region labelled "Announcement"; eyebrow, title, description and action copy
  from the settled demo ("New", "Memory that carries across threads", …,
  "Turn on memory", "What it keeps").
- Narrow layout under 480px (the gallery's 440 card): the drawing becomes a
  128px strip across the top, masked opaque to 104px and fading out at 128px;
  the 240×160 drawing is placed at x -3, box top -12, scaled 0.72 around its
  left centre; the words sit 124px from the top and 24px from the other edges.
  The settled card is 280px tall at 440 wide.
- Wide layout: the drawing stays 240×160 on the right, cropped by a 42%-wide
  (max 300px) area and faded in from the text's side across 32px; the text
  clears the art.
- Seven tones: accent tint of `tokens.Accent`, neutral `Chip`, blue/violet/
  green/amber from the tag palette, warning from `WarnBg`/`WarnMark`. Tints are
  mixed onto `Theme.Surface` at 10% (light) and 14% (dark), except Blueprint's
  accent: 20% in light and 9% in dark, as in the template.
- Blueprint squares the card and buttons, adds an inset 1px edge in the tint's
  colour, and sets the eyebrow to 11px uppercase with .06em tracking. Studio
  uses its 22px card radius; its dark coloured-banner primary is the ink
  button, which alone presses (scale .97).
- Primary is the small pill (28px high, 11px side padding, 12.5px): white with
  a hairline in light mode on coloured banners, accent in dark, accent on
  neutral, warning tint on warning; no press shrink except Studio dark.
  Secondary is the 28px underlined link with a 35% decoration colour that
  deepens on hover.
- Warning eyebrow draws the filled warning triangle in `WarnMark` with a
  surface-coloured cutout (two monochrome icon layers).
- Dismiss is a real button labelled "Dismiss"; after it, a quiet
  "Banner dismissed" line keeps the place with an Undo button.
- Dismiss starts a 320ms leave transition (opacity and -6px rise), then swaps
  to the undo line while holding the estimated card height (280 stacked /
  176 wide). The undo line enters with a short rise.

## Differences (not hidden)

- The four drawings are local simplified isometric sketches, not copies of
  upstream artwork; their ink bounds and stroke weights approximate the
  upstream drawings rather than matching every path.
- The drawing does not draw itself in line by line on mount (static demos stay
  settled); under the pointer it pulls apart as a whole (small scale and
  -2.5px rise) rather than per-part depth offsets.
- The undo line holds an estimated height rather than the measured card
  height, so unusual copy lengths can move content below when dismissed.
- The blue, violet, green and amber tag colours use the measured upstream
  palette; only the four drawings are local.
- Text does not crossfade when eyebrow/title/description props change; the
  props are static and changes rebuild the component.
- The gallery demo leaves out the close button, matching the settled card.
- Verified against `/tmp/ref-all`: blueprint-light 9.38% → 0.82%, all six
  themes ≤ 0.82% at threshold 16.
