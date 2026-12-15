# set-limit

Native port of upstream `SetLimit.tsx` + `set-limit.css`: a monthly agent
budget on a bar, with a draggable cap, its forecast and a switch for what
happens at the cap.

```go
th := tokens.Resolve(tokens.Blueprint, tokens.Dark)
cap := ui.NewSignal(float64(170))
pause := ui.NewSignal(true)
view := setlimit.New(th, setlimit.Props{
    Live:  &setlimit.Live{Value: cap, PauseAtCap: pause},
    Spent: 128, Forecast: 184,
})
```

`Demo` and `StageProps` are Solid's settled state: cap **$170**, spent **$128**,
forecast **$184**, so the line reads "Forecast passes your cap around Oct 27.
Runs will pause." with the warning notice. `Value` still defaults to 200 when
unset, so a cap above the forecast shows the green checked "On track." line.

## Props

| Field | Type | Notes |
| --- | --- | --- |
| `Value` | `float64` | The cap; 200 by default. |
| `Min`, `Max`, `Step` | `float64` | 50, 500 and 10. |
| `Spent`, `Forecast` | `float64` | The solid fill and the striped one; 128 and 184. |
| `PauseAtCap` | `*bool` | `nil` is on. |
| `PauseLabel` | `string` | "Pause runs at the cap". |
| `Title`, `Subtitle`, `PassesOn` | `string` | "Monthly agent budget", "Resets Nov 1", "Oct 27". |
| `Format` | `func(float64) string` | "$" plus the figure by default; the symbols around the number stay put while typing. |
| `CapLabel` | `string` | "Cap". |
| `Editable` | `*bool` | `nil` shows the field; false shows the figure alone. |
| `Message` | `func(Message) string` | Replaces the line under the bar. |
| `OnValueChange`, `OnPauseAtCapChange` | callbacks | Plain values. |
| `Live` | `*Live` | Optional `Value` and `PauseAtCap` signals. |

`Message` carries `Over`, `Cap`, `Left` and `PauseAtCap`.

## States

- At rest: the bar's solid spent fill, the striped forecast up to the knob,
  the knob on the cap.
- On track: green tick and "On track. About $16 left at month end."
- Over: a faint warning notice, the warning sign, "Forecast passes your cap
  around Oct 27." and "Runs will pause." / "Runs will keep going past it."
- Editing: the cap reads as a small field ("Cap $170"); digits only, kept
  within min and max.
- Slider: the bar is a `slider` with min/max/step; arrows, Home and End move
  the cap; a drag snaps to `step`.

The line under the bar is a status region, and the foot's switch is a
labelled `switch` whose words match the foot label.

## Motion

The fills' `width` ease over 800ms with the theme ease, the knob's `left` over
450ms on an ease-out cubic, and the switch knob slides with the base duration;
colours and the cap field hairline use `--dm-t-fast`. Studio's bar carries an
inset hairline ring.
