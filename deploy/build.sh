#!/usr/bin/env bash
# Membangun binary Fiber untuk server Linux (jalankan dari folder pemweb2/).
set -euo pipefail

cd "$(dirname "$0")/../latihan-fiber-api"
mkdir -p bin
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o bin/api ./cmd/api
ls -lh bin/api
