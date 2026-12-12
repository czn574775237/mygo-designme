# D0 documentation site

Static HTML docs shell for the three E0 components. The shell is generated
from `components.manifest.json`; the live preview is a WebAssembly build of
`cmd/webgallery`, which calls the same `galleryshots.Demo` as the native
gallery. No mygo canvas is used for the shell itself.

## Run locally

From the repository root:

```sh
./docs-site/build.sh     # manifest + HTML + WASM preview
./docs-site/serve.sh     # http://127.0.0.1:4173/docs-site/
```

Open <http://127.0.0.1:4173/docs-site/>. Deep links carry style and theme:

```
http://127.0.0.1:4173/docs-site/components/status-pill.html?style=soft&theme=dark
```

The preview iframe loads `wasm/index.html?component=<name>&style=<style>&theme=<theme>`.
Query params are read by `cmd/webgallery` from `window.location`.

## What is generated

- `components.manifest.json` — name, group, summary, Go example, Props and
  States (AST-parsed from the component sources), source path and desktop
  reference paths. `go run ./cmd/manifestgen` regenerates it.
- `index.html`, `components/<name>.html`, `assets/search-index.json` —
  sidebar, search, routes and deep links all come from the manifest.
- `wasm/` — build output, ignored by git; regenerate with `build.sh`.

Templates live in `templates/`, chrome in `assets/site.css` and
`assets/site.js`. Desktop screenshots and motion are linked in place from
`shots/` and `docs/motion-parity.md`; the browser never launches a binary.

## Browser limits

Text uses browser fonts, assistive technology cannot see the native canvas,
OpenType features are limited to `kern`, and pixels are not guaranteed to
match the desktop renders. Those limits are stated on every component page.
