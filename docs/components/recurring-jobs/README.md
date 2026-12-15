# recurring-jobs

Native port of upstream `RecurringJobs.tsx` + `recurring-jobs.css`: the agent
tasks that run on a schedule, each with its last result and a switch.

```go
th := tokens.Resolve(tokens.Soft, tokens.Light)
tasks := ui.NewSignalFunc(recurringjobs.Runs(), recurringjobs.SameRuns)
view := recurringjobs.New(th, recurringjobs.Props{
    Live: &recurringjobs.Live{Runs: tasks},
    OnRunsChange: func(next []recurringjobs.Run) { tasks.Set(next) },
    OnRunNow: func(key string) {},
    OnFix:    func(key string) {},
    OnCreate: func(n recurringjobs.Created) {},
})
```

`Demo` and `StageProps` carry upstream's settled demo: Weekly design QA,
Sync tokens from Figma (failed, with Reconnect Figma) and Competitor price
check.

## Props

| Field | Type | Notes |
| --- | --- | --- |
| `Runs` | `[]Run` | In upstream's order. |
| `OnRunsChange` | `func([]Run)` | Called with the whole list when a switch pauses or resumes a run. |
| `OnRunNow` | `func(key string)` | Adds Run now to every row. Set the run's `Result` to `Running` while it runs. |
| `OnFix` | `func(key string)` | Called by the fix button of a failed run. |
| `OnCreate` | `func(Created)` | Adds New schedule: task, Every day / Every Monday / Custom days, and Create. |
| `Time`, `Hour` | `string`, `int` | The time new schedules run at, `"9:00"` at hour 9. |
| `Title`, `Status` | `string` | `"Recurring jobs"`; Status is a quiet line under the title. |
| `Live` | `*Live` | Optional `Runs` signal; nil falls back to `Props.Runs`. |
| `FrozenSpinner` | `bool` | Pins the running ring for static capture. |

`Run` fields: `Key`, `Name`, `Schedule`, `Next`, `Enabled` (`nil` is on),
`Result` (`passed`, `failed`, `running`, `never`), `Ago`, `Error`, `Fix`,
`Fixing`, `Icon`, `Color` (`b`, `l`, `m`, `t`, `p`) and `Brand` (white tile;
the neutral layers glyph stands in for a service logo).

## States

- Passed: green tick, "Passed 5 days ago".
- Failed: red sign, "Failed: Figma token expired", with the fix button when
  `Fix` is set; `Fixing` shows Reconnecting with a ring.
- Running: turning ring and "Running now"; Run now is unavailable.
- Never: "No runs yet".
- Paused: the row dims, the detail reads "… · Paused", Run now is
  unavailable.
- New schedule: a form with the task field, Repeat segments and, for Custom,
  seven day chips; the line says when the first run is.

Rows form a list labelled "Schedules"; each switch is a `switch` named for
its run, each Run now is named "Run <name> now", and New schedule expands its
form.

## Motion

Color transitions follow `--dm-t-fast`/`--dm-t` through `internal/motion`;
the switch knob slides in the base duration; detail/result/status text morphs
on change and the New schedule form rises/fades in. Studio's head and foot are
61px `--dm-strip` bands with a hairline; Blueprint squares every corner.
