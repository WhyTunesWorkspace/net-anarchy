param(
    [string]$Version = "dev",
    [string]$ZapretVersion = "latest",
    [string]$OutputDir = "dist",
    [switch]$SkipDownload
)

$ErrorActionPreference = "Stop"

$root = Split-Path -Parent $PSScriptRoot
Push-Location $root
try {
    $go = (Get-Command go -ErrorAction SilentlyContinue).Source
    if (-not $go) { $go = "C:\Program Files\Go\bin\go.exe" }
    if (-not (Test-Path $go)) { throw "Go not found. Install Go 1.22+." }

    $output = Join-Path $root $OutputDir
    $package = Join-Path $output "package"
    $cache = Join-Path $output "cache"

    if (Test-Path $package) { Remove-Item -Recurse -Force $package }
    New-Item -ItemType Directory -Force -Path $package, $cache | Out-Null

    Write-Host "Building netanarchy.exe ($Version)..."
    & $go build -trimpath -ldflags "-s -w -X main.version=$Version" -o (Join-Path $package "netanarchy.exe") ./cmd/netanarchy
    if ($LASTEXITCODE -ne 0) { throw "go build failed" }

    Copy-Item README.md, LICENSE, netanarchy-admin.cmd, kill-all.cmd $package
    Copy-Item -Recurse configs, docs, scripts, third_party $package
    Copy-Item (Join-Path $root "configs\config.installer.json") (Join-Path $package "config.json")
    Set-Content -Path (Join-Path $package "VERSION.txt") -Value $Version -Encoding ASCII

    if (-not $SkipDownload) {
        $headers = @{ "User-Agent" = "netanarchy-packager" }
        if ($ZapretVersion -eq "latest") {
            $releaseUrl = "https://api.github.com/repos/Flowseal/zapret-discord-youtube/releases/latest"
        } else {
            $releaseUrl = "https://api.github.com/repos/Flowseal/zapret-discord-youtube/releases/tags/$ZapretVersion"
        }
        Write-Host "Resolving zapret bundle: $releaseUrl"
        $release = Invoke-RestMethod -Uri $releaseUrl -Headers $headers -TimeoutSec 60
        $asset = $release.assets | Where-Object { $_.name -match '\.zip$' } | Select-Object -First 1
        if (-not $asset) { throw "No zip asset found in zapret release $($release.tag_name)" }

        $zip = Join-Path $cache $asset.name
        if (-not (Test-Path $zip)) {
            Write-Host "Downloading $($asset.name) ($([Math]::Round($asset.size / 1MB, 1)) MB)..."
            Invoke-WebRequest -Uri $asset.browser_download_url -OutFile $zip -UseBasicParsing -TimeoutSec 300
        }

        $extract = Join-Path $cache ("zapret-" + $release.tag_name)
        if (Test-Path $extract) { Remove-Item -Recurse -Force $extract }
        Write-Host "Extracting zapret..."
        Expand-Archive -Path $zip -DestinationPath $extract -Force

        $binDir = Get-ChildItem $extract -Recurse -Directory -Filter bin |
            Where-Object { Test-Path (Join-Path $_.FullName "winws.exe") } |
            Select-Object -First 1
        if (-not $binDir) { throw "winws.exe not found in the zapret bundle" }

        Copy-Item $binDir.FullName (Join-Path $package "bin") -Recurse -Force
        $listsDir = Join-Path $binDir.Parent.FullName "lists"
        if (Test-Path $listsDir) {
            Copy-Item $listsDir (Join-Path $package "lists") -Recurse -Force
        }

        $versionFile = Join-Path $package "third_party\zapret-VERSION.txt"
        @(
            "zapret bundle: $($release.tag_name)",
            "asset: $($asset.name)",
            "source: $($asset.browser_download_url)"
        ) | Set-Content -Path $versionFile -Encoding UTF8
    } else {
        Write-Warning "SkipDownload set: package will not contain winws/bin or lists."
    }

    $zipOut = Join-Path $output "netanarchy-$Version-windows-amd64.zip"
    if (Test-Path $zipOut) { Remove-Item -Force $zipOut }
    Write-Host "Creating portable archive..."
    Compress-Archive -Path (Join-Path $package "*") -DestinationPath $zipOut -Force

    Write-Host ""
    Write-Host "Package ready: $package"
    Write-Host "Portable archive: $zipOut"
} finally {
    Pop-Location
}
