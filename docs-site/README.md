# D0 documentation site

Static HTML docs shell for the three E0 components. The shell is generated
from `components.manifest.json`; the live preview is a WebAssembly build of
`cmd/webgallery`, which calls the same `galleryshots.Demo` as the native
gallery. No mygo canvas is used for the shell itself.

## Run locally

From the repository root, build once; then serve only the deployable directory:

```sh
./docs-site/build.sh     # manifest + HTML + WASM preview + copied shots
./docs-site/serve.sh     # serves docs-site/ only, at http://127.0.0.1:4173/
```

Open <http://127.0.0.1:4173/>. Deep links carry style and theme:

```
http://127.0.0.1:4173/components/status-pill.html?style=soft&theme=dark
```

All assets, the WASM preview and the 18 native screenshots live under
`docs-site/`; nothing is fetched from the repository root at runtime.

The preview iframe loads `wasm/index.html?component=<name>&style=<style>&theme=<theme>`.
Query params are read by `cmd/webgallery` from `window.location`.

## What is generated

- `components.manifest.json` — name, group, summary, Go example, Props and
  States (AST-parsed from the component sources), source path and desktop
  reference paths. `go run ./cmd/manifestgen` regenerates it.
- `index.html`, `components/<name>.html`, `assets/search-index.json` —
  sidebar, search, routes and deep links all come from the manifest.
- `wasm/` — build output, ignored by git; regenerate with `build.sh`.
- `shots/` — the 18 native 1440 × 900 PNGs copied from the repository's
  `shots/` by `build.sh`, so the directory is deployable on its own.

Templates live in `templates/`, chrome in `assets/site.css` and
`assets/site.js`. Desktop screenshots load from the local `shots/`; the
motion proof links to the rendered GitHub page for `docs/motion-parity.md`.
The browser never launches a binary.

## Browser limits

Text uses browser fonts, assistive technology cannot see the native canvas,
OpenType features are limited to `kern`, and pixels are not guaranteed to
match the desktop renders. Those limits are stated on every component page.
