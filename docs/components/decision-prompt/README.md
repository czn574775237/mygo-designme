# decision-prompt

Native port of upstream `DecisionPrompt.tsx` + `decision-prompt.css`. An agent
asks a few quick multiple-choice questions before it starts, one at a time,
then shows a summary of the answers and a line saying it has started.

```go
th := tokens.Resolve(tokens.Soft, tokens.Light)
decisionprompt.New(th, decisionprompt.Props{
    Questions:  decisionprompt.Questions,
    StartLabel: "Starting the redesign",
    OnComplete: func(answers []int) { /* -1 means Skipped */ },
})
```

## Props

| Field | Type | Notes |
| --- | --- | --- |
| `Questions` | `[]Question` | `Question`, summary `Label`, and `Options` (`Label`, `Detail`). |
| `Answers`, `DefaultAnswers` | `[]int` | One option index per question, or `Skipped` (-1). |
| `OnAnswersChange` | `func([]int)` | Reports every Continue or Skip. |
| `OnComplete` | `func([]int)` | Called once when the last question is answered. |
| `SkippedLabel` | `string` | Summary text for a skipped question; default `Agent decides`. |
| `StartLabel`, `StartedLabel` | `string` | Run line while starting, and after `Started`; both default to `Starting`. |
| `Started` | `bool` | Shows a check instead of the thinking dots. |
| `Bare` | `bool` | Draws flat in a chat thread instead of the panel. |
| `Live` | `*Live` | `Answers` (`SameAnswers`) and `Started`. |

## States / interactions

- **Question N of M** — the counter and progress dots sit above the question.
  Option rows are real radio buttons; the picked row's edge steps up and its
  number fills. Number keys 1–9 pick, Arrow Up/Down move, Enter continues.
- **Skip** records `Skipped`; **Continue** records the picked index and moves
  on. Double-clicking an option is not ported.
- **Summary** — the head and question give way to one row per question
  (`Label`, answer or `SkippedLabel`), all set.
- **Starting** — the footer buttons give way to the thinking dots and
  `StartLabel`; setting `Started` settles it into a check and `StartedLabel`.
- Studio puts the footer in an off-white foot strip and uses its ink button;
  Soft and Blueprint use the accent and a hairline divider.
