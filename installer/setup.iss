#ifndef AppExeName
  #define AppExeName "tg-dlp-gui-windows-amd64.exe"
#endif

#ifndef OutputBaseName
  #define OutputBaseName "tg-dlp-gui-windows-amd64-setup"
#endif

[Setup]
AppId={{8E2E4C9A-7B1F-4C6A-9D2E-3F1A5B7C8D9E}
AppName=tg-dlp GUI
AppVersion=1.0.1.5
AppPublisher=YawStar Corporation
DefaultDirName={localappdata}\Programs\YawStar\tg-dlp-gui
DefaultGroupName=tg-dlp GUI
OutputDir=dist\installer
OutputBaseFilename={#OutputBaseName}
Compression=lzma2
SolidCompression=yes
PrivilegesRequired=lowest
ArchitecturesAllowed=x86 x64compatible
DisableProgramGroupPage=yes

[Files]
Source: "{#SourceExePath}"; DestDir: "{app}"; DestName: "tg-dlp-gui.exe"; Flags: ignoreversion

[Icons]
Name: "{autoprograms}\tg-dlp GUI"; Filename: "{app}\tg-dlp-gui.exe"
Name: "{autodesktop}\tg-dlp GUI"; Filename: "{app}\tg-dlp-gui.exe"; Tasks: desktopicon

[Tasks]
Name: "desktopicon"; Description: "Create a desktop shortcut"; GroupDescription: "Additional icons:"; Flags: unchecked

[Run]
Filename: "{app}\tg-dlp-gui.exe"; Description: "Launch tg-dlp GUI"; Flags: nowait postinstall skipifsilent