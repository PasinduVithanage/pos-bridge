$ErrorActionPreference = 'Stop'
$Repo = Split-Path -Parent $PSScriptRoot
$env:GOCACHE = Join-Path $Repo '.cache\go-build'
New-Item -ItemType Directory -Force -Path $env:GOCACHE | Out-Null
Push-Location $Repo
try {
    if (-not (Get-Command go -ErrorAction SilentlyContinue)) { throw 'Go is required.' }
    if (-not (Get-Command git -ErrorAction SilentlyContinue)) { throw 'Git is required.' }
    go version
    git --version
    go mod verify
    $required = @('cmd\agent','cmd\ui','cmd\driver-helper','internal','ui','docs','scripts')
    foreach ($path in $required) { if (-not (Test-Path $path)) { throw "Missing required path: $path" } }
    $port = 17321
    $listeners = [System.Net.NetworkInformation.IPGlobalProperties]::GetIPGlobalProperties().GetActiveTcpListeners() | Where-Object { $_.Port -eq $port }
    if ($listeners) { Write-Warning "Development port $port is already listening." } else { Write-Host "Development port $port is available." }
    Write-Host 'Repository checks passed.' -ForegroundColor Green
} finally { Pop-Location }

