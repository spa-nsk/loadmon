# Генерирует protocol\*.pb.go закреплённым protoc (Windows).
$ErrorActionPreference = 'Stop'
$Root = Split-Path -Parent (Split-Path -Parent (Split-Path -Parent $MyInvocation.MyCommand.Path))
$Tools = if ($env:TOOLS_DIR) { $env:TOOLS_DIR } else { Join-Path $Root '.tools' }
$Protoc = Join-Path $Tools 'protoc\bin\protoc.exe'
$GenGo = Join-Path $Tools 'bin\protoc-gen-go.exe'
$GenGoGrpc = Join-Path $Tools 'bin\protoc-gen-go-grpc.exe'
if (-not (Test-Path $Protoc) -or -not (Test-Path $GenGo) -or -not (Test-Path $GenGoGrpc)) {
    throw "Компилятор не установлен: запустите tools\proto\install.ps1"
}
Push-Location (Join-Path $Root 'protocol')
try {
    & $Protoc -I . -I (Join-Path $Tools 'protoc\include') `
        "--plugin=protoc-gen-go=$GenGo" `
        "--plugin=protoc-gen-go-grpc=$GenGoGrpc" `
        --go_out=. --go_opt=paths=source_relative `
        --go-grpc_out=. --go-grpc_opt=paths=source_relative `
        (Get-ChildItem -Filter *.proto | ForEach-Object { $_.Name })
    Get-ChildItem -Filter *.pb.go | ForEach-Object { gofmt -w $_.FullName }
    Write-Host "Сгенерировано: $((Get-ChildItem -Filter *.pb.go).Name -join ', ')"
} finally {
    Pop-Location
}
