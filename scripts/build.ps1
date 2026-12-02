param(
    [string]$Version = "dev",
    [string]$Output = "dist\netanarchy.exe"
)

$ErrorActionPreference = "Stop"

$go = (Get-Command go -ErrorAction SilentlyContinue).Source
if (-not $go) { $go = "C:\Program Files\Go\bin\go.exe" }
if (-not (Test-Path $go)) { throw "Go not found. Install Go 1.22+ or set PATH." }

$outDir = Split-Path -Parent $Output
if ($outDir) { New-Item -ItemType Directory -Force -Path $outDir | Out-Null }

Write-Host "Building Net Anarchy $Version -> $Output"
& $go build -trimpath -ldflags "-s -w -X main.version=$Version" -o $Output ./cmd/netanarchy
if ($LASTEXITCODE -ne 0) { throw "go build failed with exit code $LASTEXITCODE" }
Write-Host "Done: $Output"
