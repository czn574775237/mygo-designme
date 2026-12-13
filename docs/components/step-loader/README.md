# step-loader

Native port of upstream `StepLoader.tsx` + `step-loader.css`. Named steps
with a segmented progress track, one compact row and a fold that lists every
step.

```go
th := tokens.Resolve(tokens.Soft, tokens.Light)
loader := steploader.New(th, steploader.Props{
    Steps: []steploader.Step{
        {Label: "Reading Figma frames", Done: "Read 4 frames"},
        {Label: "Matching tokens", Done: "Matched 18 tokens"},
        {Label: "Writing components", Done: "Wrote 3 components"},
        {Label: "Checking contrast", Done: "Contrast passes"},
    },
    Current: 1,
    Loader:  steploader.Radar,
})
```

## Props

| Field | Type | Notes |
| --- | --- | --- |
| `Steps` | `[]Step` | `Label` runs, `Done` replaces it once the step finishes. |
| `Current` | `int` | Index running now. `len(Steps)` or more marks every step done. |
| `Loader` | `Radar` / `Dots` / `Ring` / `Bars` | The mark beside the running step. |
| `DoneLabel` | `string` | Row label once every step is done; `Ready for review` by default. |
| `Open`, `DefaultOpen` | `bool`, `*bool` | Controlled open state, or the initial state (false). |
| `OnOpenChange` | `func(bool)` | Called by the row click; the row toggles itself when no `Live.Open`. |
| `Frozen` | `bool` | Pins the loaders and row entrance for static captures. |
| `Live` | `*Live` | Signals for `Current`, `Loader`, `Steps`, `Open`. |

`DemoSteps` and `StageProps` expose the settled upstream demo: the first
step running, the list closed.

## States

Closed row (loader, running label, `2/4`, chevron), open list (done, running
and upcoming rows with `Done` copy), all done (`4/4` and `DoneLabel` with the
green check), and the four loaders. The row is a `ButtonBase` with
`Expanded`; the track is `RoleProgress` with a range and `2/4` value.

## Motion

Loader turns, the chevron flip, track fills, label morph, and row
fade/rise. `Frozen` keeps static exports still. See
[`parity.md`](parity.md).
