#!/usr/bin/env bash
set -euo pipefail

bin="$RUNNER_TEMP/adalqarau-tools"
mkdir -p "$bin"
export GOBIN="$bin"

install_tools() {
  printf '%s\n' \
    github.com/bufbuild/buf/cmd/buf@v1.72.0 \
    google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.12 \
    github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway@v2.30.0 \
    github.com/envoyproxy/protoc-gen-validate@v1.3.3 \
    github.com/planetscale/vtprotobuf/cmd/protoc-gen-go-vtproto@v0.6.0 \
    connectrpc.com/connect/cmd/protoc-gen-connect-go@v1.21.0 \
    github.com/gojuno/minimock/v3/cmd/minimock@v3.4.7 \
    github.com/sqlc-dev/sqlc/cmd/sqlc@v1.31.1 \
    golang.org/x/tools/cmd/goimports@v0.50.0 \
    github.com/yoheimuta/protolint/cmd/protolint@v0.57.0 \
    github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.13.2 \
    golang.org/x/vuln/cmd/govulncheck@v1.8.0 |
    xargs -n1 -P4 go install
}

install_tools || install_tools

printf '%s\n' "$bin" >> "$GITHUB_PATH"
