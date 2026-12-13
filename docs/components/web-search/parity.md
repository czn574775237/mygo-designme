# web-search parity

Upstream: `packages/react/src/components/web-search/{WebSearch.tsx,web-search.css}`
at DesignMe `4af23ba27e97c8df09dd8acde2e8dd5f71e11771`. Behaviour and copy:
`components/web-search.md`; settled demo markup: `components/web-search.html`.

## Matched

| Area | Upstream anchor | Native |
| --- | --- | --- |
| Header | `Searching the web`, `Reading the pages`, `N searches, N pages read` | same strings, computed from query/page status |
| Header button | spinner/globe mark, site stack, chevron | spinner or local globe, four site initials and `+N`, rotating chevron |
| Queries | query, `N results` / `No results`, time, chevron | same order, `No results` in `Warn` |
| Asked again | refresh icon and `Asked again in other words` | same row, local refresh glyph |
| Pages | initial, title, domain · date, right-hand status tag | same; skipped titles muted, skipped tags in `WarnBg` / `Warn` |
| Reading | spinner and `Reading` in the tag | native spinner plus the same word |
| Sites | unique domains, up to four initials, `+N` | same |
| Answer | paragraph with `[1]`, `[2]` buttons tied to pages | `RichText` with citation buttons; hover lights the page and its site initial |
| Fold | the trail folds once `done`, header and answer stay | `Watch` on `Done` folds an uncontrolled trail |
| Studio | hairline round card, 16px content, divider under the head | `CardStyle`, 16px padding, border under the head |

The gallery Demo is the first searching second: `Searching the web` and one
query, `stripe usage based billing limits 2026 enterprise tier`, with
`Searching`. The full upstream trail used by tests copies the three queries,
all page titles, domains, dates, statuses, the `Asked again in other words`
note and the answer text verbatim.

## Honest gaps

- The moving highlight (`.dm-shim`), grow/shrink height animation, spinner
  crossfade and Studio hover lift are not animated. `Settled` freezes the
  searching mark for captures; live views use the native spinner.
- Page titles do not get a tooltip when truncated; `MaxLines(1)` simply
  ellipsises.
- Citations light their source on pointer hover only. Keyboard focus does
  not set the highlight, and the hidden `role="status"` region that announces
  phase changes is not drawn.
- The header site stack always shows four initials; the Studio container
  query that drops the stack on narrow cards is not reproduced.
- `role="status"`, the exact `aria-label` punctuation and the inert folded
  subtree are approximated with native roles and normal visibility.
- Query and page rows are native rows rather than `<button>`/`<li>` pairs;
  their labels carry the same title, domain, date and status text.
