# notifications parity

Upstream / Solid 2 template: `web/src/components/notifications/{Notifications.tsx,notifications.css,Demo.tsx}`
(the calibrated template), validated against `/tmp/ref-all/notifications`.

## Matched anchors

- 16px card padding, 8px row-gap structure; "Inbox" head with a 30px bell tile
  (14px glyph; Studio strip with a hairline tile), 14px title, 20px accent
  unread count pill labelled "N unread", and a ghost small "Mark all read"
  button whose hover box reaches into the padding.
- Underline tabs All / Agent / Mentions with 16px gaps, 13px text on 32px
  buttons, an edge-to-edge half-line border, and a 2px bottom indicator under
  the active label. Left/Right arrows move between tabs and focus the next tab
  (wrapping).
- 30px tiles/avatars: agent icons on the status tint with status text colours
  (`OK`/`Warn`/`Bad`, accent, neutral); people use the full avatar fill and
  their ink. Rows are 52px: 8px padding, 12px gaps, 13px/19px copy with a
  500-weight subject, 11.5px time with 2px top room.
- Read rows keep their colours; only the unread dot (7px accent mark) goes,
  via a 300ms scale + opacity transition. A read row shows the hollow 7px
  "Mark as unread" button on hover or focus-within, positioned over the dot's
  slot (24px hit box).
- Mark all read clears dots one row after another, 50ms apart.
- Rows enter with a 40ms stagger, opacity + 6px rise, with blur in Blueprint
  and Soft and no blur in Studio.
- Empty filter shows the 136×70 list sketch card (hairline in Blueprint),
  "Nothing here yet" and the muted detail line.
- Verified against `/tmp/ref-all` (photos replaced by initials): soft-light
  1.57% → 0.69%, soft-dark 3.06% → 0.93%, all themes ≤ 1.57%.

## Differences (not hidden)

- The active-tab underline is drawn per tab and fades rather than sliding
  between measured tab positions; it has no width/position transition.
- The unread count does not bump (scale 1.3 keyframe) when a new item arrives.
- The card does not ease its height (`useGrow`) as filters or items change.
- Studio's single hover highlight does not glide from row to row; rows use a
  per-row background transition.
- Avatars are initials on the avatar colours, not photographs, by policy.
