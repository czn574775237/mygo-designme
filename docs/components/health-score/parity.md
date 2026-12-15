# health-score parity

Upstream/Solid 2 template:
`packages/react/src/components/health-score/{HealthScore.tsx,health-score.css}`
and `web/src/components/health-score/{HealthScore.tsx,Demo.tsx}` in
`bydesignme/designme-dev`.

## Matched anchors

- Demo copy and data: Granite Peak Systems, Fernway Travel and Tidewell Energy
  with their segments, all four factors, figures, units, summaries, detail
  lines, points, suggestions, done text and done labels.
- Score arithmetic: factors sum unless `Score` is passed; bands 70/50;
  verdicts Healthy, Watch, At risk; change reads `+` / `−` with a true minus
  (`−13 in 30 days`).
- Header: 44px ring with a 4px track, score inside, verdict, the
  `Account health, 2 of 4 on track` line and the change on the verdict's
  baseline; 440px panel, 16px padding, account name and segment under a
  hairline, and 44px factor rows under full-width hairlines.
- Factor rows: 8px status dot on the content's left edge, name 6px after it,
  `Weakest` tag on the weakest off-track factor, figure and quieter unit on
  the right, chevron that turns when open, hairline above each row.
- Detail: plain lines under the row, then `N of M points` and the status
  word, with one row open at a time; details enter with a fade/rise.
- Foot: spark icon, the agent's words and its button; pressing it runs the
  action, shows `Working`, then the done text, a done chip and the updated
  factor. The account switch applies each action to the account it was
  pressed for.
- Studio: root padding 0/16, off-white account head strip with 16px padding,
  full-bleed margins, hairline and top card radius; 2px-gapped borderless 10px
  factor rows; off-white 16px-padded foot strip with bottom card radius.
- Accessibility: group labels, per-row accessible label with the summary and
  status, `Expanded` on each row, a labelled ring image and busy state on the
  action.

## Honest gaps

- **Motion**: the ring SVG animates with a slow pose transition, row details
  enter with a fade/rise, and transitions cover colours and chevrons. The
  counting score, stroke-dashoffset sweep, full crossfades, gliding Studio
  hover and suggestion height easing are not reproduced.
- **Compaction under 360px** is not implemented: the action button stays on
  the words' row instead of moving under them.
- **Studio ring track** (the soft sunken `::before` track with its shadow) is
  approximated with the plain ring SVG track.
- **Focus handoff to the done chip** is not implemented; the chip is a row,
  not a focus target.
- **Announcements** use the row's accessible label and the button's busy
  state; there is no polite live region reading the done text.
- Blueprint's small-capital factor labels are not applied; labels stay in
  sentence case.
