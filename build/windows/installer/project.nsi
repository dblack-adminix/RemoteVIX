Unicode true
ManifestDPIAware true

!define REQUEST_EXECUTION_LEVEL "user"
!define UNINST_KEY_NAME "RemoteVIX"
!include "wails_tools.nsh"
!include "MUI2.nsh"

Name "RemoteVIX"
OutFile "..\..\bin\RemoteVIX-Setup.exe"
InstallDir "$LOCALAPPDATA\Programs\RemoteVIX"
InstallDirRegKey HKCU "${UNINST_KEY}" "InstallLocation"
VIProductVersion "${INFO_PRODUCTVERSION}.0"
VIFileVersion "${INFO_PRODUCTVERSION}.0"
VIAddVersionKey "ProductName" "RemoteVIX"
VIAddVersionKey "FileDescription" "RemoteVIX Setup"
VIAddVersionKey "FileVersion" "${INFO_PRODUCTVERSION}"
VIAddVersionKey "ProductVersion" "${INFO_PRODUCTVERSION}"

!define MUI_ICON "..\icon.ico"
!define MUI_UNICON "..\icon.ico"
!define MUI_ABORTWARNING
!define MUI_FINISHPAGE_RUN "$INSTDIR\RemoteVIX.exe"
!define MUI_FINISHPAGE_RUN_NOTCHECKED

!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "Russian"
!insertmacro MUI_LANGUAGE "English"

Function .onInit
    SetShellVarContext current
    !insertmacro wails.checkArchitecture
FunctionEnd

Section "RemoteVIX"
    SetShellVarContext current
    !insertmacro wails.webview2runtime
    SetOutPath "$INSTDIR"
    ClearErrors
    File "/oname=RemoteVIX.new.exe" "${ARG_WAILS_AMD64_BINARY}"
    IfErrors fail

    IfFileExists "$INSTDIR\RemoteVIX.exe" replace promote
replace:
    Delete "$INSTDIR\RemoteVIX.previous.exe"
    ClearErrors
    Rename "$INSTDIR\RemoteVIX.exe" "$INSTDIR\RemoteVIX.previous.exe"
    IfErrors running
promote:
    ClearErrors
    Rename "$INSTDIR\RemoteVIX.new.exe" "$INSTDIR\RemoteVIX.exe"
    IfErrors restore
    Delete "$INSTDIR\RemoteVIX.previous.exe"
    WriteUninstaller "$INSTDIR\uninstall.exe"

    SetRegView 64
    WriteRegStr HKCU "${UNINST_KEY}" "DisplayName" "RemoteVIX"
    WriteRegStr HKCU "${UNINST_KEY}" "Publisher" "RemoteVIX"
    WriteRegStr HKCU "${UNINST_KEY}" "DisplayVersion" "${INFO_PRODUCTVERSION}"
    WriteRegStr HKCU "${UNINST_KEY}" "InstallLocation" "$INSTDIR"
    WriteRegStr HKCU "${UNINST_KEY}" "DisplayIcon" "$INSTDIR\RemoteVIX.exe"
    WriteRegStr HKCU "${UNINST_KEY}" "UninstallString" "$\"$INSTDIR\uninstall.exe$\""
    WriteRegStr HKCU "${UNINST_KEY}" "QuietUninstallString" "$\"$INSTDIR\uninstall.exe$\" /S"
    WriteRegDWORD HKCU "${UNINST_KEY}" "NoModify" 1
    WriteRegDWORD HKCU "${UNINST_KEY}" "NoRepair" 1
    CreateShortcut "$SMPROGRAMS\RemoteVIX.lnk" "$INSTDIR\RemoteVIX.exe"
    CreateShortcut "$DESKTOP\RemoteVIX.lnk" "$INSTDIR\RemoteVIX.exe"
    Goto done
running:
    MessageBox MB_RETRYCANCEL|MB_ICONEXCLAMATION "Закройте RemoteVIX, затем нажмите «Повторить»." /SD IDCANCEL IDRETRY replace
    Goto fail
restore:
    Rename "$INSTDIR\RemoteVIX.previous.exe" "$INSTDIR\RemoteVIX.exe"
fail:
    Delete "$INSTDIR\RemoteVIX.new.exe"
    SetErrorLevel 1
    Abort
done:
SectionEnd

Section "Uninstall"
    SetShellVarContext current
    SetRegView 64
    ClearErrors
    Delete "$INSTDIR\RemoteVIX.exe"
    IfErrors in_use
    Delete "$INSTDIR\RemoteVIX.previous.exe"
    Delete "$INSTDIR\RemoteVIX.new.exe"
    Delete "$INSTDIR\uninstall.exe"
    Delete "$SMPROGRAMS\RemoteVIX.lnk"
    Delete "$DESKTOP\RemoteVIX.lnk"
    DeleteRegKey HKCU "${UNINST_KEY}"
    RMDir "$INSTDIR"
    Goto done
in_use:
    MessageBox MB_OK|MB_ICONEXCLAMATION "Сначала закройте RemoteVIX." /SD IDOK
    SetErrorLevel 1
    Abort
done:
SectionEnd
