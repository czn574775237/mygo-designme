#!/bin/sh
# Regenerate components.manifest.json, the static docs pages and the WASM preview.
set -eu
ROOT=$(cd "$(dirname "$0")/.." && pwd)
cd "$ROOT"
go run ./cmd/manifestgen
rm -rf docs-site/.build docs-site/wasm docs-site/shots "$ROOT/cmd/webgallery/docs-site"
go tool mygo build -platform web -o "$ROOT/docs-site/.build" ./cmd/webgallery
mkdir -p docs-site/wasm
cp -R "$ROOT/docs-site/.build/web/." "$ROOT/docs-site/wasm/"
cp -R "$ROOT/shots" "$ROOT/docs-site/shots"
echo "Built: docs-site/index.html, docs-site/components/, docs-site/wasm/, docs-site/shots/"
