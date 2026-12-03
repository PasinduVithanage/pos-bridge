$ErrorActionPreference = 'Stop'
$Repo = Split-Path -Parent $PSScriptRoot
$env:GOCACHE = Join-Path $Repo '.cache\go-build'
New-Item -ItemType Directory -Force -Path $env:GOCACHE | Out-Null
Push-Location $Repo
try {
    $unformatted = gofmt -l cmd internal ui
    if ($unformatted) { throw "Unformatted Go files:`n$unformatted" }
    go vet ./...
    go test ./...
    if ($env:POSBRIDGE_RACE -eq '1') { go test -race ./... }
} finally { Pop-Location }

