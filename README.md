# mygo-designme

Unofficial native [MyGo](https://github.com/egoist/mygo) port of the
[DesignMe](https://github.com/bydesignme/designme-dev) component library.
Every widget is drawn by MyGo's native UI from Go — there is no WebView,
HTML, JavaScript or frontend build in the delivered app.

This is a **native port, not an affiliated DesignMe product**. No DesignMe
artwork, logos, photographs or audio are distributed. See
[`THIRD_PARTY_NOTICES.md`](THIRD_PARTY_NOTICES.md) for attribution and the
bundled font licences.

## Version

- Port: E0 (scaffold, tokens, gallery, three components)
- Upstream: `bydesignme/designme-dev@4af23ba27e97c8df09dd8acde2e8dd5f71e11771`
- MyGo: `github.com/egoist/mygo v1.0.0-beta.12`
- Go: 1.27.3 or newer

## Install

```sh
git clone https://github.com/czn574775237/mygo-designme.git
cd mygo-designme
go mod download
```

MyGo's native backend needs the platform toolchain described in the
[MyGo README](https://github.com/egoist/mygo#readme). The Go code itself is
CGO-free: `CGO_ENABLED=0 go test ./...` passes.

## Gallery

```sh
go run ./cmd/gallery
```

The gallery switches component, style (Blueprint / Soft / Studio) and mode
(light / dark) with native controls. Its theme is a `ui.Signal`, so switching
repaints only what changed.

To export offscreen 1440×900 renders for all three components in six styles:

```sh
go run ./cmd/gallery -shots
```

This writes `shots/<component>/<style>-<mode>.png` using `ui.Render`, which
draws a frame in memory. It does not capture the display, so it needs no
screen-recording permission and never writes black placeholder images.

To regenerate the native half of the motion proof (MyGo's 60fps virtual
clock, one PNG per frame, encoded to MP4 and an eight-frame strip):

```sh
go run ./cmd/motionproof
```

See [`docs/motion-parity.md`](docs/motion-parity.md) for the upstream/native
video and timing pairs, and the gaps recorded there.

## Packages

| Package | Component |
| --- | --- |
| `tokens` | The six Blueprint / Soft / Studio × light / dark themes |
| `statuspill` | Live agent status line, pill and bar variants |
| `thinking` | Expandable step trace with running / retry / done states |
| `composer` | Message box with attachments, modes, menus and dictation |

Each component has usage and parity notes under `docs/components/<name>/`.
The 1440×900 Playwright baselines from upstream live in
`reference/upstream/<name>/<style>-<theme>.png`, with capture provenance in
[`reference/upstream/provenance.json`](reference/upstream/provenance.json).

The baselines are re-captured from a local clone of upstream pinned at
`4af23ba27e97c8df09dd8acde2e8dd5f71e11771` with
`node tools/capture-upstream.mjs` (set `UPSTREAM_ROOT`, `PW` and
`CHROMIUM_PATH` as needed). The harness refuses a frame unless the expected
demo text is present, no text is clipped, no blur animation is running and
the pill width is stable across two samples; the result is recorded in
`provenance.json`.

## Scope

E0 covers the scaffold, tokens, gallery and the three components above. The
remaining upstream components and any agentbot integration come later.

## Verification

```sh
go vet ./...
go test ./...
CGO_ENABLED=0 go test ./...
go tool mygo vet .        # beta.12's vet takes a directory, not ./...
go build ./...
```

CI runs the same commands, invoking `go tool mygo vet` once per package
directory.
