# Team memory — parity

## Upstream source

- Page: `components/team-memory.md` (behaviour, props, copy).
- Settled markup: `components/team-memory.html`, the `DM.def('team-memory', …)` block.
- React: `packages/react/src/components/team-memory/TeamMemory.tsx` and `team-memory.css` in the upstream checkout (`/tmp/designme-dev`).

## Matched anchors

- Panel: 440x533 in the 1440x900 stage (183px top), 16px padding, a soft peach 32px header tile (`--dm-pp` / `--dm-pp-bg`), 14px/500 title, 13px body text; Soft/Blueprint card and Studio off-white header and footer strips.
- Upstream demo copy is exact: the seven memories, their sources, "All", "Brand", "Process", "New", "Used", "Edited by you, just now", the activity "Used in 14 answers this week" and the `Forgot “…”` line.
- Kind word in the kind's colour (`--dm-pl` / `--dm-pt`, light and dark values measured in `designme.css:38-39,83-84,97-98`), in the source's mark column.
- 18px neutral monogram marks in the source column (16px icon marks), one-line titles with 53px rows and a 51px footer; New and Used tags on the accent tint; activity footer with a hairline in Soft/Blueprint and a strip in Studio.
- Edit saves on Enter or focus leave; Forget leaves Undo in the row's place for 4s; Learning disables the actions and shows a spinner.
- Filter tabs are transparent underline tabs with the selected label in the foreground colour and a 2px foreground bottom border (never the accent pill); rows are list items; Edit and Forget sit over the row and appear on hover, with names and tooltips.

## Honest gaps

- Brand marks are neutral monogram tiles, never third-party artwork, so the source is read from its letter instead of Figma's or Slack's logo. `Icon` sources (`comment`, `edit`) use local glyphs.
- The filter's staggered reflow, the row height grow and the panel's spring resize are not ported; the list updates immediately.
- A used memory gets a one-shot background transition rather than upstream's inset-grey pulse and source lift. Blueprint's stepped pulse is not ported.
- The activity line does not shimmer while `Activity.Live` is set; the learning text does, unless `NoShimmer` is set.
- The Undo line disappears on its timer without the upstream 320ms leave animation.
- The edit field does not explicitly place its caret at the end of the text the way upstream does.
- A learning memory keeps its Edit and Forget buttons visible but disabled at low opacity; upstream hides them until learning finishes.
