# zoom-bar

Native port of upstream `ZoomBar.tsx` + `zoom-bar.css`. Undo, redo, zoom and
fit in one floating pill for a canvas.

```go
th := tokens.Resolve(tokens.Blueprint, tokens.Light)
bar := zoombar.New(th, zoombar.Props{
    Zoom: 1,
    OnZoomChange: func(z float32) { scaleCanvas(z) },
    OnUndo: undo, OnRedo: redo, OnFit: fit,
    NoUndo: !canUndo, NoRedo: !canRedo,
})
```

## Props

| Field | Type | Notes |
| --- | --- | --- |
| `Zoom`, `DefaultZoom` | `float32` | 1 is 100%. |
| `OnZoomChange` | `func(float32)` | Called when the level changes. |
| `Steps` | `[]float32` | Defaults to 25%, 33%, 50%, 67%, 75%, 90%, 100%, 125%, 150%, 200%, 300%, 400%. |
| `OnUndo`, `OnRedo`, `OnFit` | `func()` | Called by the three actions. |
| `NoUndo`, `NoRedo` | `bool` | Grey the action out and ignore its click. |
| `Live` | `*Live` | Optional `Zoom *ui.Signal[float32]`. |

## States

The level sits between Zoom out and Zoom in in tabular figures. A press on it
sets 100%. At 25% Zoom out and at 400% Zoom in grey out while keeping their
place. While the focus is in the bar, `−`/`+` step the level and Shift 0
resets it. Each level is announced through a polite status region.

## Motion

Background and colour ease over the theme's fast transition; nothing scales
on a press.
