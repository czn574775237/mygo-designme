# parallel-agents

Native port of upstream `ParallelAgents.tsx` + `parallel-agents.css`. Several
agents, each in its own hue, with a per-lane step track, status tag, expandable
log and hand-offs that light the relay line between badges.

```go
th := tokens.Resolve(tokens.Soft, tokens.Light)
parallelagents.New(th, parallelagents.Props{
    Lanes: []parallelagents.AgentLane{{
        Key: "researcher", Name: "Researcher", Icon: "search",
        Tone: parallelagents.ToneBlue, Status: parallelagents.LaneWorking,
        Activity: "Reading competitor sites", Steps: 3, Done: 1, Progress: 0.5,
        Log: []parallelagents.LogEntry{{Text: "Read stripe.com/pricing", Time: "2s"}},
    }},
    Seconds: 4,
    Handoff: &parallelagents.AgentHandoff{From: "researcher", To: "designer", What: "the brief"},
    OnPausedChange: func(paused bool) { /* pause the run */ },
})
```

The lane row toggles its log; Pause all holds every working lane and stops the
clock. Lanes, pause, seconds, hand-off and the expanded set can all be driven
through `Live` signals. `Settled` is accepted for API compatibility; entrances are suppressed on the first frame for static shots.

## States

`queued` (plain tag), `waiting` (clock tag), `working` (spinner tag, breathing
badge, filling step), `paused` (warn tag, held clock) and `done` (green tag,
badge filled with the lane hue). When every lane is done the header reads "All
N agents finished" and Studio's foot strip shows the summary including the
number of hand-offs delivered (`Done in 0:21 · 9 steps · 2 hand-offs`). A
hand-off opens its line, waits 500ms, draws its lit stroke over 800ms, then
rings the receiving badge once and keeps that stretch of relay line lit.

See [`../../motion-parity.md`](../../motion-parity.md#parallel-agents) and
[`parity.md`](parity.md#motion-proof).
