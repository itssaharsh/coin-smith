#!/usr/bin/env bash
set -euo pipefail

# Install dependencies and build binaries.

export PATH="$PATH:/usr/local/go/bin:/usr/lib/go/bin:$HOME/go/bin:/snap/bin"

go mod download
go mod tidy

mkdir -p bin
go build -o ./bin/cli ./cmd/cli
go build -o ./bin/web ./cmd/web

echo "Setup complete"
