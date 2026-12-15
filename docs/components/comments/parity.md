# comments parity

Upstream / Solid 2 template: `web/src/components/comments/{Comments.tsx,comments.css,Demo.tsx}`
(the calibrated template), validated against `/tmp/ref-all/comments`.

## Matched anchors

- Settled demo is Solid's `CommentsDemo`: "Pricing, frame 2", pin 1, Maya's
  "The secondary button feels too faint next to the CTA." (2h, one agree),
  Jon's "Agree. Can we keep it outlined though?" (1h), and the reply draft
  "@agent can you keep it ou" with an empty placeholder.
- 16px card padding and 16px gaps; head with the numbered accent teardrop pin
  (green/surface when resolved), title, Resolved chip only when resolved, and
  a 30px Resolve button; Studio's strip head.
- Full-colour avatars with their own ink (no photographs; initials instead),
  24px avatars and 24px name rows, 13.5px text on 20px lines in `FG` (not a
  dimmed grey).
- The reply line is one unbroken 1.5px rail under the first avatar, branching
  into each reply's avatar with a rounded corner (square in Blueprint) and
  continuing past replies that are not last.
- @handles render inline through `ui.RichText` with the accent text, a
  translucent accent background and 2px side padding; mentions inside words
  are highlighted only when they match a person's handle.
- Reaction chip (22px pill, 1px inset hairline or accent ring when yours) sits
  8px under the text; agent actions are small pills with an outlined secondary
  and accent primary; a resolution replaces them with a green-tick line that
  enters with a short rise. Agent answers fade/rise in on change.
- Reply field: 40px surface field with an inset 50% field-line that strengthens
  on focus, 13.5px input, 30px Send (5px radius in Studio, circle in Soft,
  square in Blueprint); Studio puts the field in its strip. Resolving folds
  the field away with `s.Collapse` and a base transition, hiding its border
  and gap.
- Typing `@` opens the 210px mention list upward over the thread, with 20px
  avatars, name over `@handle`, 12.6–15.3px item radii, raised surface and
  popover shadow; Up/Down wrap the highlight, Enter picks, Escape dismisses
  until the text changes again.
- Agree buttons stay hidden until row hover or focus-within; the agree chip
  toggles yours and announces "Agree, N people, including you". Send is
  disabled on an empty field; Enter sends.
- Verified against `/tmp/ref-all` (photos replaced by initials): soft-light
  1.22% → 0.82%, all themes ≤ 1.46%.

## Differences (not hidden)

- Agent text fades in as one block instead of word by word with the `dm-cmw`
  blur; the thread does not ease its height with `useGrow` as replies or words
  arrive.
- Mention highlight uses `Background`/`TextColor` bindings rather than an
  `aria-activedescendant` link; clicking outside the mention list does not
  close it.
- Resolution state stays local to the component; there is no resolution
  callback prop (upstream's `onSend` covers only sending).
- Avatars are initials on the avatar fills, not photographs, by policy.
