param(
    [string]$Version = "dev",
    [string]$ZapretVersion = "latest"
)

$ErrorActionPreference = "Stop"

$root = Split-Path -Parent $PSScriptRoot
Push-Location $root
try {
    & (Join-Path $PSScriptRoot "package-release.ps1") -Version $Version -ZapretVersion $ZapretVersion
    if ($LASTEXITCODE -ne 0) { throw "package-release.ps1 failed" }

    $iscc = (Get-Command iscc.exe -ErrorAction SilentlyContinue).Source
    if (-not $iscc) {
        $candidates = @(
            "$env:LOCALAPPDATA\Programs\Inno Setup 6\ISCC.exe",
            "C:\Program Files (x86)\Inno Setup 6\ISCC.exe",
            "C:\Program Files\Inno Setup 6\ISCC.exe"
        )
        $iscc = $candidates | Where-Object { Test-Path $_ } | Select-Object -First 1
    }
    if (-not $iscc) {
        throw "Inno Setup 6 not found. Install it from https://jrsoftware.org/isdl.php"
    }

    $numericVersion = $Version.TrimStart("v")
    Write-Host "Building installer with $iscc ..."
    & $iscc "/DMyAppVersion=$numericVersion" "/DMyAppTag=$Version" "installer\netanarchy.iss"
    if ($LASTEXITCODE -ne 0) { throw "ISCC failed with exit code $LASTEXITCODE" }
} finally {
    Pop-Location
}
