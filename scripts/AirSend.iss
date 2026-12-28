#define AppFile "轻送 AirSend.exe"
#define RunKey "Software\Microsoft\Windows\CurrentVersion\Run"
[Setup]
AppId=AirSend.Echogithu
AppName=轻送 AirSend
AppVersion={#Version}
VersionInfoVersion={#NumericVersion}
AppPublisher=AirSend contributors
DefaultDirName={localappdata}\Programs\AirSend
DisableDirPage=yes
DisableProgramGroupPage=yes
PrivilegesRequired=lowest
ArchitecturesAllowed=x64compatible
CloseApplications=no
RestartApplications=no
WizardStyle=modern
SetupIconFile=..\icons\AirSend.ico
UninstallDisplayIcon={app}\{#AppFile}
OutputDir={#BuildDir}
#ifndef Sandbox
OutputBaseFilename=AirSend-Setup
#endif
Compression=lzma2
SolidCompression=yes
#ifdef Sandbox
CreateUninstallRegKey=no
UsePreviousAppDir=no
UsePreviousTasks=no
OutputBaseFilename=AirSend-TestSetup
#endif

[Languages]
Name: "zh"; MessagesFile: "compiler:Languages\ChineseSimplified.isl"
Name: "en"; MessagesFile: "compiler:Default.isl"

#ifndef Sandbox
[Tasks]
Name: "desktopicon"; Description: "{cm:CreateDesktopIcon}"; Flags: unchecked
Name: "login"; Description: "登录 Windows 时启动轻送"; Flags: unchecked; Check: CanAddLogin

[Icons]
Name: "{userprograms}\轻送 AirSend"; Filename: "{app}\{#AppFile}"
Name: "{userdesktop}\轻送 AirSend"; Filename: "{app}\{#AppFile}"; Tasks: desktopicon

[Registry]
Root: HKCU; Subkey: "{#RunKey}"; ValueType: string; ValueName: "AirSend"; ValueData: """{app}\{#AppFile}"" -login"; Tasks: login; Flags: createvalueifdoesntexist; Check: CanAddLogin
#endif

[Files]
Source: "{#BuildDir}\{#AppFile}"; DestName: "maintenance.exe"; Flags: dontcopy
Source: "..\LICENSE"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\THIRD-PARTY.txt"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\docs\先看这里.txt"; DestDir: "{app}"; Flags: ignoreversion
Source: "{#BuildDir}\{#AppFile}"; DestDir: "{app}"; Flags: ignoreversion; AfterInstall: StartAndCheck

[Code]
var StartupError: String;

function GetCustomSetupExitCode: Integer;
begin
  Result := 0;
  if StartupError <> '' then Result := 10;
end;

procedure CurPageChanged(Page: Integer);
begin
  if (Page = wpFinished) and (StartupError <> '') then begin
    WizardForm.FinishedHeadingLabel.Caption := '新版未能启动';
    WizardForm.FinishedLabel.Caption := StartupError;
  end;
end;

function CanAddLogin: Boolean;
begin
  Result := not FileExists(ExpandConstant('{userstartup}\轻送 AirSend.lnk')) and
            not RegValueExists(HKCU, '{#RunKey}', 'AirSend');
end;

function AppPath: String;
begin
  Result := ExpandConstant('{app}\{#AppFile}');
end;

function ExtraArgs: String;
begin
#ifdef Sandbox
  Result := ' -local 19886 -ip 127.0.0.1 -port 19885 -data "' + ExpandConstant('{app}\..\data') + '"';
#else
  Result := '';
#endif
end;

function CheckApp(Helper, Action: String): Boolean;
var Code: Integer;
begin
  Result := Exec(Helper, '-maintenance ' + Action + ' -target "' + AppPath + '"' + ExtraArgs,
                 '', SW_HIDE, ewWaitUntilTerminated, Code) and (Code = 0);
end;

function PrepareToInstall(var NeedsRestart: Boolean): String;
begin
  Result := '';
  if not FileExists(ExpandConstant('{tmp}\maintenance.exe')) then ExtractTemporaryFile('maintenance.exe');
  if not CheckApp(ExpandConstant('{tmp}\maintenance.exe'), 'prepare') then
    Result := '请等配对或传输结束，从托盘退出旧版轻送，再点重试。';
  if (Result = '') and FileExists(AppPath) then
    if not CopyFile(AppPath, ExpandConstant('{tmp}\previous.exe'), False) then
      Result := '原程序无法备份，请检查文件权限和磁盘空间。';
end;

procedure StartAndCheck;
var Code: Integer;
    Args, Backup: String;
begin
  Args := ExtraArgs;
  if WizardSilent then Args := Args + ' -quiet';
#ifdef Sandbox
  if ExpandConstant('{param:FAILHEALTH|0}') <> '1' then
#endif
  if Exec(AppPath, Args, '', SW_SHOWNORMAL, ewNoWait, Code) and
     CheckApp(ExpandConstant('{tmp}\maintenance.exe'), 'health') then Exit;
  Backup := ExpandConstant('{tmp}\previous.exe');
  StartupError := '请检查管理端口是否被占用，再重新打开轻送。';
  if FileExists(Backup) then begin
    if CopyFile(Backup, AppPath, False) then begin
      StartupError := '已恢复原程序。请检查本机管理端口后重试。';
      Exec(AppPath, Args, '', SW_SHOWNORMAL, ewNoWait, Code);
    end else if CopyFile(Backup, AppPath + '.backup', True) then
      StartupError := '请退出轻送后用安装目录中的 .backup 文件恢复旧版。'
    else StartupError := '无法恢复程序，请退出轻送后重新安装旧版。设置和收件仍在。';
  end;
  Log(StartupError);
end;

function InitializeUninstall: Boolean;
begin
  Result := not FileExists(AppPath) or CheckApp(AppPath, 'prepare');
  if not Result then MsgBox('请等传输结束并退出轻送，再卸载。', mbError, MB_OK);
end;

#ifndef Sandbox
procedure CurUninstallStepChanged(Step: TUninstallStep);
var Value, Prefix, Link: String;
    Shell, Shortcut: Variant;
begin
  if Step <> usUninstall then Exit;
  Prefix := '"' + AppPath + '" ';
  if RegQueryStringValue(HKCU, '{#RunKey}', 'AirSend', Value) and
    ((Value = Prefix + '-login') or (Value = Prefix + '-login -https') or (Pos(Prefix + '-quiet -home ', Value) = 1)) then
    RegDeleteValue(HKCU, '{#RunKey}', 'AirSend');
  Link := ExpandConstant('{userstartup}\轻送 AirSend.lnk');
  if FileExists(Link) then begin
    Shell := CreateOleObject('WScript.Shell');
    Shortcut := Shell.CreateShortcut(Link);
    if CompareText(Shortcut.TargetPath, AppPath) = 0 then DeleteFile(Link);
  end;
end;
#endif
