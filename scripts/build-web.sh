#!/usr/bin/env bash

set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
WEB_DIR="$ROOT_DIR/web"
TOOLS_DIR="$ROOT_DIR/.vercel-tools"

detect_go_version() {
  awk '/^go / { print $2; exit }' "$ROOT_DIR/go.mod"
}

detect_go_arch() {
  case "$(uname -m)" in
    x86_64) echo "amd64" ;;
    aarch64|arm64) echo "arm64" ;;
    *)
      echo "unsupported architecture: $(uname -m)" >&2
      exit 1
      ;;
  esac
}

ensure_go() {
  if command -v go >/dev/null 2>&1; then
    return
  fi

  local go_version go_arch archive_url archive_path install_dir goroot_dir
  go_version="$(detect_go_version)"
  go_arch="$(detect_go_arch)"
  install_dir="$TOOLS_DIR/go-$go_version"
  goroot_dir="$install_dir/go"

  if [[ ! -x "$goroot_dir/bin/go" ]]; then
    mkdir -p "$install_dir"
    archive_path="$install_dir/go.tar.gz"
    archive_url="https://go.dev/dl/go${go_version}.linux-${go_arch}.tar.gz"
    echo "go not found; downloading Go ${go_version} for linux-${go_arch}" >&2
    curl -fsSL "$archive_url" -o "$archive_path"
    rm -rf "$goroot_dir"
    tar -C "$install_dir" -xzf "$archive_path"
  fi

  export GOROOT="$goroot_dir"
  export PATH="$GOROOT/bin:$PATH"
}

ensure_go
GOROOT_DIR="$(go env GOROOT)"

GOOS=js GOARCH=wasm go build -o "$WEB_DIR/stc2stw.wasm" ./cmd/stc2stw-wasm
chmod u+w "$WEB_DIR/stc2stw.wasm" 2>/dev/null || true
chmod u+w "$WEB_DIR/wasm_exec.js" 2>/dev/null || true

install -m 0644 "$GOROOT_DIR/lib/wasm/wasm_exec.js" "$WEB_DIR/wasm_exec.js"
chmod 0644 "$WEB_DIR/stc2stw.wasm"
