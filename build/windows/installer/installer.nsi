; Dropbox Uploader installer (NSIS 3, Unicode).
;
; Supports Windows 7 SP1 / 8.1 / 10 / 11, 32-bit and 64-bit, and installs the
; Microsoft WebView2 runtime when it is missing. (Wails' own template requires
; Windows 10, so this script replaces it.)
;
; Build (from this folder):
;   makensis /DVERSION=1.2.3 /DX64_BINARY=..\..\bin\DropboxUploader-x64.exe \
;            /DX86_BINARY=..\..\bin\DropboxUploader-x86.exe /DOUTFILE=..\..\bin\Setup.exe installer.nsi
; It also expects tmp\MicrosoftEdgeWebview2Setup.exe (the WebView2 bootstrapper).

Unicode true
ManifestDPIAware true
ManifestSupportedOS all
RequestExecutionLevel admin
SetCompressor /SOLID lzma

!ifndef VERSION
  !define VERSION "0.0.0"
!endif
!ifndef OUTFILE
  !define OUTFILE "..\..\bin\DropboxUploader-Setup.exe"
!endif
!define PRODUCT "Dropbox Uploader"
!define EXE "DropboxUploader.exe"
!define UNINST_KEY "Software\Microsoft\Windows\CurrentVersion\Uninstall\DropboxUploader"
!define WEBVIEW2_GUID "{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}"
; Set in main.go (windows.Options.WindowClassName); used to ask the open app to close.
!define WINDOW_CLASS "DropboxUploaderWindow"

Var OldVersion   ; version already installed, "" on a first install
Var WelcomeText

Name "${PRODUCT}"
OutFile "${OUTFILE}"
InstallDir "$PROGRAMFILES\${PRODUCT}"
InstallDirRegKey HKLM "${UNINST_KEY}" "InstallLocation"
ShowInstDetails show
BrandingText "${PRODUCT} ${VERSION}"

VIProductVersion "${VERSION}.0"
VIFileVersion "${VERSION}.0"
VIAddVersionKey /LANG=0 "ProductName" "${PRODUCT}"
VIAddVersionKey /LANG=0 "FileDescription" "${PRODUCT} installer"
VIAddVersionKey /LANG=0 "ProductVersion" "${VERSION}"
VIAddVersionKey /LANG=0 "FileVersion" "${VERSION}"
VIAddVersionKey /LANG=0 "LegalCopyright" "José D. Masa"

!include "MUI2.nsh"
!include "x64.nsh"
!include "WinVer.nsh"
!include "LogicLib.nsh"
!include "WordFunc.nsh"

!define MUI_ICON "..\icon.ico"
!define MUI_UNICON "..\icon.ico"
!define MUI_ABORTWARNING
!define MUI_FINISHPAGE_RUN "$INSTDIR\${EXE}"
!define MUI_WELCOMEPAGE_TEXT "$WelcomeText"

!insertmacro MUI_PAGE_WELCOME
; On an update the folder is already chosen, so that page is skipped.
!define MUI_PAGE_CUSTOMFUNCTION_PRE SkipIfUpdating
!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES

; The first language is the default; Windows' UI language picks the others automatically.
!insertmacro MUI_LANGUAGE "Catalan"
!insertmacro MUI_LANGUAGE "Spanish"
!insertmacro MUI_LANGUAGE "English"

LangString OldWindows ${LANG_CATALAN} "Dropbox Uploader necessita Windows 7 SP1, Windows 8.1 o una versió més nova."
LangString OldWindows ${LANG_SPANISH} "Dropbox Uploader necesita Windows 7 SP1, Windows 8.1 o una versión más reciente."
LangString OldWindows ${LANG_ENGLISH} "Dropbox Uploader needs Windows 7 SP1, Windows 8.1 or newer."
LangString WelcomeNew ${LANG_CATALAN} "Aquest assistent instal·larà Dropbox Uploader ${VERSION} a l'ordinador.$\r$\n$\r$\nPrem Següent per continuar."
LangString WelcomeNew ${LANG_SPANISH} "Este asistente instalará Dropbox Uploader ${VERSION} en el ordenador.$\r$\n$\r$\nPulsa Siguiente para continuar."
LangString WelcomeNew ${LANG_ENGLISH} "This will install Dropbox Uploader ${VERSION} on this computer.$\r$\n$\r$\nClick Next to continue."
LangString WelcomeUpdate ${LANG_CATALAN} "Aquest assistent actualitzarà Dropbox Uploader de la versió $OldVersion a la ${VERSION}.$\r$\n$\r$\nNo cal desinstal·lar res: la sessió de Dropbox, la configuració i les pujades pendents es conserven.$\r$\n$\r$\nPrem Següent per continuar."
LangString WelcomeUpdate ${LANG_SPANISH} "Este asistente actualizará Dropbox Uploader de la versión $OldVersion a la ${VERSION}.$\r$\n$\r$\nNo hace falta desinstalar nada: la sesión de Dropbox, la configuración y las subidas pendientes se conservan.$\r$\n$\r$\nPulsa Siguiente para continuar."
LangString WelcomeUpdate ${LANG_ENGLISH} "This will update Dropbox Uploader from version $OldVersion to ${VERSION}.$\r$\n$\r$\nThere is no need to uninstall anything: the Dropbox sign-in, settings and pending uploads are kept.$\r$\n$\r$\nClick Next to continue."
LangString Downgrade ${LANG_CATALAN} "Ja hi ha instal·lada una versió més nova de Dropbox Uploader ($OldVersion).$\r$\n$\r$\nVols instal·lar igualment la versió ${VERSION}, que és més antiga?"
LangString Downgrade ${LANG_SPANISH} "Ya hay instalada una versión más reciente de Dropbox Uploader ($OldVersion).$\r$\n$\r$\n¿Quieres instalar igualmente la versión ${VERSION}, que es más antigua?"
LangString Downgrade ${LANG_ENGLISH} "A newer version of Dropbox Uploader ($OldVersion) is already installed.$\r$\n$\r$\nInstall the older version ${VERSION} anyway?"
LangString ClosingApp ${LANG_CATALAN} "Tancant Dropbox Uploader…"
LangString ClosingApp ${LANG_SPANISH} "Cerrando Dropbox Uploader…"
LangString ClosingApp ${LANG_ENGLISH} "Closing Dropbox Uploader…"
LangString CloseApp ${LANG_CATALAN} "Dropbox Uploader encara és obert. Tanca'l i prem Torna-ho a provar."
LangString CloseApp ${LANG_SPANISH} "Dropbox Uploader sigue abierto. Ciérralo y pulsa Reintentar."
LangString CloseApp ${LANG_ENGLISH} "Dropbox Uploader is still open. Close it and click Retry."
LangString InstallingWebView ${LANG_CATALAN} "Instal·lant Microsoft WebView2 (pot trigar uns minuts)…"
LangString InstallingWebView ${LANG_SPANISH} "Instalando Microsoft WebView2 (puede tardar unos minutos)…"
LangString InstallingWebView ${LANG_ENGLISH} "Installing Microsoft WebView2 (this may take a few minutes)…"
LangString WebViewFailed ${LANG_CATALAN} "No s'ha pogut instal·lar Microsoft WebView2. Comprova la connexió a internet i torna a executar l'instal·lador."
LangString WebViewFailed ${LANG_SPANISH} "No se ha podido instalar Microsoft WebView2. Comprueba la conexión a internet y vuelve a ejecutar el instalador."
LangString WebViewFailed ${LANG_ENGLISH} "Microsoft WebView2 could not be installed. Check the internet connection and run the installer again."

Function .onInit
  ${IfNot} ${AtLeastWin7}
    MessageBox MB_OK|MB_ICONSTOP "$(OldWindows)"
    Abort
  ${EndIf}
  ${If} ${IsWin7}
  ${AndIfNot} ${AtLeastServicePack} 1
    MessageBox MB_OK|MB_ICONSTOP "$(OldWindows)"
    Abort
  ${EndIf}
  ${If} ${RunningX64}
    SetRegView 64
    StrCpy $INSTDIR "$PROGRAMFILES64\${PRODUCT}"
  ${EndIf}
  ; Reuse the previous install location if there is one.
  ReadRegStr $0 HKLM "${UNINST_KEY}" "InstallLocation"
  ${If} $0 != ""
    StrCpy $INSTDIR $0
  ${EndIf}

  ; An existing install makes this an update. Unversioned builds (0.0.0) are not compared.
  ReadRegStr $OldVersion HKLM "${UNINST_KEY}" "DisplayVersion"
  ${If} $OldVersion == ""
    StrCpy $WelcomeText "$(WelcomeNew)"
  ${Else}
    StrCpy $WelcomeText "$(WelcomeUpdate)"
    ${If} $OldVersion != "0.0.0"
    ${AndIf} "${VERSION}" != "0.0.0"
      ${VersionCompare} "$OldVersion" "${VERSION}" $1
      ${If} $1 == 1
        MessageBox MB_YESNO|MB_ICONEXCLAMATION|MB_DEFBUTTON2 "$(Downgrade)" IDYES +2
        Quit
      ${EndIf}
    ${EndIf}
  ${EndIf}
FunctionEnd

Function SkipIfUpdating
  ${If} $OldVersion != ""
    Abort
  ${EndIf}
FunctionEnd

; Asks the open app to close the same way its window's X button does: it saves its
; state and, if uploads are running, asks the user first (they resume on the next
; start). If the user keeps it open, the installer asks again or stops. As a last
; resort (an old version without the window class, or a hung app) it is ended.
!macro CLOSE_APP un
Function ${un}CloseApp
  FindWindow $0 "${WINDOW_CLASS}"
  ${If} $0 == 0
    Goto waitExit
  ${EndIf}
  DetailPrint "$(ClosingApp)"
  ask:
  SendMessage $0 ${WM_CLOSE} 0 0 /TIMEOUT=1000
  StrCpy $1 0
  ${Do}
    Sleep 500
    IntOp $1 $1 + 1
    FindWindow $0 "${WINDOW_CLASS}"
    ${If} $0 == 0
    ${OrIf} $1 >= 30
      ${ExitDo}
    ${EndIf}
  ${Loop}
  ${If} $0 != 0
    MessageBox MB_RETRYCANCEL|MB_ICONEXCLAMATION "$(CloseApp)" IDRETRY ask
    Abort
  ${EndIf}

  ; The window is gone; wait for the process to exit (a running .exe cannot be
  ; opened for writing).
  waitExit:
  StrCpy $1 0
  ${Do}
    IfFileExists "$INSTDIR\${EXE}" 0 done
    ClearErrors
    FileOpen $2 "$INSTDIR\${EXE}" a
    ${IfNot} ${Errors}
      FileClose $2
      Goto done
    ${EndIf}
    ${If} $1 >= 20
      nsExec::Exec 'taskkill /F /IM "${EXE}"'
      Sleep 1000
      Goto done
    ${EndIf}
    Sleep 500
    IntOp $1 $1 + 1
  ${Loop}
  done:
FunctionEnd
!macroend
!insertmacro CLOSE_APP ""
!insertmacro CLOSE_APP "un."

; WebView2 is installed when its EdgeUpdate client key has a version ("pv").
Function HasWebView2
  StrCpy $0 ""
  ReadRegStr $0 HKLM "SOFTWARE\WOW6432Node\Microsoft\EdgeUpdate\Clients\${WEBVIEW2_GUID}" "pv"
  ${If} $0 == ""
  ${OrIf} $0 == "0.0.0.0"
    ReadRegStr $0 HKLM "SOFTWARE\Microsoft\EdgeUpdate\Clients\${WEBVIEW2_GUID}" "pv"
  ${EndIf}
  ${If} $0 == ""
  ${OrIf} $0 == "0.0.0.0"
    ReadRegStr $0 HKCU "Software\Microsoft\EdgeUpdate\Clients\${WEBVIEW2_GUID}" "pv"
  ${EndIf}
  ${If} $0 == "0.0.0.0"
    StrCpy $0 ""
  ${EndIf}
FunctionEnd

Section "Install"
  ; Close a running copy so its files can be replaced.
  Call CloseApp

  Call HasWebView2
  ${If} $0 == ""
    DetailPrint "$(InstallingWebView)"
    InitPluginsDir
    SetOutPath "$PLUGINSDIR"
    File "tmp\MicrosoftEdgeWebview2Setup.exe"
    ExecWait '"$PLUGINSDIR\MicrosoftEdgeWebview2Setup.exe" /silent /install'
    Call HasWebView2
    ${If} $0 == ""
      MessageBox MB_OK|MB_ICONEXCLAMATION "$(WebViewFailed)"
    ${EndIf}
  ${EndIf}

  SetOutPath "$INSTDIR"
  ${If} ${RunningX64}
    File "/oname=${EXE}" "${X64_BINARY}"
  ${Else}
    File "/oname=${EXE}" "${X86_BINARY}"
  ${EndIf}

  SetShellVarContext all
  CreateShortcut "$SMPROGRAMS\${PRODUCT}.lnk" "$INSTDIR\${EXE}"
  CreateShortcut "$DESKTOP\${PRODUCT}.lnk" "$INSTDIR\${EXE}"

  WriteUninstaller "$INSTDIR\uninstall.exe"
  WriteRegStr HKLM "${UNINST_KEY}" "DisplayName" "${PRODUCT}"
  WriteRegStr HKLM "${UNINST_KEY}" "DisplayVersion" "${VERSION}"
  WriteRegStr HKLM "${UNINST_KEY}" "DisplayIcon" "$INSTDIR\${EXE}"
  WriteRegStr HKLM "${UNINST_KEY}" "Publisher" "José D. Masa"
  WriteRegStr HKLM "${UNINST_KEY}" "InstallLocation" "$INSTDIR"
  WriteRegStr HKLM "${UNINST_KEY}" "UninstallString" '"$INSTDIR\uninstall.exe"'
  WriteRegDWORD HKLM "${UNINST_KEY}" "NoModify" 1
  WriteRegDWORD HKLM "${UNINST_KEY}" "NoRepair" 1
SectionEnd

Function un.onInit
  ${If} ${RunningX64}
    SetRegView 64
  ${EndIf}
FunctionEnd

Section "Uninstall"
  Call un.CloseApp
  SetShellVarContext all
  Delete "$SMPROGRAMS\${PRODUCT}.lnk"
  Delete "$DESKTOP\${PRODUCT}.lnk"
  Delete "$INSTDIR\${EXE}"
  Delete "$INSTDIR\uninstall.exe"
  RMDir "$INSTDIR"
  DeleteRegKey HKLM "${UNINST_KEY}"
  ; Settings and the upload queue in %APPDATA% / %LOCALAPPDATA% are kept on purpose.
SectionEnd
