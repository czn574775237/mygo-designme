# comments parity

Upstream: `components/comments.md`, `components/comments.html` and
`packages/react/src/components/comments/{Comments.tsx,comments.css}` at the
pinned `bydesignme/designme-dev` commit.

## Matched anchors

- "Pricing, frame 2", pin 1, Maya's "The secondary button feels too faint next
  to the CTA." (2h, one agree), Jon's "Can we keep it outlined though?" and the
  agent's thinking mark below them. The reply field sits after the thread with
  a blue "@agent" chip at the left and a live Send button.
- Typing `@` opens the mention list over the thread; a typed or settled
  mention turns the Send button blue.
- An agent answer can carry "Kept it outlined and raised the text to #5B6472,
  which passes AA at 5.9 : 1. Want me to apply it to the other 2 frames?" with
  Apply to all / Just this one; the action test drives that state.
- Head with the blue pin glyph (no number), title, Resolved chip and the
  Resolve thread button; the pin turns green and the reply field folds away
  when resolved.
- Replies are indented on an unbroken hairline; avatars use the upstream
  avatar fills with their own ink.
- @handles are highlighted in the accent; typing `@` opens a list of matching
  people and picking one inserts the handle and returns the caret to the reply.
- Agree buttons toggle yours and the small outline chip; the chip says
  "Agree, N people, including you".
- Send is disabled while the field is empty; Enter sends. Actions replace
  themselves with a green confirmation line ("Applied to 3 frames").
- The reply row is a combobox-like field with a dimmed edge that strengthens
  on focus, and the mention list is a labelled listbox.

## Differences (not hidden)

- The thread does not ease taller as replies arrive, and the agent's words do
  not fade in word by word. A thinking agent shows the static thinking mark.
- Agree is always visible; upstream shows it on row hover or keyboard focus.
- The mention menu is chosen with the pointer or Enter on the focused field;
  the Up/Down highlight, `aria-activedescendant` and Escape dismissal are not
  implemented.
- Resolution state is local to the component; the caller does not receive a
  resolution callback.
- No 320ms input fold animation; the field is added and removed by `ui.Show`.
