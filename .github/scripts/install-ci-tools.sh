#!/usr/bin/env bash
set -euo pipefail

bin="$RUNNER_TEMP/adalqarau-tools"
mkdir -p "$bin"
export GOBIN="$bin"

printf '%s\n' \
    github.com/bufbuild/buf/cmd/buf@v1.72.0 \
    google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.12 \
    connectrpc.com/connect/cmd/protoc-gen-connect-go@v1.21.0 \
    github.com/gojuno/minimock/v3/cmd/minimock@v3.4.7 \
    github.com/sqlc-dev/sqlc/cmd/sqlc@v1.31.1 \
    golang.org/x/tools/cmd/goimports@v0.50.0 \
    github.com/yoheimuta/protolint/cmd/protolint@v0.57.0 \
    github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.13.2 \
    golang.org/x/vuln/cmd/govulncheck@v1.8.0 |
  while read -r tool; do
    go install "$tool" || go install "$tool"
  done

printf '%s\n' "$bin" >> "$GITHUB_PATH"
