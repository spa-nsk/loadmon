# Устанавливает закреплённые protoc и Go-плагины в .tools\ (Windows PowerShell).
# Запуск: powershell -ExecutionPolicy Bypass -File tools\proto\install.ps1
$ErrorActionPreference = 'Stop'

$Root = Split-Path -Parent (Split-Path -Parent (Split-Path -Parent $MyInvocation.MyCommand.Path))
$Tools = if ($env:TOOLS_DIR) { $env:TOOLS_DIR } else { Join-Path $Root '.tools' }
$ProtocVersion = if ($env:PROTOC_VERSION) { $env:PROTOC_VERSION } else { '35.1' }
$GenGoVersion = if ($env:PROTOC_GEN_GO_VERSION) { $env:PROTOC_GEN_GO_VERSION } else { 'v1.36.11' }
$GenGoGrpcVersion = if ($env:PROTOC_GEN_GO_GRPC_VERSION) { $env:PROTOC_GEN_GO_GRPC_VERSION } else { 'v1.6.2' }

$ProtocDir = Join-Path $Tools 'protoc'
$BinDir = Join-Path $Tools 'bin'
$GoPath = Join-Path $Tools 'gopath'
$GoModCache = Join-Path $GoPath 'pkg\mod'
$GoCache = Join-Path $Tools 'gocache'
New-Item -ItemType Directory -Force -Path $ProtocDir, $BinDir, $GoPath, $GoModCache, $GoCache | Out-Null

$ProtocExe = Join-Path $ProtocDir 'bin\protoc.exe'
$Current = if (Test-Path $ProtocExe) { (& $ProtocExe --version) -replace '^libprotoc\s+', '' } else { '' }
if ($Current -ne $ProtocVersion) {
    $Url = "https://github.com/protocolbuffers/protobuf/releases/download/v$ProtocVersion/protoc-$ProtocVersion-win64.zip"
    $Zip = Join-Path $env:TEMP "protoc-$ProtocVersion.zip"
    Write-Host "Скачиваю protoc $ProtocVersion..."
    Invoke-WebRequest -Uri $Url -OutFile $Zip
    Remove-Item -Recurse -Force $ProtocDir -ErrorAction SilentlyContinue
    Expand-Archive -Path $Zip -DestinationPath $ProtocDir -Force
}

$env:GOBIN = $BinDir
$env:GOPATH = $GoPath
$env:GOMODCACHE = $GoModCache
$env:GOCACHE = $GoCache
Write-Host "Устанавливаю protoc-gen-go $GenGoVersion..."
go install "google.golang.org/protobuf/cmd/protoc-gen-go@$GenGoVersion"
Write-Host "Устанавливаю protoc-gen-go-grpc $GenGoGrpcVersion..."
go install "google.golang.org/grpc/cmd/protoc-gen-go-grpc@$GenGoGrpcVersion"

Write-Host "Готово: $ProtocDir\bin\protoc.exe"
& $ProtocExe --version
