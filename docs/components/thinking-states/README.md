# thinking-states

Native port of upstream `ThinkingStates.tsx` + `thinking-states.css`. Six
thinking indicators, each a small mark beside one status line with a quiet
seconds count.

```go
th := tokens.Resolve(tokens.Soft, tokens.Light)
current, seconds := 1, 3
line := thinkingstates.New(th, thinkingstates.Props{
    Variant: thinkingstates.Orbit,
    Steps:   []string{"Thinking", "Reading 3 files", "Searching the docs"},
    Current: &current,
    Seconds: &seconds,
})
```

## Props

| Field | Type | Notes |
| --- | --- | --- |
| `Variant` | `Orbit` / `Morph` / `Scan` / `Stream` / `Matrix` / `Stack` | Which indicator to draw. |
| `Steps` | `[]string` | The status lines; defaults to `Thinking`. |
| `Current` | `*int` | Line to show. nil lets the lines take turns every `Interval`. |
| `Interval` | `time.Duration` | Turn length; zero uses upstream's 2600ms. |
| `Seconds` | `*int` | Your own count. nil counts by itself. |
| `HideSeconds` | `bool` | Hides the count (`seconds={false}`). |
| `Frozen` | `bool` | Pins every mark and the sweep for static captures. |
| `NoShimmer` | `bool` | Hides only the moving highlight band. |
| `Live` | `*Live` | Signals for `Variant`, `Steps`, `Current`, `Seconds`. |

`DemoSteps` and `StageProps` expose the settled upstream demo: Matrix,
`Thinking` and one second.

## States

Orbit (5×5 ring), Morph (7×7 shape), Scan (6×6 skeleton lines), Stream (4×3
dots and a caret), Matrix (4×4 twinkling dots), Stack (three pages). The mark
sits bare in Soft and Studio, on a hairline tile in Blueprint; Studio draws
it in ink. The line is a polite `RoleStatus`, so a new step is read once.

## Motion

The indicator turn, Matrix's beats, the caret blink, the highlight sweep,
and the morphing line. `Frozen` and `NoShimmer` keep static exports still.
See [`parity.md`](parity.md).
