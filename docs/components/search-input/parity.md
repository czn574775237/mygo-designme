# search-input parity

Upstream/Solid 2 template:
`web/src/components/search-input/{SearchInput.tsx,search-input.css,Demo.tsx}`
and `designme.css` at `bydesignme/designme-dev@4af23ba27e97c8df09dd8acde2e8dd5f71e11771`.

## Matched anchors

- 320px `--dm-field-w`, `FieldH` (40px) field, `RadiusField`; 50% `FieldLine`
  inset edge that steps up to 50% `FieldLineStrong` while focused or open.
- Inherited 14px/1.5 text; 12px inset ends, 8px gap, 12px magnifier, 24px
  scope chip in `AccentBG`/`AccentFG` with a 20px remove button, 11px `⌘K`
  chip (Chip fill, Soft uses Hover = `--dm-chip-fill`), 24px clear button.
- Default matching: whole search or a word longer than two letters, with
  upstream's `STOP` list, tested against `Label`.
- Rows: full-width and left-aligned, icon 12px in (6px panel padding + 6px
  row padding) and the words 8px after it, 7/8/7/6 padding, no gap between
  rows, 6px inner radius (`RadiusField-4`, Studio `-6`), `Row` hover and
  highlight, 12px muted icon and source, accent medium match. The group
  heading has 8/8/4/6 padding.
- Answer: spark in `AccentMark` (Studio muted), 13px/1.5 FG text, hairline
  under it; Studio's `#fafafa`/`#181818` head strip with the list's top radii.
- List: 6px under the field, as wide as it, `Raised` surface, `RadiusField`,
  pop shadow and a reveal transition on mount.
- The settled Solid demo is the typed `why did pr` query with the list open,
  which shows the no-matches message; recent searches, results, answers and
  source filters are covered by the interaction test.
- Demo copy: placeholder "Search frames, files and docs", shortcut `⌘K`,
  "Recent", "Results", "Filter by source", "No matches. Press Enter to ask the
  agent", and the seven Figma/Notion/GitHub items and the Sep 18 answer.

## Honest gaps

- The list always opens down. Upstream flips it over the field when the window
  has no room below and keeps that side while open.
- The list's height animation, the one-time reflow of rows and the fade-in of
  each answer word are not reproduced; the answer is one static text and
  closing removes the list immediately while opening reveals it.
- The stage is not centred as one block while the list opens, and a click
  outside does not lower the box (blur does; rows call `KeepFocus`).
- Studio's hover glide is replaced by per-row `Row` fills.
- `Highlight` is exposed as a signal; `aria-activedescendant` has no native
  equivalent, so selection is announced through `RoleOption.Selected`.
- Icons for search, spark, code, Figma, file-text and history are drawn
  locally; `frame`/`file`/`clock`/`x` come from `internal/glyphs`.
