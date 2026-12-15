# notifications

Native port of upstream `Notifications.tsx` + `notifications.css`. An inbox
where agent updates and mentions arrive, with an unread count, underline
filter tabs and row actions.

```go
th := tokens.Resolve(tokens.Soft, tokens.Light)
notifications.New(th, notifications.Props{
    Items: []notifications.Item{
        {ID: "audit", Kind: "agent", Icon: "check", Tone: "ok",
            Subject: "Pricing audit", Text: "finished. 2 fixes ready to review", Time: "4 min ago"},
        {ID: "maya", Kind: "mention", AvatarInitials: "MK", AvatarColor: "l",
            Subject: "Maya", Text: "mentioned you in Checkout flow", Time: "20 min ago"},
    },
    OnOpen: func(it notifications.Item) { open(it) },
})
```

## Props

| Field | Type | Notes |
| --- | --- | --- |
| `Items` | `[]Item` | Newest first. Each item has `Kind`, `Subject`, `Text`, `Time`, an icon + tone or avatar, and `Read`. |
| `Filter` | `string` | "all" shows everything; any other value filters on `Kind`. |
| `Filters` | `[]Filter` | Defaults to All / Agent / Mentions. |
| `Title` | `string` | "Inbox" by default. |
| `MarkAllLabel`, `EmptyLabel`, `EmptyDetail`, `MarkUnreadLabel` | `string` | Upstream demo copy by default. |
| `OnOpen` | `func(Item)` | Called after the item is marked read. |
| `OnItemsChange`, `OnFilterChange` | callbacks | Called with the new list or filter. |
| `Live` | `*Live` | `Items` and `Filter` signals. |

## States

Unread and read rows, avatar and icon tiles in the five tones, filter tabs,
empty filter, unread count hidden at zero, Mark all read. Six themes render.

## Motion

Rows enter with a 40ms stagger (no blur in Studio), read dots scale/fade over
300ms, Mark all read clears dots 50ms apart, and the hover "Mark as unread"
button fades in on row hover/focus. The active-tab underline fades per tab but
does not slide, the count does not bump, and the card height does not ease; see
[`parity.md`](parity.md).
