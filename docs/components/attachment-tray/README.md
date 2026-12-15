# attachment-tray

Native port of upstream `AttachmentTray.tsx` + `attachment-tray.css` at
`bydesignme/designme-dev@4af23ba27e97c8df09dd8acde2e8dd5f71e11771`.
A drop zone and a list of files that upload, are read by the agent, and
report what the agent found.

```go
files := ui.NewSignalFunc([]attachmenttray.File{
    {ID: "brief", Name: "brief.pdf", Size: 2.4e6, Progress: 100, Detail: "12 pages"},
}, sameFiles)
tray := attachmenttray.New(th, attachmenttray.Props{
    Title:    "Drop files here",
    Action:   &attachmenttray.Link{Label: "add sample files", OnClick: addSamples},
    OnFiles:  openNativeFileDialog,
    OnRemove: removeFile,
    Live:     &attachmenttray.Live{Files: files},
})
```

## Props

| Field | Type | Notes |
| --- | --- | --- |
| `Files` | `[]File` | `ID`, `Name`, `Size` (bytes), `Progress` (0–100), `Reading`, `Detail`. Progress <100 draws the ring and wash; 100 swaps to a spinner while `Reading`, then a check and the detail. |
| `Title` | `string` | Drop-zone heading; Studio's empty-state title. Defaults to `Drop files here`. |
| `Action` | `*Link` | Line after "or"; Studio uppercases its first letter and makes it a button. |
| `Summary` | `string` | Overrides the default `The agent can read N files now`. |
| `Dragging` | `bool` | Scripted drag state; a real drag is supplied by the host. |
| `OnFiles` | `func()` | Called when the zone, browse link or Add files is activated. The host owns the file dialog and reports files through `Live.Files`. |
| `OnRemove` | `func(string)` | Called with the file `ID` once the 320ms leave animation of its row finishes. |
| `Live` | `*Live` | Signals for `Files`, `Dragging`, `Summary`. |

## States

Empty drop zone; dragging; uploading (ring, percentage, type-colored wash,
Blueprint's bottom rail); reading (spinner and shimmer line); read (check and
detail); summary count; Studio's empty state, file card and foot strip;
remove button. The gallery demo opens on the settled three-file frame and its
sample link replays the upload.

## Interaction and accessibility

The drop zone and both Studio file buttons are focusable native buttons with
labels `Choose files`, `browse your files` and `Add files`; each Remove button
is labelled `Remove <name>`. The upstream progress ring's aria values are
carried by the demo's file state rather than a native progress role; see the
parity note below.

## Motion

Upload ring and wash, row enter/exit, drag bounce and marching dashes, Studio
green-tick draw and count roll are covered in
[`parity.md`](parity.md#motion) and `proof/motion/`.
