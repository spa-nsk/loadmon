# Компилятор protobuf

Закреплённые версии:

- `protoc` 35.1;
- `protoc-gen-go` v1.36.11;
- `protoc-gen-go-grpc` v1.6.2.

Установка (Linux/macOS):

```sh
make proto-tools
# или
tools/proto/install.sh
```

Генерация `protocol/*.pb.go`:

```sh
make proto
# или
tools/proto/generate.sh
```

Инструменты ставятся в `.tools/` (каталог исключён из git), исходники
`protocol/*.proto` и сгенерированные `protocol/*.pb.go` коммитятся.

Windows PowerShell:

```powershell
powershell -ExecutionPolicy Bypass -File tools\proto\install.ps1
powershell -ExecutionPolicy Bypass -File tools\proto\generate.ps1
```

Либо WSL и `make proto`.
