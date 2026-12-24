; The MissionFlow installer for Windows. The release workflow builds it with:
;
;   makensis -DVERSION=2026.12.21 -DNUMBER=2026.12.21 -DAPP=MissionFlow.exe \
;     -DCOMMAND=missionflow-command.exe -DOUTFILE=setup.exe installer.nsi
;
; It installs for the person running it only (no administrator needed), into
; their own Programs folder, so the app can update itself without a prompt.
; The data and the key are not in the install folder, so uninstalling keeps
; them.
;
; /S installs silently. /RELAUNCH opens MissionFlow afterwards: the app's own
; updater runs the new installer with both.

Unicode true
SetCompressor /SOLID lzma
RequestExecutionLevel user

!ifndef VERSION
  !error "Pass -DVERSION=1.2.3"
!endif
!ifndef NUMBER
  !define NUMBER "${VERSION}"
!endif
!ifndef APP
  !error "Pass -DAPP=path\to\MissionFlow.exe"
!endif
!ifndef COMMAND
  !error "Pass -DCOMMAND=path\to\missionflow-command.exe"
!endif
!ifndef OUTFILE
  !define OUTFILE "MissionFlow-${VERSION}-windows-x64-setup.exe"
!endif

!define NAME "MissionFlow"
!define EXE "MissionFlow.exe"
!define COMMAND_EXE "missionflow-command.exe"
!define UNINSTALL_KEY "Software\Microsoft\Windows\CurrentVersion\Uninstall\MissionFlow"
; WebView2, the part of Windows that draws the app's window.
!define WEBVIEW2_KEY "Microsoft\EdgeUpdate\Clients\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}"
!define WEBVIEW2_DOWNLOAD "https://go.microsoft.com/fwlink/p/?LinkId=2124703"

Name "${NAME}"
OutFile "${OUTFILE}"
InstallDir "$LOCALAPPDATA\Programs\MissionFlow"
InstallDirRegKey HKCU "${UNINSTALL_KEY}" "InstallLocation"
BrandingText "${NAME} ${VERSION}"

VIProductVersion "${NUMBER}.0"
VIAddVersionKey "ProductName" "${NAME}"
VIAddVersionKey "ProductVersion" "${VERSION}"
VIAddVersionKey "FileVersion" "${NUMBER}"
VIAddVersionKey "FileDescription" "${NAME} installer"
VIAddVersionKey "LegalCopyright" "Clutch Labs"

!include "MUI2.nsh"
!include "FileFunc.nsh"
!include "LogicLib.nsh"

!define MUI_ICON "..\icon.ico"
!define MUI_UNICON "..\icon.ico"
!define MUI_FINISHPAGE_RUN "$INSTDIR\${EXE}"
!define MUI_FINISHPAGE_RUN_TEXT "Open MissionFlow"

!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "English"

; Waits until the old MissionFlow.exe can be removed: during an update the
; app is still closing when this starts.
Function RemoveOldApp
  StrCpy $0 0
  ${Do}
    ClearErrors
    Delete "$INSTDIR\${EXE}"
    ${IfNot} ${Errors}
      Return
    ${EndIf}
    IntOp $0 $0 + 1
    ${If} $0 >= 120
      ${ExitDo}
    ${EndIf}
    Sleep 500
  ${Loop}
  MessageBox MB_ICONSTOP "MissionFlow is still open. Close it, then run this installer again." /SD IDOK
  Abort
FunctionEnd

; Offers to get WebView2 when this computer lacks it. Windows 11, and
; Windows 10 with current updates, already have it.
Function CheckWebView2
  ReadRegStr $1 HKLM "SOFTWARE\WOW6432Node\${WEBVIEW2_KEY}" "pv"
  ${If} $1 == ""
    ReadRegStr $1 HKCU "Software\${WEBVIEW2_KEY}" "pv"
  ${EndIf}
  ${If} $1 == ""
  ${OrIf} $1 == "0.0.0.0"
    MessageBox MB_YESNO|MB_ICONINFORMATION "MissionFlow needs Microsoft WebView2, which this computer doesn't have yet. Download it from Microsoft now?" /SD IDNO IDNO done
    ExecShell "open" "${WEBVIEW2_DOWNLOAD}"
    done:
  ${EndIf}
FunctionEnd

Section "MissionFlow"
  SetOutPath "$INSTDIR"
  Call RemoveOldApp
  File "/oname=${EXE}" "${APP}"
  File "/oname=${COMMAND_EXE}" "${COMMAND}"
  WriteUninstaller "$INSTDIR\Uninstall.exe"

  CreateShortcut "$SMPROGRAMS\${NAME}.lnk" "$INSTDIR\${EXE}"
  ${IfNot} ${Silent}
    CreateShortcut "$DESKTOP\${NAME}.lnk" "$INSTDIR\${EXE}"
  ${EndIf}

  WriteRegStr HKCU "${UNINSTALL_KEY}" "DisplayName" "${NAME}"
  WriteRegStr HKCU "${UNINSTALL_KEY}" "DisplayVersion" "${VERSION}"
  WriteRegStr HKCU "${UNINSTALL_KEY}" "Publisher" "Clutch Labs"
  WriteRegStr HKCU "${UNINSTALL_KEY}" "DisplayIcon" "$INSTDIR\${EXE}"
  WriteRegStr HKCU "${UNINSTALL_KEY}" "InstallLocation" "$INSTDIR"
  WriteRegStr HKCU "${UNINSTALL_KEY}" "UninstallString" '"$INSTDIR\Uninstall.exe"'
  WriteRegStr HKCU "${UNINSTALL_KEY}" "QuietUninstallString" '"$INSTDIR\Uninstall.exe" /S'
  WriteRegDWORD HKCU "${UNINSTALL_KEY}" "NoModify" 1
  WriteRegDWORD HKCU "${UNINSTALL_KEY}" "NoRepair" 1
  ${GetSize} "$INSTDIR" "/S=0K" $0 $1 $2
  WriteRegDWORD HKCU "${UNINSTALL_KEY}" "EstimatedSize" $0

  ${IfNot} ${Silent}
    Call CheckWebView2
  ${EndIf}

  ; The app's updater asks for the new version to open once it's in place.
  ${GetParameters} $R0
  ClearErrors
  ${GetOptions} $R0 "/RELAUNCH" $R1
  ${IfNot} ${Errors}
    Exec '"$INSTDIR\${EXE}"'
  ${EndIf}
SectionEnd

; Removes the program only. The data folder and the key stay, so
; reinstalling picks up where it left off.
Section "Uninstall"
  Delete "$INSTDIR\${EXE}"
  Delete "$INSTDIR\${COMMAND_EXE}"
  Delete "$INSTDIR\Uninstall.exe"
  RMDir "$INSTDIR"
  Delete "$SMPROGRAMS\${NAME}.lnk"
  Delete "$DESKTOP\${NAME}.lnk"
  DeleteRegKey HKCU "${UNINSTALL_KEY}"
SectionEnd
