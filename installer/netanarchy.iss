; Net Anarchy installer (Inno Setup 6)
; Build: iscc /DMyAppVersion=0.1.1 /DMyAppTag=v0.1.1 installer\netanarchy.iss

#define MyAppName "Net Anarchy"
#define MyAppPublisher "WhyTunesWorkspace"
#define MyAppURL "https://github.com/WhyTunesWorkspace/net-anarchy"
#define MyAppExeName "netanarchy.exe"

#ifndef MyAppVersion
#define MyAppVersion "0.0.0"
#endif
#ifndef MyAppTag
#define MyAppTag "v0.0.0"
#endif

[Setup]
AppId={{B6E2E3F1-5C0A-4B7E-9D2A-7F1C8E4A9B10}
AppName={#MyAppName}
AppVersion={#MyAppVersion}
AppVerName={#MyAppName} {#MyAppTag}
AppPublisher={#MyAppPublisher}
AppPublisherURL={#MyAppURL}
AppSupportURL={#MyAppURL}
AppUpdatesURL={#MyAppURL}/releases
DefaultDirName={autopf}\Net Anarchy
DefaultGroupName={#MyAppName}
DisableProgramGroupPage=yes
OutputDir=..\dist
OutputBaseFilename=netanarchy-{#MyAppTag}-setup
Compression=lzma2
SolidCompression=yes
WizardStyle=modern
PrivilegesRequired=admin
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
UninstallDisplayIcon={app}\{#MyAppExeName}
SetupLogging=yes
CloseApplications=yes
RestartApplications=no

[Languages]
Name: "russian"; MessagesFile: "compiler:Languages\Russian.isl"
Name: "english"; MessagesFile: "compiler:Default.isl"

[Tasks]
Name: "desktopicon"; Description: "Создать ярлык на рабочем столе"; GroupDescription: "Дополнительно:"; Flags: unchecked

[Files]
Source: "..\dist\package\*"; DestDir: "{app}"; Flags: ignoreversion recursesubdirs createallsubdirs; Excludes: "config.json"
Source: "..\dist\package\config.json"; DestDir: "{app}"; Flags: onlyifdoesntexist uninsneveruninstall

[Icons]
Name: "{group}\{#MyAppName}"; Filename: "{app}\netanarchy-admin.cmd"; WorkingDir: "{app}"; IconFilename: "{app}\{#MyAppExeName}"
Name: "{group}\Инструкция"; Filename: "{app}\docs\INSTALL.md"; WorkingDir: "{app}"
Name: "{autodesktop}\{#MyAppName}"; Filename: "{app}\netanarchy-admin.cmd"; WorkingDir: "{app}"; IconFilename: "{app}\{#MyAppExeName}"; Tasks: desktopicon

[Run]
Filename: "{app}\netanarchy-admin.cmd"; Description: "Запустить {#MyAppName}"; Flags: postinstall nowait skipifsilent shellexec
Filename: "{app}\docs\INSTALL.md"; Description: "Открыть инструкцию"; Flags: postinstall nowait skipifsilent shellexec unchecked

[UninstallDelete]
Type: filesandordirs; Name: "{app}\logs"

[Code]
function PrepareToInstall(var NeedsRestart: Boolean): String;
var
  ResultCode: Integer;
begin
  NeedsRestart := False;

  { Stop the running app and its winws children before replacing files. }
  Exec('taskkill.exe', '/F /IM netanarchy.exe /T', '', SW_HIDE, ewWaitUntilTerminated, ResultCode);
  Exec('taskkill.exe', '/F /IM winws.exe /T', '', SW_HIDE, ewWaitUntilTerminated, ResultCode);

  { WinDivert64.sys is held by the WinDivert kernel driver; stop it so the
    installer can replace the driver file. }
  Exec('sc.exe', 'stop WinDivert', '', SW_HIDE, ewWaitUntilTerminated, ResultCode);
  Exec('sc.exe', 'stop WinDivert1.4', '', SW_HIDE, ewWaitUntilTerminated, ResultCode);
  Exec('sc.exe', 'stop WinDivert64', '', SW_HIDE, ewWaitUntilTerminated, ResultCode);

  Exec('cmd.exe', '/c timeout /t 2 /nobreak >nul', '', SW_HIDE, ewWaitUntilTerminated, ResultCode);
  Result := '';
end;
