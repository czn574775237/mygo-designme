# terminal-stream

Native port of upstream `TerminalStream.tsx` + `terminal-stream.css`: the
commands an agent runs, their output, the agent's notes and edits, a run tag
in the header and a summary at the foot.

```go
terminalstream.New(th, terminalstream.Props{
    CWD:    "~/acme/web",
    Status: terminalstream.RunRunning,
    Entries: []terminalstream.Entry{
        {Kind: terminalstream.CommandEntry, Command: "npm install",
         Status: terminalstream.Running, Output: []terminalstream.Line{
             {Text: "added 412 packages in 1.9s"},
         }},
    },
    OnStop: func() { halt() },
    OnCopy: func(text string) { clipboard(text) },
})
```

## Props

| Field | Type | Notes |
| --- | --- | --- |
| `CWD` | `string` | header directory. |
| `Entries` | `[]Entry` | commands, notes and edits, oldest first. |
| `Status` | `RunRunning` / `RunPassed` / `RunFailed` / `RunStopped` | header tag. |
| `Elapsed` | `string` | shown beside Running. |
| `Summary` | `string` | default `Ran N commands`; `-` hides the foot. |
| `Tail` | `int` | kept lines when output folds; default 4. |
| `OnStop` / `OnCopy` | callbacks | Stop button and full plain-text copy. |
| `Labels` | `Labels` | overrides for the built-in English strings. |
| `Disabled` / `Live` | `bool` / `*Live` | disabled buttons; signals for `Entries`, `Status`, `Elapsed`, `Copied`. |

## States

Running, passed, failed and stopped tags; per-command running / ok / failed /
stopped marks with duration and exit code; notes and edits; long output folded
behind “Show N more lines” (with a rotating chevron and height fold); the summary
foot once the run is over. The log has `RoleLog`, follows its end as lines arrive
and scrolls independently. The demo helpers (`StageProps`, `GalleryDemo`,
`StageDemo`) render the full settled run, newest line pinned above the foot.

## Text sizes and colors (upstream source)

| Text | Size / line | Color | Upstream source |
| --- | --- | --- | --- |
| Directory | 12.5px / 15px | `--dm-fg2` | `terminal-stream.css:17` |
| Run tag | 12px / 15px | `--dm-fg2`, tinted on pass/fail | `terminal-stream.css:18`, `94-95` |
| Command / meta | 12px / 22px, weight 500 | `--dm-fg` / `--dm-muted` | `terminal-stream.css:43-47` |
| Output | mono 12px / 1.8 | `--dm-fg2`, tone colors | `terminal-stream.css:34`, `40`, `53-55` |
| Fold button | 12px | `--dm-muted` | `terminal-stream.css:70` |
| Note | 12.5px / 1.5 | `--dm-fg2` | `terminal-stream.css:82` |
| Summary | 13px | `--dm-fg`, `--dm-ok-mark` mark | `terminal-stream.css:87-89` |
| Studio summary | 12.5px / 28px | `--dm-fg2` strip | `terminal-stream.css:129` |

All native text nodes use `tokens.Font(t, weight)` at these exact sizes and
colors; pixel audit only decides the weight face.

## Motion

See [`parity.md`](parity.md#motion-proof) for the fold, copy and reduced-motion
captures.
