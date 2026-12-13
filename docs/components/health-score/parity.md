# health-score parity

Upstream: `components/health-score.md`, `components/health-score.html`, and
`packages/react/src/components/health-score/{HealthScore.tsx,health-score.css}`
in `bydesignme/designme-dev`.

## Matched anchors

- Demo copy and data: Granite Peak Systems, Fernway Travel and Tidewell Energy
  with their segments, all four factors, figures, units, summaries, detail
  lines, points, suggestions, done text and done labels.
- Score arithmetic: factors sum unless `Score` is passed; bands 70/50;
  verdicts Healthy, Watch, At risk; change reads `+` / `−` with a true minus
  (`−13 in 30 days`).
- Header: 44px ring with a 4px track, score inside, verdict, the
  `Account health, 2 of 4 on track` line and the change on the verdict's
  baseline; 440px panel, 16px padding, 15px semibold account name, and 44px
  factor rows under full-width hairlines.
- Factor rows: 8px status dot on the content's left edge, name 6px after it,
  `Weakest` tag on the weakest off-track factor, figure and quieter unit on
  the right, chevron that turns when open, hairline above each row.
- Detail: plain lines under the row, then `N of M points` and the status
  word, with one row open at a time.
- Foot: spark icon, the agent's words and its button; pressing it runs the
  action, shows `Working`, then the done text, a done chip and the updated
  factor. The account switch applies each action to the account it was
  pressed for.
- Accessibility: group labels, per-row accessible label with the summary and
  status, `Expanded` on each row, a labelled ring image and busy state on the
  action.

## Honest gaps

- **Motion** is omitted: the ring sweep, counting score, crossfades, gliding
  Studio hover, row open/close easing and suggestion height easing all settle
  instantly.
- **Compaction under 360px** is not implemented: the action button stays on
  the words' row instead of moving under them.
- **Studio chrome** is approximated: rows get the hairline and hover fill,
  but the account head strip, off-white foot strip and sunken ring track are
  not reproduced.
- **Focus handoff to the done chip** is not implemented; the chip is a row,
  not a focus target.
- **Announcements** use the row's accessible label and the button's busy
  state; there is no polite live region reading the done text.
- Blueprint's small-capital factor labels are not applied; labels stay in
  sentence case.
