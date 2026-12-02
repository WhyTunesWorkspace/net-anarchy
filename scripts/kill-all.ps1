param(
    [switch]$DeleteDriver
)

$ErrorActionPreference = "SilentlyContinue"

$principal = New-Object Security.Principal.WindowsPrincipal(
    [Security.Principal.WindowsIdentity]::GetCurrent()
)
if (-not $principal.IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)) {
    Write-Host "Requesting administrator rights..."
    $args = @(
        "-NoProfile",
        "-ExecutionPolicy", "Bypass",
        "-File", "`"$PSCommandPath`""
    )
    if ($DeleteDriver) { $args += "-DeleteDriver" }
    Start-Process powershell.exe -Verb RunAs -ArgumentList $args | Out-Null
    exit 0
}

Write-Host "Stopping Net Anarchy / winws processes..."
& taskkill.exe /F /IM netanarchy.exe /T 2>$null | Out-Null
& taskkill.exe /F /IM winws.exe /T 2>$null | Out-Null

Get-Process netanarchy, winws -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue
Start-Sleep -Milliseconds 500

$services = @("WinDivert", "WinDivert1.4", "WinDivert64")
foreach ($svc in $services) {
    & sc.exe stop $svc 2>$null | Out-Null
}

Start-Sleep -Seconds 2

if ($DeleteDriver) {
    foreach ($svc in $services) {
        & sc.exe delete $svc 2>$null | Out-Null
    }
    Write-Host "WinDivert service deleted."
}

Write-Host "Remaining processes:"
$left = Get-Process netanarchy, winws -ErrorAction SilentlyContinue
if ($left) {
    $left | Select-Object Id, ProcessName | Format-Table -AutoSize
    exit 1
}

Write-Host "WinDivert service status:"
& sc.exe query WinDivert 2>$null | Select-String -Pattern "STATE|STATUS" | ForEach-Object { $_.Line.Trim() }
Write-Host "Done."
