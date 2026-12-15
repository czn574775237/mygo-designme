# delegation-tree

Native port of upstream `DelegationTree.tsx` + `delegation-tree.css`. One
orchestrator and the agents and steps it hands work to, with a rolled-up cost
and token total for every branch.

```go
th := tokens.Resolve(tokens.Soft, tokens.Light)
delegationtree.New(th, delegationtree.Props{
    Title:   "Redesign the pricing page",
    Seconds: 34,
    Root: delegationtree.Node{
        ID: "root", Name: "Orchestrator", Task: "3 agents at work",
        Status: delegationtree.Running, Icon: "spark",
        Children: []delegationtree.Node{{
            ID: "des", Name: "Design", Task: "Plan cards in Figma",
            Status: delegationtree.Running, Color: "p", Icon: "palette",
            Cost: .003, Tokens: 240,
            Children: []delegationtree.Node{{
                ID: "des2", Name: "Brand tokens", Task: "Missing accent.600",
                Status: delegationtree.Failed, App: "figma", Cost: .002,
                Fix: &delegationtree.Fix{Label: "Use accent.500", OnClick: applyFix},
            }},
        }},
    },
    OnSelectedChange: func(id string) { /* show this branch's split */ },
    FormatCost:       func(d float64) string { return fmt.Sprintf("$%.2f", d) },
})
```

Each row picks its node and shows the branch split under the tree ("Design ·
its own $0.00 · 2 steps $0.01 · 1.1k tokens"). A branch's chevron folds it and
keeps its total. A failed step may show `Fix`, and a waiting step may show
`Approve` / `Hold`. `Node.Cost` and `Node.Tokens` are the node's own spend;
the port adds everything under it.

## Props

| Field | Type | Notes |
| --- | --- | --- |
| `Root` | `Node` | The orchestrator and its children. |
| `Title` | `string` | The run's goal. |
| `Status` | `string` | Overrides the computed header line. |
| `Seconds` | `int` | Run clock as `m:ss`. |
| `Collapsed`, `Selected` | `[]string`, `string` | Initial folded branches and picked node. |
| `OnCollapsedChange`, `OnSelectedChange` | callbacks | Plain values, no signals. |
| `FormatCost` | `func(float64) string` | Defaults to dollars and cents. |
| `Variant` | `"panel"` / `"bare"` | `bare` drops the card. |
| `Slim` | `bool` | Hides the header. |
| `Settled` | `bool` | Draws running marks as still rings for captures. |
| `Live` | `*Live` | Optional `Root`, `Seconds`, `Selected`, `Collapsed` signals. |

`Node.Status` is `queued`, `running`, `waiting`, `done` or `failed`.
`Node.Color` takes an avatar key (`l`, `m`, `t`, `p`, `b`) or a
`--dm-av-*` suffix. `Node.App` draws an initial tile in place of a brand
logo. A `Node` holds callbacks and a slice, so build `Live.Root` with
`ui.NewSignalFunc[Node](v, nil)`.

## States

The gallery `Demo` is Solid 2's settled mid-run state: Orchestrator and three
agents, research done with its read step, design running with one step in
hand and one queued, copy queued — `2 running · 0:05`, `$0.23`, and the footer
split `Orchestrator · its own $0.02 · 3 agents $0.21 · 3.4k tokens`. Failed,
retried, waiting and approval runs are exercised in the package tests and can
be passed through `Props.Root`.

The header reads `Done`, `Needs you`, `1 failed`, `N running`, `Wrapping up`
or `Starting`, in that order. Rows show the queued ring, running spinner,
waiting ring and dot, done tick and failed cross; a rerouted failure fades
back and stops counting. Rails and curved branches are drawn under the rows
from the same geometry as upstream (22px per level, 8px corners, 10px miter
cuts in Blueprint), tinted to the last started child. Folding a branch
collapses its rows with a height/opacity transition and repaints the lines.
The footer starts on the whole run and follows the picked node. Blueprint uses
square corners; Soft and Studio keep their card radii and Studio's 8px inset
and foot strip.
