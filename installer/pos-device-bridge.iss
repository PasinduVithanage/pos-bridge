[Setup]
AppName=POS Bridge
AppVersion=0.6.0
DefaultDirName={autopf}\POS Bridge
DefaultGroupName=POS Bridge
OutputBaseFilename=pos-bridge-setup
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
PrivilegesRequired=lowest
CloseApplications=yes
RestartApplications=no

[Files]
Source: "..\bin\posbridge-agent.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\bin\posbridge-ui.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\bin\posbridge-driver-helper.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\bin\posbridge-pixel-print.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\bin\Microsoft.Web.WebView2.Core.dll"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\bin\Microsoft.Web.WebView2.WinForms.dll"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\bin\WebView2Loader.dll"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\bin\WebView2-LICENSE.txt"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\bin\WebView2-NOTICE.txt"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\bin\posbridge-logo.png"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\bin\posbridge-icon.ico"; DestDir: "{app}"; Flags: ignoreversion

[Icons]
Name: "{group}\POS Device Bridge"; Filename: "{app}\posbridge-ui.exe"
Name: "{userstartup}\POS Bridge Agent"; Filename: "{app}\posbridge-agent.exe"; Parameters: ""

[Run]
Filename: "{app}\posbridge-agent.exe"; Description: "Start POS Device Bridge Agent"; Flags: nowait postinstall skipifsilent
Filename: "{app}\posbridge-ui.exe"; Description: "Open POS Device Bridge dashboard"; Flags: nowait postinstall skipifsilent

