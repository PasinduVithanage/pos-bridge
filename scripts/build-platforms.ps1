$ErrorActionPreference = 'Stop'
$Repo = Split-Path -Parent $PSScriptRoot
$env:GOCACHE = Join-Path $Repo '.cache\go-build'
$Output = Join-Path $Repo 'dist\platforms'
New-Item -ItemType Directory -Force -Path $env:GOCACHE,$Output | Out-Null
$targets = @(
    @{ OS='linux'; Arch='amd64' }, @{ OS='linux'; Arch='arm64' },
    @{ OS='darwin'; Arch='amd64' }, @{ OS='darwin'; Arch='arm64' }
)
Push-Location $Repo
try {
    $env:CGO_ENABLED = '0'
    foreach ($target in $targets) {
        $env:GOOS = $target.OS; $env:GOARCH = $target.Arch
        $name = "pos-device-bridge-0.6.0-$($target.OS)-$($target.Arch)"
        $folder = Join-Path $Output $name
        New-Item -ItemType Directory -Force -Path $folder | Out-Null
        go build -trimpath -ldflags '-s -w' -o (Join-Path $folder 'posbridge-agent') ./cmd/agent
        if ($LASTEXITCODE -ne 0) { throw "agent build failed for $($target.OS)/$($target.Arch)" }
        go build -trimpath -ldflags '-s -w' -o (Join-Path $folder 'posbridge-ui') ./cmd/ui
        if ($LASTEXITCODE -ne 0) { throw "UI build failed for $($target.OS)/$($target.Arch)" }
        Copy-Item assets\'Group 78.png' (Join-Path $folder 'posbridge-logo.png') -Force
        Copy-Item README.md,docs\PLATFORMS.md,docs\SERIAL_DEVICES.md,docs\RAW_USB_HID.md,docs\PIXEL_PRINTING.md -Destination $folder -Force
        $archive = Join-Path $Output ($name + '.zip')
        Compress-Archive -Path (Join-Path $folder '*') -DestinationPath $archive -CompressionLevel Optimal -Force
        Get-FileHash -Algorithm SHA256 $archive
    }
} finally {
    Pop-Location
    Remove-Item Env:GOOS,Env:GOARCH,Env:CGO_ENABLED -ErrorAction SilentlyContinue
}
