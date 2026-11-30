#ifndef AppExeName
  #define AppExeName "tg-dlp-gui-windows-amd64.exe"
#endif

#ifndef OutputBaseName
  #define OutputBaseName "tg-dlp-GUI_v1.0.1.5_Windows_x64_Setup"
#endif

#ifndef AppVersionStr
  #define AppVersionStr "1.0.1.5"
#endif

[Setup]
AppId={{8E2E4C9A-7B1F-4C6A-9D2E-3F1A5B7C8D9E}
AppName=tg-dlp GUI
AppVersion={#AppVersionStr}
AppPublisher=YawStar Corporation
DefaultDirName={localappdata}\Programs\YawStar\tg-dlp-gui
DefaultGroupName=YawStar tg-dlp GUI
DisableProgramGroupPage=no
OutputBaseFilename={#OutputBaseName}
Compression=lzma2
SolidCompression=yes
PrivilegesRequired=lowest
ArchitecturesAllowed=x86 x64compatible

[Files]
Source: "{#SourceExePath}"; DestDir: "{app}"; DestName: "tg-dlp-gui.exe"; Flags: ignoreversion

[Icons]
Name: "{group}\tg-dlp GUI"; Filename: "{app}\tg-dlp-gui.exe"
Name: "{group}\Uninstall"; Filename: "{uninstallexe}"
Name: "{autodesktop}\tg-dlp GUI"; Filename: "{app}\tg-dlp-gui.exe"; Tasks: desktopicon

[Tasks]
Name: "desktopicon"; Description: "Create a desktop shortcut"; GroupDescription: "Additional icons:"; Flags: unchecked

[Run]
Filename: "{app}\tg-dlp-gui.exe"; Description: "Launch tg-dlp GUI"; Flags: nowait postinstall skipifsilent