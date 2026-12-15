# delegation-tree parity

Upstream: `packages/react/src/components/delegation-tree/{DelegationTree.tsx,delegation-tree.css}`
at DesignMe `4af23ba27e97c8df09dd8acde2e8dd5f71e11771`, calibrated against
Solid 2 `web/src/components/delegation-tree/{DelegationTree.tsx,Demo.tsx,delegation-tree.css}`.
Behaviour and copy: `components/delegation-tree.md`; settled demo markup:
Solid 2 `Demo.tsx`.

## Matched

| Area | Upstream / Solid 2 anchor | Native |
| --- | --- | --- |
| Demo state | Solid 2 `Demo.tsx`: Orchestrator + Research (done, Read the pages done), Design (running, Update cards running, Brand tokens queued), Copy queued; 0:05, $0.23 | same tree, copy, costs, tokens and settled state (`StageProps`/`Demo`) |
| Panel | 440px stage width; `padding: 11px 16px 4px` base, Studio `8px 8px 0` with card radius 22 and tight ring/contact/drop shadow | same padding, radius and locally drawn Studio `--dm-shadow` |
| Header | `padding: 4px 0 12px`, Studio `8px 8px 12px`; title 14/500; status line 12.5 muted gap 6; cost 14/500 | same geometry, weights, order and status computation (root running excluded from `N running`) |
| Tree | `padding: 4px 0`; non-bare `margin-inline: -8px`; rows 32px min-height, indented `6 + lv*22` px with 8px gap | same box model and row pitch |
| Rows | name 13/500 (`--dm-fg2` when queued), task 12 muted/bad/accent, time + rolled-up cost 12 muted/`--dm-fg2`, 8px baseline gap, 4px between time and cost | same type, colors and split |
| Marks | 18px box with 14px mark: accent root disc, running ring/spinner, ring+dot waiting mark, green tick disc, red cross disc, grey queued ring; finished discs and waiting mark cut out with a 2px surface ring | same sizes and geometry; static `Settled` draws the running ring with its top accent arc |
| Avatars | 22px, `6px * --dm-rk-s` radius; root ink, tinted agent hue with its ink, app/step tile surface with 1px half-rail inset ring; 12px icon or app initial | same; app logos are neutral initials, brand artwork is not embedded |
| Connectors | SVG under rows: vertical rail from each mark, rounded branch corner radius 8 (Blueprint 10px 45° cut), grey rail, 30% accent flow to the last started child, red for failed, surface ring on marks | native `Painter` drawing the same geometry and colors in `Draw`, repainted on fold/root change |
| Selection / hover | selected row 5% fg fill + half-line inset edge (Studio stronger row-on fill, no edge); Studio row hover uses `--dm-row` | same fills; hover/selected states preserved |
| Fold | chevron rotates −90° over 320ms; branch collapses/opens with `.dm-fold` height transition (`--dm-t`, ease) | `ui.Show` with `Collapse` height/opacity transition and animated chevron |
| Fix / Approve / Hold | `.dm-pill.dm-sm` 28px, 0 11px, 12.5/500, pill radius; fix/line surface + half-line ring, primary accent (Studio ink) | same geometry and colors; callbacks and names unchanged |
| Footer | 4px top margin, 16/12 padding, half-line top hairline, 12px muted, name 500 `--dm-fg2`; Studio strip `margin: 7px -8px 0`, 21px 16px padding, `--dm-strip` fill, full `--dm-line` top, rounded card bottom | same; split is own cost + `N agents`/`N steps` + sum minus own + rolled-up tokens |
| Tree semantics | `role="tree"`, treeitems with level/selected/expanded and labels | `RoleTree`, `RoleTreeItem`, `Expanded`; rows focusable and clickable |

## Honest gaps

- The travelling accent band per agent and the frame-by-frame path animation
  (line draw-in as new rows open, fade between route changes) are not
  reproduced. Connections are drawn statically from the settled row layout;
  new rows do not animate their own height or draw their branch first.
- New rows do not run upstream's `data-ph` open/wait/in entrance queue; they
  appear in place. Branch folding does animate height.
- Running nodes without explicit `Node.Seconds` do not self-count in the
  header; the clock is `Props.Seconds` or `Live.Seconds`.
- Upstream's hover glide between rows and the branch-cost hover tooltip
  (`Its own …, N steps …`) are not drawn; the footer shows the same split
  always.
- Keyboard tree navigation (arrows/Home/End/Enter/Escape) is not ported; rows
  are focusable and clickable and the chevron is a labelled button.
- App logos (Figma, Slack) are not embedded: app nodes draw the app initial on
  a neutral surface tile with the upstream inset ring; agent icons are local
  neutral glyphs.
- Blueprint and Studio reference captures in `/tmp/ref-all` were taken from an
  earlier two-row moment (`2 running · 0:01`); Solid 2's `Demo.tsx` (and these
  native shots) show the full three-agent settled state. The soft-light and
  soft-dark captures are the matching full-tree state.
- Residual soft-light pixel difference is ~1.3% (soft-dark ~1.35%, down from
  5.35%) and comes from font rasterization, the captured mid-animation task
  shimmer in the reference, and neutral stand-in icons.
