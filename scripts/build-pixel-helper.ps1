$ErrorActionPreference = 'Stop'
$Repo = Split-Path -Parent $PSScriptRoot
$Version = '1.0.4314.35'
$Cache = Join-Path $Repo ".cache\webview2-sdk-$Version"
$Package = Join-Path $Repo ".cache\Microsoft.Web.WebView2.$Version.nupkg"
$Bin = Join-Path $Repo 'bin'
$Compiler = 'C:\Windows\Microsoft.NET\Framework64\v4.0.30319\csc.exe'

if (-not (Test-Path -LiteralPath $Compiler)) { throw '.NET Framework C# compiler is required' }
if (-not (Test-Path -LiteralPath $Cache)) {
    New-Item -ItemType Directory -Force -Path (Split-Path $Package),$Cache | Out-Null
    if (-not (Test-Path -LiteralPath $Package)) {
        Invoke-WebRequest -Uri "https://www.nuget.org/api/v2/package/Microsoft.Web.WebView2/$Version" -OutFile $Package
    }
    tar -xf $Package -C $Cache
}

New-Item -ItemType Directory -Force -Path $Bin | Out-Null
$Core = Join-Path $Cache 'lib\net462\Microsoft.Web.WebView2.Core.dll'
$WinForms = Join-Path $Cache 'lib\net462\Microsoft.Web.WebView2.WinForms.dll'
$Loader = Join-Path $Cache 'runtimes\win-x64\native\WebView2Loader.dll'
$License = Join-Path $Cache 'LICENSE.txt'
$Notice = Join-Path $Cache 'NOTICE.txt'
$Output = Join-Path $Bin 'posbridge-pixel-print.exe'

& $Compiler /nologo /target:exe /optimize+ /platform:x64 /langversion:5 `
    /reference:System.dll /reference:System.Core.dll /reference:System.Drawing.dll `
    /reference:System.Web.Extensions.dll /reference:System.Windows.Forms.dll `
    "/reference:$Core" "/reference:$WinForms" "/out:$Output" `
    (Join-Path $Repo 'tools\pixelprint\Program.cs')
if ($LASTEXITCODE -ne 0) { throw 'pixel print helper compilation failed' }

Copy-Item -LiteralPath $Core,$WinForms,$Loader -Destination $Bin -Force
Copy-Item -LiteralPath $License -Destination (Join-Path $Bin 'WebView2-LICENSE.txt') -Force
Copy-Item -LiteralPath $Notice -Destination (Join-Path $Bin 'WebView2-NOTICE.txt') -Force
Get-Item -LiteralPath $Output,$Core,$WinForms,$Loader | Select-Object Name,Length
