#!/bin/sh
# Serve only the deployable docs-site directory: no repo-root assets are used.
set -eu
cd "$(dirname "$0")"
exec python3 -m http.server 4173 --bind 127.0.0.1
