#!/bin/sh
# Serve from the repository root so /shots and /docs also resolve.
set -eu
cd "$(dirname "$0")/.."
exec python3 -m http.server 4173 --bind 127.0.0.1
