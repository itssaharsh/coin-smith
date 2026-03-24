#!/usr/bin/env bash
set -euo pipefail

# Coin Smith web entrypoint.

PORT="${PORT:-3000}"
export PORT

if [[ ! -f ./bin/web ]] || find cmd internal -name "*.go" -newer ./bin/web 2>/dev/null | head -1 | grep -q .; then
  echo "Building web server..." >&2
  mkdir -p bin
  go build -o ./bin/web ./cmd/web
fi

exec ./bin/web
