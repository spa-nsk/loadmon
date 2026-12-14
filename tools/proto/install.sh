#!/usr/bin/env bash
# Устанавливает закреплённые protoc и Go-плагины в .tools/ (каталог в .gitignore).
# Использование:
#   tools/proto/install.sh
#   PROTOC_VERSION=35.1 tools/proto/install.sh
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
TOOLS_DIR="${TOOLS_DIR:-$ROOT/.tools}"
PROTOC_VERSION="${PROTOC_VERSION:-35.1}"
PROTOC_GEN_GO_VERSION="${PROTOC_GEN_GO_VERSION:-v1.36.11}"
PROTOC_GEN_GO_GRPC_VERSION="${PROTOC_GEN_GO_GRPC_VERSION:-v1.6.2}"

PROTOC_DIR="$TOOLS_DIR/protoc"
BIN_DIR="$TOOLS_DIR/bin"
mkdir -p "$PROTOC_DIR" "$BIN_DIR"

# Не依赖 системного GOPATH: на некоторых хостах он read-only.
export GOPATH="${GOPATH_OVERRIDE:-$TOOLS_DIR/gopath}"
export GOMODCACHE="${GOMODCACHE_OVERRIDE:-$GOPATH/pkg/mod}"
export GOCACHE="${GOCACHE_OVERRIDE:-$TOOLS_DIR/gocache}"
mkdir -p "$GOPATH" "$GOMODCACHE" "$GOCACHE"

need_cmd() {
    command -v "$1" >/dev/null 2>&1 || {
        echo "install.sh: не найдена команда '$1'" >&2
        exit 1
    }
}
need_cmd curl
need_cmd unzip
need_cmd go
need_cmd tar

os="$(uname -s)"
arch="$(uname -m)"
case "$os" in
    Linux)
        case "$arch" in
            x86_64|amd64) asset="protoc-${PROTOC_VERSION}-linux-x86_64.zip" ;;
            aarch64|arm64) asset="protoc-${PROTOC_VERSION}-linux-aarch_64.zip" ;;
            *) echo "install.sh: неподдерживаемая архитектура Linux: $arch" >&2; exit 1 ;;
        esac
        ;;
    Darwin)
        case "$arch" in
            x86_64) asset="protoc-${PROTOC_VERSION}-osx-x86_64.zip" ;;
            arm64) asset="protoc-${PROTOC_VERSION}-osx-aarch_64.zip" ;;
            *) echo "install.sh: неподдерживаемая архитектура macOS: $arch" >&2; exit 1 ;;
        esac
        ;;
    *)
        echo "install.sh: для $os используйте tools/proto/install.ps1 или WSL" >&2
        exit 1
        ;;
esac

current=""
if [ -x "$PROTOC_DIR/bin/protoc" ]; then
    current="$("$PROTOC_DIR/bin/protoc" --version 2>/dev/null | awk '{print $2}' || true)"
fi
if [ "$current" != "$PROTOC_VERSION" ]; then
    tmp="$(mktemp -d)"
    trap 'rm -rf "$tmp"' EXIT
    url="https://github.com/protocolbuffers/protobuf/releases/download/v${PROTOC_VERSION}/${asset}"
    echo "Скачиваю protoc ${PROTOC_VERSION}: $url"
    curl -fL --retry 3 --connect-timeout 15 -o "$tmp/protoc.zip" "$url"
    rm -rf "$PROTOC_DIR"
    mkdir -p "$PROTOC_DIR"
    unzip -q "$tmp/protoc.zip" -d "$PROTOC_DIR"
    chmod +x "$PROTOC_DIR/bin/protoc"
fi

echo "Устанавливаю protoc-gen-go ${PROTOC_GEN_GO_VERSION}"
GOBIN="$BIN_DIR" go install "google.golang.org/protobuf/cmd/protoc-gen-go@${PROTOC_GEN_GO_VERSION}"
echo "Устанавливаю protoc-gen-go-grpc ${PROTOC_GEN_GO_GRPC_VERSION}"
GOBIN="$BIN_DIR" go install "google.golang.org/grpc/cmd/protoc-gen-go-grpc@${PROTOC_GEN_GO_GRPC_VERSION}"

echo
echo "Готово:"
echo "  $PROTOC_DIR/bin/protoc   $("$PROTOC_DIR/bin/protoc" --version)"
echo "  $BIN_DIR/protoc-gen-go   $("$BIN_DIR/protoc-gen-go" --version)"
echo "  $BIN_DIR/protoc-gen-go-grpc   $("$BIN_DIR/protoc-gen-go-grpc" --version)"
