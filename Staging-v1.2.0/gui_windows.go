//go:build windows

// Native Win32 UI. Standard library only, no Python, browser, webview or
// subprocess is used for installation. All game changes go through buildProgress.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"unsafe"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")
	ole32    = syscall.NewLazyDLL("ole32.dll")
	comctl32 = syscall.NewLazyDLL("comctl32.dll")
)

const (
	wsChild           = 0x40000000
	wsVisible         = 0x10000000
	wsTabstop         = 0x00010000
	wsGroup           = 0x00020000
	wsBorder          = 0x00800000
	wsVscroll         = 0x00200000
	wsCaption         = 0x00c00000
	wsSysmenu         = 0x00080000
	wsMinimizebox     = 0x00020000
	wsDlgframe        = 0x00400000
	wsExClientedge    = 0x00000200
	wmCommand         = 0x0111
	wmTimer           = 0x0113
	wmClose           = 0x0010
	wmDestroy         = 0x0002
	wmSetFont         = 0x0030
	wmCopy            = 0x0301
	bmGetCheck        = 0x00f0
	bmSetCheck        = 0x00f1
	pbmSetRange32     = 0x0406
	pbmSetPos         = 0x0402
	emSetSel          = 0x00b1
	emReplaceSel      = 0x00c2
	idBrowse          = 101
	idDetect          = 102
	idInstall         = 103
	idOpen            = 104
	idClose           = 105
	idWith            = 106
	idWithout         = 107
	idBoth            = 108
	idCopyFolder      = 109
	stagingFolderName = "DOSBox-Staging"
)

type point struct{ X, Y int32 }
type rect struct{ Left, Top, Right, Bottom int32 }
type msg struct {
	HWND           uintptr
	Message        uint32
	WParam, LParam uintptr
	Time           uint32
	Pt             point
	Private        uint32
}
type wndClass struct {
	Size, Style                        uint32
	WndProc                            uintptr
	ClsExtra, WndExtra                 int32
	Instance, Icon, Cursor, Background uintptr
	Menu, Class                        *uint16
	IconSmall                          uintptr
}
type browseInfo struct {
	Owner, Root        uintptr
	DisplayName, Title *uint16
	Flags              uint32
	Callback, Param    uintptr
	Image              int32
}
type commonControls struct{ Size, Classes uint32 }

type installEvent struct {
	Progress Progress
	Final    bool
	Err      error
}
type installerUI struct {
	hwnd, instance, font, headingFont                                                      uintptr
	folderName, copyFolder                                                                 uintptr
	path, browse, detect, with, without, both, install, open, close, progress, log, status uintptr
	dpi                                                                                    int
	running                                                                                bool
	successRoot                                                                            string
	events                                                                                 chan installEvent
}

var ui *installerUI

func ptr(s string) *uint16 {
	p, e := syscall.UTF16PtrFromString(s)
	if e != nil {
		panic(e)
	}
	return p
}
func u(s string) unsafe.Pointer { return unsafe.Pointer(ptr(s)) }

// Preserve typed pointers and pin them across the native call. Converting
// pointers to uintptr in a separate helper without a live reference is unsafe.
func callE(d *syscall.LazyDLL, name string, args ...any) (uintptr, uintptr, error) {
	var pinner runtime.Pinner
	defer pinner.Unpin()
	values := make([]uintptr, len(args))
	for i, arg := range args {
		switch v := arg.(type) {
		case uintptr:
			values[i] = v
		case int:
			values[i] = uintptr(v)
		case uint32:
			values[i] = uintptr(v)
		case unsafe.Pointer:
			if v != nil {
				pinner.Pin(v)
			}
			values[i] = uintptr(v)
		default:
			panic(fmt.Sprintf("Unerwarteter nativer Parametertyp: %T", arg))
		}
	}
	r1, r2, e := d.NewProc(name).Call(values...)
	runtime.KeepAlive(args)
	return r1, r2, e
}
func call(d *syscall.LazyDLL, name string, args ...any) uintptr {
	r, _, _ := callE(d, name, args...)
	return r
}
func send(h uintptr, m uint32, w uintptr, l any) uintptr {
	return call(user32, "SendMessageW", h, m, w, l)
}
func setText(h uintptr, s string) { call(user32, "SetWindowTextW", h, u(s)) }
func getText(h uintptr) string {
	n := int(call(user32, "GetWindowTextLengthW", h))
	b := make([]uint16, n+1)
	call(user32, "GetWindowTextW", h, unsafe.Pointer(&b[0]), uintptr(len(b)))
	return syscall.UTF16ToString(b)
}
func enable(h uintptr, on bool) {
	var v uintptr
	if on {
		v = 1
	}
	call(user32, "EnableWindow", h, v)
}
func message(h uintptr, text, title string, flags uintptr) uintptr {
	return call(user32, "MessageBoxW", h, u(text), u(title), flags)
}
func (a *installerUI) px(n int) int { return (n*a.dpi + 48) / 96 }
func (a *installerUI) child(class, label string, style, ex uintptr, x, y, w, h, id int) uintptr {
	r, _, e := callE(user32, "CreateWindowExW", ex, u(class), u(label),
		wsChild|wsVisible|style, uintptr(a.px(x)), uintptr(a.px(y)), uintptr(a.px(w)), uintptr(a.px(h)),
		a.hwnd, uintptr(id), a.instance, 0)
	if r == 0 {
		panic(fmt.Errorf("Windows-Steuerelement %s: %v", class, e))
	}
	send(r, wmSetFont, a.font, 1)
	return r
}
func (a *installerUI) label(text string, x, y, w, h int) uintptr {
	return a.child("STATIC", text, 0, 0, x, y, w, h, 0)
}
func (a *installerUI) appendLog(s string) {
	n := call(user32, "GetWindowTextLengthW", a.log)
	send(a.log, emSetSel, n, n)
	send(a.log, emReplaceSel, 0, u(s+"\r\n"))
}
func (a *installerUI) busy(on bool) {
	a.running = on
	for _, h := range []uintptr{a.path, a.browse, a.detect, a.with, a.without, a.both, a.install, a.close, a.copyFolder} {
		enable(h, !on)
	}
	enable(a.open, !on && a.successRoot != "")
}
func (a *installerUI) candidatePaths() []string {
	list := []string{}
	if exe, e := os.Executable(); e == nil {
		dir := filepath.Dir(exe)
		list = append(list, dir, filepath.Dir(dir), filepath.Join(dir, "Harvester GOG Deutsch"))
	}
	if cwd, e := os.Getwd(); e == nil {
		list = append(list, cwd, filepath.Join(cwd, "Harvester GOG Deutsch"))
	}
	// Search only fixed local drives; no network, removable media or disk-wide crawl.
	mask := call(kernel32, "GetLogicalDrives")
	drives := []string{}
	for i := 0; i < 26; i++ {
		if mask&(uintptr(1)<<uint(i)) == 0 {
			continue
		}
		root := fmt.Sprintf("%c:\\", 'A'+i)
		if call(kernel32, "GetDriveTypeW", u(root)) == 3 {
			drives = append(drives, root)
		}
	}
	return append(list, commonInstallCandidates(drives)...)
}
func (a *installerUI) detectFolder(interactive bool) {
	folder := detectGermanFolder(a.candidatePaths())
	if folder != "" {
		setText(a.path, folder)
		setText(a.status, "Deutsche Spielbasis erkannt. Beim Installieren werden alle Quelldateien geprüft.")
	} else if interactive {
		message(a.hwnd, "Kein eindeutiger deutscher Spielordner an den üblichen lokalen Installationsorten gefunden.\nBitte den bereits übersetzten GOG-Spielordner manuell auswählen.",
			"Harvester – Ordnersuche", 0x40)
	}
}
func (a *installerUI) browseFolder() {
	var buf [260]uint16
	title := ptr("Bereits übersetzten Harvester-GOG-Spielordner auswählen")
	bi := browseInfo{Owner: a.hwnd, DisplayName: &buf[0], Title: title, Flags: 0x41}
	pidl := call(shell32, "SHBrowseForFolderW", unsafe.Pointer(&bi))
	if pidl == 0 {
		return
	}
	defer call(ole32, "CoTaskMemFree", pidl)
	if call(shell32, "SHGetPathFromIDListW", pidl, unsafe.Pointer(&buf[0])) != 0 {
		setText(a.path, syscall.UTF16ToString(buf[:]))
		setText(a.status, "Ordner gewählt. Bitte Startvariante und Installation bestätigen.")
	}
}
func (a *installerUI) start() {
	if a.running {
		return
	}
	root := strings.TrimSpace(getText(a.path))
	if root == "" {
		message(a.hwnd, "Bitte zuerst den deutschen GOG-Spielordner auswählen.", "Ordner fehlt", 0x30)
		return
	}
	absolute, err := filepath.Abs(root)
	if err != nil {
		message(a.hwnd, err.Error(), "Ungültiger Ordner", 0x30)
		return
	}
	root = absolute
	setText(a.path, root)
	modes := []string{activeMode}
	label := "mit Videountertiteln"
	if send(a.without, bmGetCheck, 0, 0) == 1 {
		modes = []string{withoutMode}
		label = "ohne Videountertitel"
	} else if send(a.both, bmGetCheck, 0, 0) == 1 {
		modes = []string{activeMode, withoutMode}
		label = "beide Varianten"
	}
	if message(a.hwnd, "Staging-Zusatzinstallation starten?\n\n"+root+"\nVariante: "+label+
		"\n\nVorhandene GOG-Dateien und Spielstände bleiben unverändert. Alle DOSBox-Instanzen müssen geschlossen sein.",
		"Installation bestätigen", 0x24|0x100) != 6 {
		return
	}
	a.successRoot = ""
	a.busy(true)
	setText(a.log, "")
	send(a.progress, pbmSetRange32, 0, uintptr(2*len(modes)*len(M.Discs)+3))
	send(a.progress, pbmSetPos, 0, 0)
	setText(a.status, "Vorprüfung läuft ...")
	events := a.events
	go func() {
		_, err := buildProgress(root, modes, func(p Progress) { events <- installEvent{Progress: p} })
		events <- installEvent{Final: true, Err: err}
	}()
}
func (a *installerUI) pump() {
	for {
		select {
		case e := <-a.events:
			if e.Final {
				if e.Err != nil {
					a.appendLog("FEHLER: " + e.Err.Error())
					setText(a.status, "Installation fehlgeschlagen. Prüfe das Protokoll.")
					a.busy(false)
					message(a.hwnd, "Installation fehlgeschlagen:\n\n"+e.Err.Error(), "Harvester – Fehler", 0x10)
				} else {
					a.successRoot = strings.TrimSpace(getText(a.path))
					a.appendLog("Installation erfolgreich. Prüfnachweis: StagingUpgrade\\" + proofName)
					a.appendLog("Vorhandene GOG-Starter bleiben verwendbar. Gemeinsame Spielstände: cloud_saves.")
					setText(a.status, "Installation erfolgreich. Starte die neue CMD im Spielordner.")
					a.busy(false)
					message(a.hwnd, "Staging-Zusatzinstallation erfolgreich.\n\nDie neuen Harvester_Deutsch_Staging_*.cmd-Dateien liegen im Spielordner.\nDie bisherigen GOG-Starter bleiben verwendbar.",
						"Harvester – Installation fertig", 0x40)
				}
			} else {
				p := e.Progress
				send(a.progress, pbmSetRange32, 0, uintptr(p.Total))
				send(a.progress, pbmSetPos, uintptr(p.Done), 0)
				setText(a.status, p.Text)
				a.appendLog(fmt.Sprintf("[%d/%d] %s", p.Done, p.Total, p.Text))
			}
		default:
			return
		}
	}
}

func windowProc(hwnd uintptr, messageID uint32, wparam, lparam uintptr) uintptr {
	a := ui
	if a != nil {
		switch messageID {
		case wmCommand:
			if wparam>>16&0xffff == 0 {
				switch int(wparam & 0xffff) {
				case idCopyFolder:
					if !a.running {
						// Standard Windows edit-control clipboard action; no shell or file writes.
						call(user32, "SetFocus", a.folderName)
						send(a.folderName, emSetSel, 0, ^uintptr(0))
						send(a.folderName, wmCopy, 0, 0)
					}
					return 0
				case idBrowse:
					if !a.running {
						a.browseFolder()
					}
					return 0
				case idDetect:
					if !a.running {
						a.detectFolder(true)
					}
					return 0
				case idInstall:
					a.start()
					return 0
				case idOpen:
					if !a.running && a.successRoot != "" {
						// Explicit user action only; no automatic Explorer/browser launch.
						r := call(shell32, "ShellExecuteW", hwnd, u("open"), u(a.successRoot), 0, 0, 1)
						if r <= 32 {
							message(hwnd, "Spielordner konnte nicht geöffnet werden.", "Harvester", 0x30)
						}
					}
					return 0
				case idClose:
					send(hwnd, wmClose, 0, 0)
					return 0
				}
			}
		case wmTimer:
			a.pump()
			return 0
		case wmClose:
			if a.running {
				message(hwnd, "Die Installation läuft. Bitte erst den Abschluss abwarten.", "Harvester", 0x30)
				return 0
			}
			call(user32, "DestroyWindow", hwnd)
			return 0
		case wmDestroy:
			call(user32, "KillTimer", hwnd, 1)
			call(user32, "PostQuitMessage", 0)
			return 0
		}
	}
	return call(user32, "DefWindowProcW", hwnd, uintptr(messageID), wparam, lparam)
}

func makeFont(dpi, points, weight int) uintptr {
	height := -(points*dpi + 36) / 72
	return call(gdi32, "CreateFontW", uintptr(height), 0, 0, 0, uintptr(weight), 0, 0, 0, 1, 0, 0, 5, 0, u("Segoe UI"))
}

func runGUI() (code int) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer func() {
		if v := recover(); v != nil {
			message(0, fmt.Sprintf("Installationsoberfläche konnte nicht geöffnet werden:\n%v", v), "Harvester", 0x10)
			code = 1
		}
	}()
	initResources()
	// COM folder picker requires STA; no webview or external runtime.
	hr := int32(call(ole32, "CoInitializeEx", 0, 2))
	if hr < 0 {
		panic(fmt.Errorf("COM-Initialisierung: 0x%08x", uint32(hr)))
	}
	defer call(ole32, "CoUninitialize")
	dpi := 96
	call(user32, "SetProcessDPIAware")
	proc := user32.NewProc("GetDpiForSystem")
	if proc.Find() == nil {
		r, _, _ := proc.Call()
		if r >= 96 && r <= 384 {
			dpi = int(r)
		}
	}
	a := &installerUI{dpi: dpi, events: make(chan installEvent, 64)}
	ui = a
	a.instance = call(kernel32, "GetModuleHandleW", 0)
	a.font = makeFont(dpi, 10, 400)
	a.headingFont = makeFont(dpi, 17, 600)
	if a.font == 0 || a.headingFont == 0 {
		panic("Schrift konnte nicht erstellt werden")
	}
	defer call(gdi32, "DeleteObject", a.font)
	defer call(gdi32, "DeleteObject", a.headingFont)
	cc := commonControls{8, 0x20}
	if call(comctl32, "InitCommonControlsEx", unsafe.Pointer(&cc)) == 0 {
		panic("Fortschrittsanzeige nicht verfügbar")
	}
	class := ptr("HarvesterStagingInstaller")
	wc := wndClass{Size: uint32(unsafe.Sizeof(wndClass{})), WndProc: syscall.NewCallback(windowProc),
		Instance: a.instance, Icon: call(user32, "LoadIconW", 0, 32512), Cursor: call(user32, "LoadCursorW", 0, 32512),
		Background: 16, Class: class}
	if call(user32, "RegisterClassExW", unsafe.Pointer(&wc)) == 0 {
		panic("Fensterklasse nicht verfügbar")
	}
	style := uintptr(wsCaption | wsSysmenu | wsMinimizebox)
	// Fixed, DPI-scaled client area. All controls fit without clipping.
	bounds := rect{Right: int32(a.px(780)), Bottom: int32(a.px(619))}
	call(user32, "AdjustWindowRectEx", unsafe.Pointer(&bounds), style, 0, 0)
	ww, hh := int(bounds.Right-bounds.Left), int(bounds.Bottom-bounds.Top)
	sw, sh := int(call(user32, "GetSystemMetrics", 0)), int(call(user32, "GetSystemMetrics", 1))
	xx, yy := (sw-ww)/2, (sh-hh)/2
	if xx < 0 {
		xx = 0
	}
	if yy < 0 {
		yy = 0
	}
	h, _, e := callE(user32, "CreateWindowExW", 0, unsafe.Pointer(class), u("Harvester – DOSBox Staging"),
		style, uintptr(xx), uintptr(yy), uintptr(ww), uintptr(hh), 0, 0, a.instance, 0)
	if h == 0 {
		panic(e)
	}
	a.hwnd = h
	heading := a.label("Harvester – DOSBox Staging", 18, 12, 744, 34)
	send(heading, wmSetFont, a.headingFont, 1)
	a.label("Optionaler Zusatzinstaller • ohne zusätzliche Laufzeit", 18, 49, 744, 23)
	a.label("1. DOSBox Staging als Windows-x64-ZIP herunterladen (getestet: 0.83.1; neuere möglich).", 18, 79, 744, 23)
	a.label("    ZIP entpacken. Den enthaltenen Ordner (z. B. dosbox-staging-v0.83.1) in den", 18, 102, 744, 23)
	a.label("    Spielordner verschieben und in DOSBox-Staging umbenennen (dosbox.exe direkt darin).", 18, 125, 744, 23)
	a.child("EDIT", website, wsTabstop|0x800|0x80, wsExClientedge, 18, 151, 510, 28, 0)
	a.label("Adresse kopierbar, kein Download", 540, 155, 222, 22)
	a.folderName = a.child("EDIT", stagingFolderName, wsTabstop|0x800|0x80, wsExClientedge, 18, 187, 510, 28, 0)
	a.copyFolder = a.child("BUTTON", "Ordnername kopieren", wsTabstop, 0, 540, 186, 222, 30, idCopyFolder)
	a.label("2. Bereits übersetzten deutschen GOG-Spielordner auswählen:", 18, 228, 744, 22)
	a.path = a.child("EDIT", "", wsTabstop|0x80, wsExClientedge, 18, 254, 510, 28, 0)
	a.browse = a.child("BUTTON", "Durchsuchen …", wsTabstop, 0, 540, 253, 222, 30, idBrowse)
	a.detect = a.child("BUTTON", "Ordner automatisch suchen", wsTabstop, 0, 18, 289, 260, 30, idDetect)
	a.label("DOSBox schließen. Spielstände extern sichern. GOG-Dateien und cloud_saves bleiben erhalten.", 18, 328, 744, 23)
	a.label("3. Startvariante wählen:", 18, 358, 744, 23)
	a.with = a.child("BUTTON", "Mit Videountertiteln (empfohlen)", wsGroup|wsTabstop|9, 0, 18, 383, 338, 24, idWith)
	a.without = a.child("BUTTON", "Ohne Videountertitel", 9, 0, 360, 383, 224, 24, idWithout)
	a.both = a.child("BUTTON", "Beide Varianten", 9, 0, 590, 383, 172, 24, idBoth)
	send(a.with, bmSetCheck, 1, 0)
	a.progress = a.child("msctls_progress32", "", 0, 0, 18, 418, 744, 19, 0)
	a.status = a.label("Bereit. Bitte Spielordner auswählen.", 18, 443, 744, 26)
	a.log = a.child("EDIT", "", 0x0004|0x0040|0x0800|wsVscroll|wsTabstop, wsExClientedge, 18, 472, 744, 90, 0)
	a.install = a.child("BUTTON", "Staging installieren", wsGroup|wsTabstop|1, 0, 18, 576, 226, 32, idInstall)
	a.open = a.child("BUTTON", "Spielordner öffnen", wsTabstop, 0, 254, 576, 226, 32, idOpen)
	a.close = a.child("BUTTON", "Schließen", wsTabstop, 0, 592, 576, 170, 32, idClose)
	enable(a.open, false)
	a.detectFolder(false)
	if call(user32, "SetTimer", h, 1, 100, 0) == 0 {
		panic("Fortschrittstimer nicht verfügbar")
	}
	call(user32, "ShowWindow", h, 5)
	call(user32, "UpdateWindow", h)
	var m msg
	for {
		r := int32(call(user32, "GetMessageW", unsafe.Pointer(&m), 0, 0, 0))
		if r == 0 {
			break
		}
		if r < 0 {
			return 1
		}
		if call(user32, "IsDialogMessageW", h, unsafe.Pointer(&m)) == 0 {
			call(user32, "TranslateMessage", unsafe.Pointer(&m))
			call(user32, "DispatchMessageW", unsafe.Pointer(&m))
		}
	}
	return 0
}
func platformMain() int {
	if len(os.Args) > 1 {
		return runCLI()
	}
	return runGUI()
}
