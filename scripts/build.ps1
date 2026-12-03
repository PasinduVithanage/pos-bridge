$ErrorActionPreference = 'Stop'
$Repo = Split-Path -Parent $PSScriptRoot
$env:GOCACHE = Join-Path $Repo '.cache\go-build'
$Bin = Join-Path $Repo 'bin'
New-Item -ItemType Directory -Force -Path $env:GOCACHE,$Bin | Out-Null
Push-Location $Repo
try {
	powershell.exe -NoProfile -ExecutionPolicy Bypass -File (Join-Path $PSScriptRoot 'build-pixel-helper.ps1')
    go build -trimpath -ldflags '-s -w -H=windowsgui' -o "$Bin\posbridge-agent.exe" ./cmd/agent
    go build -trimpath -ldflags '-s -w -H=windowsgui' -o "$Bin\posbridge-ui.exe" ./cmd/ui
    go build -trimpath -ldflags '-s -w' -o "$Bin\posbridge-driver-helper.exe" ./cmd/driver-helper
	$Logo = Join-Path $Repo 'assets\Group 78.png'
	$Icon = Join-Path $Bin 'posbridge-icon.ico'
	Copy-Item -LiteralPath $Logo -Destination (Join-Path $Bin 'posbridge-logo.png') -Force
	$Png = [System.IO.File]::ReadAllBytes($Logo)
	$Width = ([int]$Png[16] -shl 24) -bor ([int]$Png[17] -shl 16) -bor ([int]$Png[18] -shl 8) -bor [int]$Png[19]
	$Height = ([int]$Png[20] -shl 24) -bor ([int]$Png[21] -shl 16) -bor ([int]$Png[22] -shl 8) -bor [int]$Png[23]
	$Stream = [System.IO.File]::Create($Icon)
	$Writer = [System.IO.BinaryWriter]::new($Stream)
	try {
		$Writer.Write([uint16]0); $Writer.Write([uint16]1); $Writer.Write([uint16]1)
		$Writer.Write([byte]$(if ($Width -ge 256) { 0 } else { $Width }))
		$Writer.Write([byte]$(if ($Height -ge 256) { 0 } else { $Height }))
		$Writer.Write([byte]0); $Writer.Write([byte]0); $Writer.Write([uint16]1); $Writer.Write([uint16]32)
		$Writer.Write([uint32]$Png.Length); $Writer.Write([uint32]22); $Writer.Write($Png)
	} finally { $Writer.Dispose(); $Stream.Dispose() }
    Get-ChildItem $Bin\*.exe | Select-Object Name,Length
} finally { Pop-Location }

