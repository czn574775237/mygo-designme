# profile-menu

Native port of upstream `ProfileMenu.tsx` + `profile-menu.css`. The account
bar behind an avatar: workspace switcher, theme choice, keyboard shortcuts and
sign out.

```go
th := tokens.Resolve(tokens.Studio, tokens.Light)
profilemenu.New(th, profilemenu.Props{
    User:      profilemenu.User{Name: "Maya Kim", Email: "maya@northwind.studio", Initials: "MK", Color: "l"},
    Context:   "Pricing refresh",
    Workspace: "northwind",
    Workspaces: []profilemenu.Workspace{
        {ID: "northwind", Name: "Northwind", Detail: "Pro, 12 members", Initial: "N", Tint: "pb"},
        {ID: "acme", Name: "Acme Labs", Detail: "Free, 3 members", Initial: "A", Tint: "pk"},
    },
    OnWorkspaceChange: func(id string) { switchTo(id) },
    OnThemeChange:     func(t profilemenu.Theme) { apply(t) },
})
```

## Props

| Field | Type | Notes |
| --- | --- | --- |
| `User` | `User` | Name, email, initials and avatar colour key. |
| `Workspaces` | `[]Workspace` | ID, name, detail, initial and tile tint. |
| `Workspace` | `string` | Current workspace id; first workspace by default. |
| `Context` | `string` | Quiet line under the workspace name. |
| `Theme` | `system`, `light`, `dark` | The Theme row's pick. It reports through `OnThemeChange`; applying it is the caller's job. |
| `ThemeLabel` | `string` | "Theme" by default. |
| `Shortcuts` | `[]Shortcut` | Keys and labels; upstream's four by default. |
| `SignedOut` | `bool` | Starts on the Sign in button. |
| `Open`, `ShortcutsOpen` | `bool` | Initial states when no live signal is given. |
| `OnWorkspaceChange`, `OnThemeChange`, `OnSignedInChange`, `OnOpenChange`, `OnShortcutsChange` | callbacks | Reported after the local state changes. |
| `Live` | `*Live` | `Open`, `Workspace`, `Theme`, `SignedIn`, `ShortcutsOpen` signals. |

## States

Closed and open menu; workspace selected; each theme choice; shortcuts card
open and closed; signed in and signed out. The trigger is labelled "Account
menu, {name}", has `aria-haspopup="menu"` and reports `aria-expanded`. Escape
closes the menu; `?` opens the shortcuts. Six themes render.

## Motion

The root reserves room below the bar so opening the menu never moves it; the
menu fades/scales in, the trigger chevron turns, the theme track's knob slides
between segments, the shortcuts card folds with a height/opacity transition,
and the bar name crossfades when the workspace changes.
