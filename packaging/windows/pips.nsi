Unicode True
!include "LogicLib.nsh"
Name "PowerIPScanner"
OutFile "..\..\dist\PIPS-Setup-x64.exe"
InstallDir "$PROGRAMFILES64\PIPS"
InstallDirRegKey HKLM "Software\PowerIPScanner" "InstallDir"
RequestExecutionLevel admin
SetCompressor /SOLID lzma
Icon "pips.ico"
UninstallIcon "pips.ico"

VIProductVersion "0.1.0.0"
VIAddVersionKey "ProductName" "PowerIPScanner"
VIAddVersionKey "CompanyName" "PIPS Project"
VIAddVersionKey "FileDescription" "PowerIPScanner test installer"
VIAddVersionKey "FileVersion" "0.1.0"
VIAddVersionKey "LegalCopyright" "Internal test build"

Page directory
Page instfiles
UninstPage uninstConfirm
UninstPage instfiles

Section "PowerIPScanner" SEC_MAIN
  SetShellVarContext all
  SetRegView 64
  SetOutPath "$INSTDIR"
  File "..\..\dist\windows-x64\pips.exe"
  File "..\..\dist\windows-x64\pips-tray.exe"
  WriteUninstaller "$INSTDIR\Uninstall.exe"

  CreateDirectory "$SMPROGRAMS\PowerIPScanner"
  CreateShortcut "$SMPROGRAMS\PowerIPScanner\Открыть PowerIPScanner.lnk" "$INSTDIR\pips-tray.exe"
  CreateShortcut "$SMPROGRAMS\PowerIPScanner\Удалить PowerIPScanner.lnk" "$INSTDIR\Uninstall.exe"
  WriteRegStr HKLM "Software\Microsoft\Windows\CurrentVersion\Run" "PIPS Tray" '"$INSTDIR\pips-tray.exe" --url http://127.0.0.1:7070'

  nsExec::ExecToLog '"$SYSDIR\sc.exe" stop PIPS'
  nsExec::ExecToLog '"$SYSDIR\sc.exe" delete PIPS'
  nsExec::ExecToLog '"$SYSDIR\sc.exe" create PIPS binPath= "\"$INSTDIR\pips.exe\" service" start= auto DisplayName= "PowerIPScanner"'
  Pop $0
  ${If} $0 != 0
    MessageBox MB_ICONSTOP "Не удалось создать службу PIPS (код $0)."
    Abort
  ${EndIf}
  nsExec::ExecToLog '"$SYSDIR\sc.exe" description PIPS "PowerIPScanner local web and network scanning service"'
  nsExec::ExecToLog '"$SYSDIR\sc.exe" failure PIPS reset= 86400 actions= restart/3000/restart/10000/""/0'
  nsExec::ExecToLog '"$SYSDIR\sc.exe" start PIPS'
  Pop $0
  ${If} $0 != 0
    MessageBox MB_ICONSTOP "Служба PIPS установлена, но не запустилась (код $0)."
    Abort
  ${EndIf}

  Exec '"$INSTDIR\pips-tray.exe" --url http://127.0.0.1:7070'

  WriteRegStr HKLM "Software\PowerIPScanner" "InstallDir" "$INSTDIR"
  WriteRegStr HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\PowerIPScanner" "DisplayName" "PowerIPScanner"
  WriteRegStr HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\PowerIPScanner" "DisplayIcon" "$INSTDIR\pips-tray.exe"
  WriteRegStr HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\PowerIPScanner" "UninstallString" '"$INSTDIR\Uninstall.exe"'
  WriteRegStr HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\PowerIPScanner" "QuietUninstallString" '"$INSTDIR\Uninstall.exe" /S'
  WriteRegStr HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\PowerIPScanner" "DisplayVersion" "0.1.0"
  WriteRegDWORD HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\PowerIPScanner" "NoModify" 1
  WriteRegDWORD HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\PowerIPScanner" "NoRepair" 1
SectionEnd

Section "Uninstall"
  SetShellVarContext all
  SetRegView 64
  nsExec::ExecToLog '"$SYSDIR\taskkill.exe" /F /IM pips-tray.exe'
  nsExec::ExecToLog '"$SYSDIR\sc.exe" stop PIPS'
  nsExec::ExecToLog '"$SYSDIR\sc.exe" delete PIPS'
  DeleteRegValue HKLM "Software\Microsoft\Windows\CurrentVersion\Run" "PIPS Tray"
  DeleteRegKey HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\PowerIPScanner"
  DeleteRegKey HKLM "Software\PowerIPScanner"
  Delete "$SMPROGRAMS\PowerIPScanner\Открыть PowerIPScanner.lnk"
  Delete "$SMPROGRAMS\PowerIPScanner\Удалить PowerIPScanner.lnk"
  RMDir "$SMPROGRAMS\PowerIPScanner"
  Delete "$INSTDIR\pips.exe"
  Delete "$INSTDIR\pips-tray.exe"
  Delete "$INSTDIR\Uninstall.exe"
  RMDir "$INSTDIR"
  MessageBox MB_ICONINFORMATION "PowerIPScanner удалён. Сохранённые сканы оставлены в %ProgramData%\PIPS."
SectionEnd
