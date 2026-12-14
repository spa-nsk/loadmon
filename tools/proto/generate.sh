#!/usr/bin/env bash
# Генерирует protocol/*.pb.go из protocol/*.proto.
# Требует tools/proto/install.sh (или make proto-tools).
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
TOOLS_DIR="${TOOLS_DIR:-$ROOT/.tools}"
PROTOC="$TOOLS_DIR/protoc/bin/protoc"
BIN_DIR="$TOOLS_DIR/bin"

if [ ! -x "$PROTOC" ] || [ ! -x "$BIN_DIR/protoc-gen-go" ] || [ ! -x "$BIN_DIR/protoc-gen-go-grpc" ]; then
    echo "generate.sh: компилятор не установлен, запустите tools/proto/install.sh" >&2
    exit 1
fi

cd "$ROOT/protocol"
"$PROTOC" \
    -I . \
    -I "$TOOLS_DIR/protoc/include" \
    --plugin="protoc-gen-go=$BIN_DIR/protoc-gen-go" \
    --plugin="protoc-gen-go-grpc=$BIN_DIR/protoc-gen-go-grpc" \
    --go_out=. --go_opt=paths=source_relative \
    --go-grpc_out=. --go-grpc_opt=paths=source_relative \
    ./*.proto
gofmt -w ./*.pb.go
echo "Сгенерировано: $(printf '%s ' ./*.pb.go)"
