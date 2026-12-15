# Team memory — parity

## Upstream source

- Page: `components/team-memory.md` (behaviour, props, copy).
- Solid 2 template: `web/src/components/team-memory/{TeamMemory.tsx,team-memory.css,Demo.tsx}`.
- React: `packages/react/src/components/team-memory/TeamMemory.tsx` and `team-memory.css` in `/tmp/designme-dev` (commit `4af23ba`).

## Matched anchors

- Panel: 440x534 in the 1440x900 stage, 16px padding, flex gap 8px, card shadow (`--dm-shadow`, not the pop shadow), ombre header tile 28x28 (`--dm-pp-bg` / `--dm-pp`), 14px/500 title, 13px/1.5 body text.
- Filter: underline tabs span the card edge to edge (`margin: 0 -16px`, 16px inner padding), 32px tall, hairline under them; the selected label is `t.FG` with a 2px foreground underline; Soft/Blueprint tabs sit on the card, Studio tabs sit on `--dm-strip` with a full `--dm-line` hairline.
- List: rows reach 8px into the card padding (`margin: 0 -8px`, 424px row width), 8px padding, 12px gap, selected/rows radius `10 * rk-m`; 28x28 source tile on the content column (`margin-top: 1px`, Surface + 50% rail hairline, Studio hair), 15px brand stand-ins / 12px icons, 11.5px meta line; Edit and Forget are 24px buttons after the words (visible on hover), ending 6px outside the content edge.
- Kind colours use the measured light/dark pairs; Upstream copy is exact: the seven memories, sources, "All", "Brand", "Process", "New", "Used", "Edited by you, just now", the activity line and the `Forgot “…”` line.
- Footer: hairline above, 16px padding above, 4px margin-top; Studio is a 61px `--dm-strip` chest with 16px side padding and bottom corners, aligned on the card's columns.
- Edit saves on Enter or focus leave; Forget leaves Undo in the row's place for 4s; Learning disables the actions and shows a spinner.
- Blueprint squares every corner and uses the ring-only card shadow; Studio uses the smaller card shadow (`--dm-shadow`) rather than the shared `ShadowPops` pop shadow.

## Motion

- Source tile/header/edit state colors transition on `--dm-t-fast`/`--dm-t-out`; the edit field fades in; edited memory text and source morph (`ContentTransition`); row actions transition opacity.
- Used memories get the existing one-shot row highlight; Learning text shimmers unless `NoShimmer` is set.

## Honest gaps

- The brand marks are neutral monogram tiles, never third-party artwork, so the source reads from its initial instead of Figma's/Slack's logo. Icon sources use local glyphs.
- The filter's staggered row entrance and layout reflow (rows gliding between positions), the row's height-grow entrance, and the panel's spring grow are not ported; the list updates immediately.
- The "Used" pulse is a background transition, not upstream's 1.4s inset-grey keyframe with source lift; Blueprint's stepped pulse is not ported.
- The Undo line disappears on its timer without the 320ms leave animation.
- A learning memory keeps its Edit and Forget buttons visible (disabled at 40% opacity); upstream hides them until learning finishes.
- Editing uses a MyGo text input rather than a contenteditable span; the caret is not explicitly placed at the end, and the focus ring uses the field-line hairline.
- Soft's squircle-scaled radii are drawn as circular radii from `tokens.Theme` (`RK=1.7`), which looks slightly rounder than the upstream browser's `corner-shape:squircle`.
