param(
    [string]$Config = "config.json"
)

$ErrorActionPreference = "Stop"

$root = Split-Path -Parent $PSScriptRoot
$exe = Join-Path $root "clearway.exe"
if (-not (Test-Path $exe)) {
    $exe = Join-Path $root "dist\clearway.exe"
}
if (-not (Test-Path $exe)) {
    throw "clearway.exe not found. Build it first: .\scripts\build.ps1"
}

$principal = New-Object Security.Principal.WindowsPrincipal(
    [Security.Principal.WindowsIdentity]::GetCurrent()
)
if (-not $principal.IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)) {
    Write-Host "Clearway needs administrator rights for winws/WinDivert." -ForegroundColor Yellow
    Write-Host "Right-click PowerShell -> Run as administrator, then retry." -ForegroundColor Yellow
    exit 1
}

Push-Location $root
try {
    & $exe -config $Config
} finally {
    Pop-Location
}
