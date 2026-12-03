param([switch]$UI)
$ErrorActionPreference = 'Stop'
$Repo = Split-Path -Parent $PSScriptRoot
$Bin = Join-Path $Repo 'bin'
$env:POSBRIDGE_CONFIG_DIR = Join-Path $Repo '.posbridge'
New-Item -ItemType Directory -Force -Path $env:POSBRIDGE_CONFIG_DIR | Out-Null
if (-not (Test-Path "$Bin\posbridge-agent.exe")) { & "$PSScriptRoot\build.ps1" }
$existing = Get-Process posbridge-agent -ErrorAction SilentlyContinue
if (-not $existing) { Start-Process -FilePath "$Bin\posbridge-agent.exe" -ArgumentList '-dev' -WorkingDirectory $Repo -WindowStyle Hidden }
$health = 'http://127.0.0.1:17321/v1/health'
$ready = $false
for ($i=0; $i -lt 40; $i++) { try { $result = Invoke-RestMethod $health -TimeoutSec 1; if ($result.status -eq 'ready') { $ready=$true; break } } catch { Start-Sleep -Milliseconds 250 } }
if (-not $ready) { throw 'Agent did not become healthy.' }
Write-Host "Agent ready: $health" -ForegroundColor Green
if ($UI) { Start-Process -FilePath "$Bin\posbridge-ui.exe" -WorkingDirectory $Repo }

