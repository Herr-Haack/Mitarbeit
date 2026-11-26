//go:build windows

package main

// Fenster mit reiner Win32-API (keine Zusatzbibliotheken, keine Installation nötig).

import (
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")

	pRegisterClassExW              = user32.NewProc("RegisterClassExW")
	pCreateWindowExW               = user32.NewProc("CreateWindowExW")
	pDefWindowProcW                = user32.NewProc("DefWindowProcW")
	pGetMessageW                   = user32.NewProc("GetMessageW")
	pTranslateMessage              = user32.NewProc("TranslateMessage")
	pDispatchMessageW              = user32.NewProc("DispatchMessageW")
	pPostQuitMessage               = user32.NewProc("PostQuitMessage")
	pDestroyWindow                 = user32.NewProc("DestroyWindow")
	pBeginPaint                    = user32.NewProc("BeginPaint")
	pEndPaint                      = user32.NewProc("EndPaint")
	pInvalidateRect                = user32.NewProc("InvalidateRect")
	pFillRect                      = user32.NewProc("FillRect")
	pDrawTextW                     = user32.NewProc("DrawTextW")
	pSetWindowPos                  = user32.NewProc("SetWindowPos")
	pGetWindowRect                 = user32.NewProc("GetWindowRect")
	pGetClientRect                 = user32.NewProc("GetClientRect")
	pShowWindow                    = user32.NewProc("ShowWindow")
	pLoadCursorW                   = user32.NewProc("LoadCursorW")
	pLoadIconW                     = user32.NewProc("LoadIconW")
	pSetTimer                      = user32.NewProc("SetTimer")
	pKillTimer                     = user32.NewProc("KillTimer")
	pMessageBoxW                   = user32.NewProc("MessageBoxW")
	pSetCapture                    = user32.NewProc("SetCapture")
	pReleaseCapture                = user32.NewProc("ReleaseCapture")
	pGetCursorPos                  = user32.NewProc("GetCursorPos")
	pTrackMouseEvent               = user32.NewProc("TrackMouseEvent")
	pGetDC                         = user32.NewProc("GetDC")
	pReleaseDC                     = user32.NewProc("ReleaseDC")
	pSetProcessDPIAware            = user32.NewProc("SetProcessDPIAware")
	pSetProcessDpiAwarenessContext = user32.NewProc("SetProcessDpiAwarenessContext")
	pGetDpiForWindow               = user32.NewProc("GetDpiForWindow")
	pMonitorFromWindow             = user32.NewProc("MonitorFromWindow")
	pGetMonitorInfoW               = user32.NewProc("GetMonitorInfoW")

	pCreateFontW            = gdi32.NewProc("CreateFontW")
	pSelectObject           = gdi32.NewProc("SelectObject")
	pDeleteObject           = gdi32.NewProc("DeleteObject")
	pCreateSolidBrush       = gdi32.NewProc("CreateSolidBrush")
	pSetTextColor           = gdi32.NewProc("SetTextColor")
	pSetBkMode              = gdi32.NewProc("SetBkMode")
	pGetDeviceCaps          = gdi32.NewProc("GetDeviceCaps")
	pCreateCompatibleDC     = gdi32.NewProc("CreateCompatibleDC")
	pCreateCompatibleBitmap = gdi32.NewProc("CreateCompatibleBitmap")
	pBitBlt                 = gdi32.NewProc("BitBlt")
	pDeleteDC               = gdi32.NewProc("DeleteDC")
	pRoundRect              = gdi32.NewProc("RoundRect")
	pGetStockObject         = gdi32.NewProc("GetStockObject")

	pCreatePen = gdi32.NewProc("CreatePen")
	pArc       = gdi32.NewProc("Arc")

	pGetModuleHandleW = kernel32.NewProc("GetModuleHandleW")
	pShellExecuteW    = shell32.NewProc("ShellExecuteW")

	winmm      = syscall.NewLazyDLL("winmm.dll")
	pPlaySound = winmm.NewProc("PlaySoundW")

	// GDI+ nur für den weich gezeichneten Timer-Ring
	gdiplus             = syscall.NewLazyDLL("gdiplus.dll")
	pGdiplusStartup     = gdiplus.NewProc("GdiplusStartup")
	pGdipCreateFromHDC  = gdiplus.NewProc("GdipCreateFromHDC")
	pGdipDeleteGraphics = gdiplus.NewProc("GdipDeleteGraphics")
	pGdipSetSmoothing   = gdiplus.NewProc("GdipSetSmoothingMode")
	pGdipCreatePen1     = gdiplus.NewProc("GdipCreatePen1")
	pGdipDeletePen      = gdiplus.NewProc("GdipDeletePen")
	pGdipSetPenStartCap = gdiplus.NewProc("GdipSetPenStartCap")
	pGdipSetPenEndCap   = gdiplus.NewProc("GdipSetPenEndCap")
	pGdipDrawArc        = gdiplus.NewProc("GdipDrawArc")
	gdipToken           uintptr
	bellSound           []byte
)

const (
	wmDestroy       = 0x0002
	wmPaint         = 0x000F
	wmClose         = 0x0010
	wmEraseBkgnd    = 0x0014
	wmMouseActivate = 0x0021
	wmDisplayChange = 0x007E
	wmTimer         = 0x0113
	wmMouseMove     = 0x0200
	wmLButtonDown   = 0x0201
	wmLButtonUp     = 0x0202
	wmRButtonDown   = 0x0204
	wmMouseLeave    = 0x02A3
	wmDpiChanged    = 0x02E0

	wsPopup  = 0x80000000
	wsBorder = 0x00800000

	wsExTopmost    = 0x00000008
	wsExAppWindow  = 0x00040000
	wsExNoActivate = 0x08000000

	swpNoSize     = 0x0001
	swpNoMove     = 0x0002
	swpNoZOrder   = 0x0004
	swpNoActivate = 0x0010
	hwndTopmost   = ^uintptr(0) // -1

	dtCenter      = 0x01
	dtLeft        = 0x00
	dtRight       = 0x02
	dtVCenter     = 0x04
	dtSingleLine  = 0x20
	dtNoPrefix    = 0x800
	dtEndEllipsis = 0x8000

	mbOK               = 0x0
	mbAbortRetryIgnore = 0x2
	mbYesNoCancel      = 0x3
	mbRetryCancel      = 0x5
	mbIconWarning      = 0x30
	mbIconInfo         = 0x40
	mbTopmost          = 0x40000
	idCancel           = 2
	idAbort            = 3
	idRetry            = 4
	idIgnore           = 5
	idYes              = 6

	// Timer
	tTopmost = 1 // Vordergrund halten + Speichern wiederholen
	tFlash   = 2 // Klick-Aufleuchten
	tShuffle = 3 // Zufallsauswahl-Animation
	tPick    = 4 // Hervorhebung des gezogenen Kindes beenden
	tClock   = 5 // Arbeitsphasen-Timer
)

type rect struct{ L, T, R, B int32 }
type point struct{ X, Y int32 }

type wndClassEx struct {
	cbSize        uint32
	style         uint32
	lpfnWndProc   uintptr
	cbClsExtra    int32
	cbWndExtra    int32
	hInstance     uintptr
	hIcon         uintptr
	hCursor       uintptr
	hbrBackground uintptr
	lpszMenuName  *uint16
	lpszClassName *uint16
	hIconSm       uintptr
}

type msgT struct {
	hwnd    uintptr
	message uint32
	wParam  uintptr
	lParam  uintptr
	time    uint32
	pt      point
	priv    uint32
}

type paintStruct struct {
	hdc         uintptr
	fErase      int32
	rcPaint     rect
	fRestore    int32
	fIncUpdate  int32
	rgbReserved [32]byte
}

type monitorInfoEx struct {
	cbSize  uint32
	monitor rect
	work    rect
	flags   uint32
	device  [32]uint16
}

type trackMouseEvent struct {
	cbSize    uint32
	dwFlags   uint32
	hwndTrack uintptr
	hoverTime uint32
}

func u16(s string) *uint16       { p, _ := syscall.UTF16PtrFromString(s); return p }
func rgb(r, g, b uint32) uintptr { return uintptr(r | g<<8 | b<<16) }

// ---------- Farben ----------
var (
	cHeader    = rgb(0x2B, 0x3A, 0x55)
	cHeaderTxt = rgb(0xFF, 0xFF, 0xFF)
	cHeaderBtn = rgb(0x3D, 0x4F, 0x70)
	cDisabled  = rgb(0x6E, 0x7C, 0x96)
	cBg        = rgb(0xE6, 0xE9, 0xEE)
	cTile      = rgb(0xFF, 0xFF, 0xFF)
	cTilePos   = rgb(0xD9, 0xF2, 0xDF)
	cTileNeg   = rgb(0xFB, 0xE1, 0xE1)
	cAbsent    = rgb(0xD1, 0xD5, 0xDB)
	cAbsentTxt = rgb(0x8B, 0x93, 0xA1)
	cDone      = rgb(0xEC, 0xEE, 0xF1)
	cPick      = rgb(0xF5, 0x9E, 0x0B)
	cText      = rgb(0x1F, 0x29, 0x37)
	cMuted     = rgb(0x6B, 0x72, 0x80)
	cGreen     = rgb(0x16, 0x7A, 0x3A)
	cRed       = rgb(0xB4, 0x23, 0x18)
	cPlusZone  = rgb(0xC8, 0xEB, 0xD1)
	cMinusZone = rgb(0xF6, 0xCF, 0xCF)
	cPlusHot   = rgb(0x9E, 0xDB, 0xAE)
	cMinusHot  = rgb(0xEE, 0xA9, 0xA9)
	cRowHot    = rgb(0xD5, 0xDE, 0xEC)
	cStepZone  = rgb(0xE4, 0xE8, 0xEF)
	cStatus    = rgb(0xF7, 0xF8, 0xFA)
)

// ---------- Zustand ----------

type zone int

const (
	zNone zone = iota
	zMinus
	zPlus
	zMiddle
)

const (
	vSelect   = iota // Klassenauswahl
	vLesson          // laufende Stunde
	vMenu            // Menü der Stunde
	vTransfer        // Übertrag für Lehrmeister
	vOverview        // Übersicht über alle Stunden
)

type hit struct {
	kind string // "btn", "tile", "row", "item", "foot", "drag", ""
	id   string // Button-/Menü-Name
	idx  int
	zone zone
}

type undoStep struct {
	idx  int
	kind byte // 'p' Plus, 'm' Minus, 'a' Abwesenheit umgeschaltet
}

// profile: Einstellungen je Bildschirm
type profile struct{ zoom, cols int }

type App struct {
	hwnd             uintptr
	baseDir          string
	classDir, outDir string
	view             int
	classes          []string

	// laufende Stunde
	lesson    bool
	className string
	students  []Student
	csvPath   string
	key       LessonKey
	start     string
	saved     bool // Stunde steht schon in der CSV
	dirty     bool
	undo      []undoStep

	order []int // Anzeigereihenfolge (Index in students)

	// Zufallsauswahl
	pick, target, shuffle int
	forced                bool        // target stammt aus einer "!"-Markierung
	picked                map[int]int // wie oft in dieser Stunde gezogen

	// Optionen
	sortAlpha bool // alphabetisch statt wie in der Datei
	fairRand  bool // Kinder mit wenig Beiträgen bevorzugen

	// Timer für Arbeitsphasen
	timerShown bool
	tSet       int           // eingestellte Dauer in Sekunden
	tLeft      time.Duration // Restzeit, wenn angehalten
	tTotal     time.Duration // Gesamtdauer des laufenden Durchgangs (für den Ring)
	tEnd       time.Time
	tRunning   bool
	tDone      bool

	// Übertrag / Übersicht
	tvClass string
	tvRecs  []Record
	tvKeys  []LessonKey
	tvIdx   int
	tvDone  map[string]bool
	ovRows  []Summary

	status    string
	statusErr bool

	side      int // 0 = rechts, 1 = links
	zoomIdx   int
	cols      int // 0 = automatisch
	monKey    string
	prof      map[string]profile
	collapsed bool
	userMoved bool

	hover     hit
	tracking  bool
	dragging  bool
	dragStart point
	dragWin   rect

	flashIdx  int
	flashZone zone

	sysDpi, dpi                                             float64
	fName, fScore, fBtn, fHead, fSmall, fItem, fSym, fClock uintptr

	w, h int32
}

var zooms = []float64{0.6, 0.7, 0.8, 0.9, 1.0, 1.1, 1.25, 1.5, 1.75, 2.0}

const (
	defZoom  = 4 // 100 %
	maxCols  = 6
	maxUndo  = 300
	pickShow = 10000 // ms
)

var app = &App{flashIdx: -1, pick: -1, zoomIdx: defZoom, prof: map[string]profile{}, sysDpi: 1, dpi: 1,
	tSet: 5 * 60, tLeft: 5 * time.Minute}

func (a *App) sc(v float64) int32 { return int32(v*a.dpi*zooms[a.zoomIdx] + 0.5) }

// ---------- Einstellungen ----------
//
// einstellungen.txt:
//   seite=0
//   groesse@\\.\DISPLAY1=4
//   spalten@\\.\DISPLAY1=0

func (a *App) settingsPath() string { return filepath.Join(a.baseDir, "einstellungen.txt") }

func (a *App) loadSettings() {
	t, err := readText(a.settingsPath())
	if err != nil {
		return
	}
	for _, line := range strings.Split(t, "\n") {
		kv := strings.SplitN(strings.TrimSpace(line), "=", 2)
		if len(kv) != 2 {
			continue
		}
		v, err := strconv.Atoi(strings.TrimSpace(kv[1]))
		if err != nil {
			continue
		}
		name, mon, _ := strings.Cut(strings.TrimSpace(kv[0]), "@")
		switch name {
		case "seite":
			if v == 0 || v == 1 {
				a.side = v
			}
			continue
		case "alphabetisch":
			a.sortAlpha = v == 1
			continue
		case "zufall_bevorzugt":
			a.fairRand = v == 1
			continue
		case "timer":
			if v >= 60 && v <= 99*60 {
				a.tSet, a.tLeft = v, time.Duration(v)*time.Second
			}
			continue
		}
		if mon == "" {
			continue
		}
		p, ok := a.prof[mon]
		if !ok {
			p = profile{zoom: defZoom}
		}
		switch name {
		case "groesse":
			if v >= 0 && v < len(zooms) {
				p.zoom = v
			}
		case "spalten":
			if v >= 0 && v <= maxCols {
				p.cols = v
			}
		}
		a.prof[mon] = p
	}
}

func (a *App) saveSettings() {
	var sb strings.Builder
	fmt.Fprintf(&sb, "seite=%d\r\nalphabetisch=%d\r\nzufall_bevorzugt=%d\r\ntimer=%d\r\n",
		a.side, b2i(a.sortAlpha), b2i(a.fairRand), a.tSet)
	keys := make([]string, 0, len(a.prof))
	for k := range a.prof {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		p := a.prof[k]
		fmt.Fprintf(&sb, "groesse@%s=%d\r\nspalten@%s=%d\r\n", k, p.zoom, k, p.cols)
	}
	os.WriteFile(a.settingsPath(), []byte(sb.String()), 0644)
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

func (a *App) storeProfile() {
	a.prof[a.monKey] = profile{a.zoomIdx, a.cols}
	a.saveSettings()
}

// ---------- Bildschirm / DPI ----------

func (a *App) monitor() (string, rect) {
	mon, _, _ := pMonitorFromWindow.Call(a.hwnd, 2) // MONITOR_DEFAULTTONEAREST
	mi := monitorInfoEx{cbSize: uint32(unsafe.Sizeof(monitorInfoEx{}))}
	pGetMonitorInfoW.Call(mon, uintptr(unsafe.Pointer(&mi)))
	return syscall.UTF16ToString(mi.device[:]), mi.work
}

func (a *App) workArea() rect { _, w := a.monitor(); return w }

// updateMonitor prüft, auf welchem Bildschirm das Fenster ist, und übernimmt dessen Skalierung
// und gespeicherte Größe/Spalten.
func (a *App) updateMonitor() {
	key, _ := a.monitor()
	dpi := a.sysDpi
	if pGetDpiForWindow.Find() == nil {
		if d, _, _ := pGetDpiForWindow.Call(a.hwnd); d > 0 {
			dpi = float64(d) / 96
		}
	}
	if key == a.monKey && dpi == a.dpi && a.fName != 0 {
		return
	}
	if key != a.monKey {
		a.monKey = key
		p, ok := a.prof[key]
		if !ok {
			p = profile{zoom: defZoom}
		}
		a.zoomIdx, a.cols = p.zoom, p.cols
	}
	a.dpi = dpi
	a.makeFonts()
	a.relayout()
}

// ---------- Klassen ----------

const exampleClass = "# Eine Zeile pro Kind. Optional eigenes Kürzel nach einem Semikolon, z. B.:\r\n# Max Mustermann; MaxM\r\nAnna Beispiel\r\nBen Muster\r\nClara Test\r\nDavid Probe\r\n"

func (a *App) refreshClasses() {
	os.MkdirAll(a.classDir, 0755)
	files, _ := filepath.Glob(filepath.Join(a.classDir, "*.txt"))
	if len(files) == 0 {
		os.WriteFile(filepath.Join(a.classDir, "Beispielklasse.txt"), []byte(exampleClass), 0644)
		files, _ = filepath.Glob(filepath.Join(a.classDir, "*.txt"))
	}
	a.classes = a.classes[:0]
	for _, f := range files {
		a.classes = append(a.classes, strings.TrimSuffix(filepath.Base(f), filepath.Ext(f)))
	}
	sort.Slice(a.classes, func(i, j int) bool { return strings.ToLower(a.classes[i]) < strings.ToLower(a.classes[j]) })
}

func (a *App) csvFor(cls string) string { return filepath.Join(a.outDir, "Mitarbeit_"+cls+".csv") }

func (a *App) startLesson(name string) bool {
	text, err := readText(filepath.Join(a.classDir, name+".txt"))
	if err != nil {
		msgBox("Die Klassenliste konnte nicht gelesen werden:\n"+err.Error(), mbOK|mbIconWarning)
		return false
	}
	st := ParseClass(text)
	if len(st) == 0 {
		msgBox("Die Datei \""+name+".txt\" enthält keine Namen.", mbOK|mbIconWarning)
		return false
	}
	os.MkdirAll(a.outDir, 0755)
	path := a.csvFor(name)
	backup, err := Migrate(path)
	if err != nil {
		msgBox("Die Auswertung konnte nicht gelesen bzw. umgewandelt werden:\n"+err.Error()+"\n\nDatei:\n"+path, mbOK|mbIconWarning)
		return false
	}
	k, start, resumed, err := OpenLesson(path, time.Now().Format("02.01.2006"), st)
	if err != nil {
		msgBox("Die Auswertung konnte nicht gelesen werden:\n"+err.Error()+"\n\nDatei:\n"+path, mbOK|mbIconWarning)
		return false
	}
	a.className, a.students, a.csvPath = name, st, path
	a.key, a.start, a.saved, a.dirty = k, start, resumed, false
	a.undo, a.pick, a.shuffle, a.picked = nil, -1, 0, map[int]int{}
	a.order = DisplayOrder(st, a.sortAlpha)
	a.lesson, a.view, a.collapsed, a.hover = true, vLesson, false, hit{}
	switch {
	case backup != "":
		a.setStatus("Alte Auswertung umgewandelt · Sicherung: "+filepath.Base(backup), false)
	case resumed:
		a.setStatus(fmt.Sprintf("Stunde %d von heute wird fortgesetzt", k.No), false)
	default:
		a.setStatus(fmt.Sprintf("%d Kinder · links − · rechts + · Mitte = abwesend", len(st)), false)
	}
	return true
}

func (a *App) setStatus(s string, isErr bool) { a.status, a.statusErr = s, isErr }

func (a *App) save() bool {
	if !a.lesson || !a.dirty {
		return true
	}
	if a.start == "" {
		a.start = time.Now().Format("15:04")
	}
	if err := SaveLesson(a.csvPath, a.key, a.start, "", a.students); err != nil {
		a.setStatus("Nicht gespeichert! CSV in Excel offen? Neuer Versuch läuft …", true)
		return false
	}
	a.dirty, a.saved = false, true
	a.setStatus("Gespeichert "+time.Now().Format("15:04:05"), false)
	return true
}

// saveOrAsk wird vor dem Beenden/Wechseln genutzt. false = abbrechen.
func (a *App) saveOrAsk() bool {
	for !a.save() {
		r := msgBox("Die Ergebnisse konnten nicht gespeichert werden.\n\nDatei:\n"+a.csvPath+
			"\n\nVermutlich ist die Datei gerade in Excel geöffnet. Bitte Excel schließen.\n\n"+
			"Wiederholen = erneut speichern\nIgnorieren = ohne Speichern fortfahren\nAbbrechen = zurück", mbAbortRetryIgnore|mbIconWarning)
		switch r {
		case idIgnore:
			a.dirty = false
			return true
		case idAbort:
			return false
		}
	}
	return true
}

// finishLesson speichert die Stunde mit Endzeit – oder verwirft sie, wenn sie weniger als
// MinEntries Einträge hat. false = abgebrochen.
func (a *App) finishLesson() (ok, discarded bool) {
	now := time.Now().Format("15:04")
	if a.start == "" {
		a.start = now
	}
	discarded = Entries(a.students) < MinEntries
	for {
		var err error
		if discarded {
			err = RemoveLesson(a.csvPath, a.key)
		} else {
			err = SaveLesson(a.csvPath, a.key, a.start, now, a.students)
		}
		if err == nil {
			break
		}
		r := msgBox("Die Stunde konnte nicht gespeichert werden.\n\nDatei:\n"+a.csvPath+
			"\n\nVermutlich ist die Datei gerade in Excel geöffnet. Bitte Excel schließen und „Wiederholen“ wählen.",
			mbRetryCancel|mbIconWarning)
		if r != idRetry {
			return false, false
		}
	}
	a.dirty, a.lesson, a.undo, a.pick, a.shuffle = false, false, nil, -1, 0
	pKillTimer.Call(a.hwnd, tShuffle)
	pKillTimer.Call(a.hwnd, tPick)
	return true, discarded
}

func (a *App) endLesson() {
	cls, k, n := a.className, a.key, Entries(a.students)
	ok, discarded := a.finishLesson()
	if !ok {
		return
	}
	if discarded {
		a.goSelect()
		a.setStatus(fmt.Sprintf("Stunde nicht gespeichert (nur %d Einträge)", n), false)
		a.invalidate()
		return
	}
	a.openTransfer(cls, k)
	a.setStatus("Stunde beendet · Zeile antippen = abhaken", false)
}

func (a *App) goSelect() {
	a.view, a.collapsed, a.hover = vSelect, false, hit{}
	a.refreshClasses()
	a.setStatus("Klasse antippen zum Starten", false)
	a.relayout()
}

// leaveLesson: „Klasse wechseln“ aus dem Menü.
func (a *App) leaveLesson() {
	if !a.saveOrAsk() {
		return
	}
	if a.saved {
		r := msgBox("Soll die Stunde beendet werden?\n\nJa = Stunde beenden und Übertrag anzeigen\n"+
			"Nein = Stunde bleibt offen (wird heute beim nächsten Öffnen der Klasse fortgesetzt)", mbYesNoCancel|mbIconInfo)
		switch r {
		case idYes:
			a.endLesson()
			return
		case idCancel:
			return
		}
	}
	a.lesson = false
	a.goSelect()
}

func (a *App) quit() {
	if !a.saveOrAsk() {
		return
	}
	if a.lesson && a.saved {
		r := msgBox("Soll die Stunde vor dem Schließen beendet werden?\n\nJa = Stunde beenden\n"+
			"Nein = Stunde bleibt offen und wird heute beim nächsten Start fortgesetzt", mbYesNoCancel|mbIconInfo)
		switch r {
		case idCancel:
			return
		case idYes:
			if ok, _ := a.finishLesson(); !ok {
				return
			}
		}
	}
	pDestroyWindow.Call(a.hwnd)
}

// ---------- Aktionen in der Stunde ----------

func (a *App) pushUndo(i int, kind byte) {
	a.undo = append(a.undo, undoStep{i, kind})
	if len(a.undo) > maxUndo {
		a.undo = a.undo[1:]
	}
}

func (a *App) flash(i int, z zone) {
	a.flashIdx, a.flashZone = i, z
	pSetTimer.Call(a.hwnd, tFlash, 220, 0)
}

func (a *App) addPoint(i int, plus bool) {
	s := &a.students[i]
	if s.Absent {
		a.setStatus(s.Short+" ist abwesend · Mitte antippen = wieder da", true)
		a.invalidate()
		return
	}
	if plus {
		s.Plus++
		a.pushUndo(i, 'p')
		a.flash(i, zPlus)
	} else {
		s.Minus++
		a.pushUndo(i, 'm')
		a.flash(i, zMinus)
	}
	a.dirty = true
	a.save()
	a.invalidate()
}

func (a *App) toggleAbsent(i int) {
	s := &a.students[i]
	s.Absent = !s.Absent
	a.pushUndo(i, 'a')
	if s.Absent && a.pick == i {
		a.pick = -1
	}
	a.dirty = true
	if a.save() {
		if s.Absent {
			a.setStatus(s.Short+" abwesend", false)
		} else {
			a.setStatus(s.Short+" wieder da", false)
		}
	}
	a.invalidate()
}

func (a *App) undoLast() {
	if len(a.undo) == 0 {
		return
	}
	u := a.undo[len(a.undo)-1]
	a.undo = a.undo[:len(a.undo)-1]
	s := &a.students[u.idx]
	var what string
	switch u.kind {
	case 'p':
		s.Plus--
		what = "+1 zurückgenommen"
		a.flash(u.idx, zPlus)
	case 'm':
		s.Minus--
		what = "−1 zurückgenommen"
		a.flash(u.idx, zMinus)
	case 'a':
		s.Absent = !s.Absent
		what = "Anwesenheit zurückgesetzt"
	}
	a.dirty = true
	if a.save() {
		a.setStatus("Rückgängig: "+s.Short+" "+what, false)
	}
	a.invalidate()
}

func (a *App) classFile() string { return filepath.Join(a.classDir, a.className+".txt") }

func (a *App) indexOf(name string) int {
	for i, s := range a.students {
		if sameName(s.Name, name) {
			return i
		}
	}
	return -1
}

func (a *App) present() []int {
	var p []int
	for i, s := range a.students {
		if !s.Absent {
			p = append(p, i)
		}
	}
	return p
}

// random zieht ein anwesendes Kind. Bis alle einmal dran waren, kommt niemand doppelt.
func (a *App) random() {
	if a.shuffle > 0 {
		return
	}
	pres := a.present()
	if len(pres) == 0 {
		a.setStatus("Niemand anwesend", true)
		a.invalidate()
		return
	}
	a.target = a.drawStudent(pres)
	// vorher festgelegt? ("!" in der Klassenliste, wird bei jedem Ziehen frisch gelesen)
	a.forced = false
	if t, err := readText(a.classFile()); err == nil {
		absent := func(n string) bool { i := a.indexOf(n); return i < 0 || a.students[i].Absent }
		if n, ok := NextMarked(t, absent); ok {
			a.target, a.forced = a.indexOf(n), true
		}
	}
	a.shuffle = 10
	pKillTimer.Call(a.hwnd, tPick)
	pSetTimer.Call(a.hwnd, tShuffle, 70, 0)
}

// beitraege: Einträge + Züge in dieser Stunde
func (a *App) beitraege(i int) int {
	return a.students[i].Plus + a.students[i].Minus + a.picked[i]
}

// drawStudent: echter Zufall (nur nicht zweimal hintereinander dasselbe Kind)
// oder – mit Option – gewichtet: wer wenig Beiträge hat, wird deutlich häufiger gezogen.
func (a *App) drawStudent(pres []int) int {
	var cand []int
	for _, i := range pres {
		if i != a.pick || len(pres) == 1 {
			cand = append(cand, i)
		}
	}
	if !a.fairRand {
		return cand[rand.IntN(len(cand))]
	}
	sum := 0.0
	for _, i := range cand {
		sum += PickWeight(a.beitraege(i))
	}
	x := rand.Float64() * sum
	for _, i := range cand {
		x -= PickWeight(a.beitraege(i))
		if x < 0 {
			return i
		}
	}
	return cand[len(cand)-1]
}

func (a *App) shuffleTick() {
	pres := a.present()
	if a.shuffle > 1 && len(pres) > 1 {
		a.shuffle--
		n := pres[rand.IntN(len(pres))]
		for n == a.pick {
			n = pres[rand.IntN(len(pres))]
		}
		a.pick = n
		a.invalidate()
		return
	}
	pKillTimer.Call(a.hwnd, tShuffle)
	a.shuffle = 0
	if a.target < 0 || a.target >= len(a.students) || a.students[a.target].Absent {
		a.pick = -1
		a.invalidate()
		return
	}
	a.pick = a.target
	a.picked[a.target]++
	if a.forced { // Markierung aus der Klassenliste entfernen
		a.forced = false
		if t, err := readText(a.classFile()); err == nil {
			if nt, ok := RemoveMark(t, a.students[a.pick].Name); ok {
				writeFileSafe(a.classFile(), []byte("\xEF\xBB\xBF"+nt))
			}
		}
	}
	if a.fairRand {
		left := 0
		for _, i := range pres {
			if a.beitraege(i) == 0 {
				left++
			}
		}
		a.setStatus(fmt.Sprintf("Zufall: %s · noch %d ohne Beitrag", a.students[a.pick].Name, left), false)
	} else {
		a.setStatus("Zufall: "+a.students[a.pick].Name, false)
	}
	pSetTimer.Call(a.hwnd, tPick, pickShow, 0)
	a.invalidate()
}

// ---------- Übertrag / Übersicht ----------

func (a *App) openTransfer(cls string, k LessonKey) {
	recs, _, err := readRecords(a.csvFor(cls))
	if err != nil {
		a.setStatus("CSV nicht lesbar: "+err.Error(), true)
		a.relayout()
		return
	}
	if a.lesson && cls == a.className {
		recs = ReplaceLesson(recs, a.key, StudentRecords(a.key, a.start, "", a.students))
	}
	keys := Lessons(recs)
	if len(keys) == 0 {
		a.setStatus("Noch keine Stunde gespeichert", true)
		a.relayout()
		return
	}
	a.tvClass, a.tvRecs, a.tvKeys = cls, recs, keys
	a.tvIdx = len(keys) - 1
	for i, kk := range keys {
		if kk == k {
			a.tvIdx = i
		}
	}
	a.tvDone = map[string]bool{}
	a.view, a.collapsed, a.hover = vTransfer, false, hit{}
	a.setStatus("Zeile antippen = abhaken · ‹ › = andere Stunde", false)
	a.relayout()
}

func (a *App) tvCur() []Record {
	if a.tvIdx < 0 || a.tvIdx >= len(a.tvKeys) {
		return nil
	}
	return LessonRecords(a.tvRecs, a.tvKeys[a.tvIdx])
}

func (a *App) openOverview() {
	recs, _, err := readRecords(a.csvPath)
	if err != nil {
		a.setStatus("CSV nicht lesbar: "+err.Error(), true)
		a.relayout()
		return
	}
	if a.lesson && (a.saved || a.dirty) {
		recs = ReplaceLesson(recs, a.key, StudentRecords(a.key, a.start, "", a.students))
	}
	names := make([]string, len(a.students))
	for i, s := range a.students {
		names[i] = s.Name
	}
	a.ovRows = Summarize(recs, names)
	a.view, a.collapsed, a.hover = vOverview, false, hit{}
	a.setStatus(fmt.Sprintf("%d Stunden · Σ = Bilanz · Ø = pro anwesender Stunde", len(Lessons(recs))), false)
	a.relayout()
}

func (a *App) exportOverview() {
	p := filepath.Join(a.outDir, "Übersicht_"+a.className+".csv")
	if err := WriteOverview(p, a.ovRows); err != nil {
		a.setStatus("Nicht gespeichert – Übersicht in Excel offen?", true)
		a.invalidate()
		return
	}
	pShellExecuteW.Call(0, uintptr(unsafe.Pointer(u16("open"))), uintptr(unsafe.Pointer(u16(p))), 0, 0, 1)
	a.setStatus("Gespeichert: "+filepath.Base(p), false)
	a.invalidate()
}

// back: aus Übertrag/Übersicht/Menü zurück.
func (a *App) back() {
	if a.lesson {
		a.view, a.hover = vLesson, hit{}
		a.setStatus(a.className+" · Stunde "+strconv.Itoa(a.key.No), false)
		a.relayout()
		return
	}
	a.goSelect()
}

// ---------- Timer für Arbeitsphasen ----------

func (a *App) timerLeft() time.Duration {
	if a.tRunning {
		if d := time.Until(a.tEnd); d > 0 {
			return d
		}
		return 0
	}
	return a.tLeft
}

func (a *App) timerIdle() bool {
	return !a.tRunning && !a.tDone && a.tLeft == time.Duration(a.tSet)*time.Second
}

func (a *App) onTimerBtn(id string) {
	const minute = time.Minute
	switch id {
	case "play":
		if a.tRunning { // anhalten
			a.tLeft, a.tRunning = a.timerLeft(), false
			pKillTimer.Call(a.hwnd, tClock)
			a.setStatus("Timer angehalten", false)
			break
		}
		if a.tDone || a.tLeft <= 0 {
			a.tLeft, a.tDone = time.Duration(a.tSet)*time.Second, false
		}
		if a.timerIdle() || a.tTotal < a.tLeft {
			a.tTotal = a.tLeft
		}
		a.tEnd, a.tRunning = time.Now().Add(a.tLeft), true
		pSetTimer.Call(a.hwnd, tClock, 200, 0)
		a.setStatus("Timer läuft", false)
	case "stop":
		a.tRunning, a.tDone = false, false
		a.tLeft = time.Duration(a.tSet) * time.Second
		pKillTimer.Call(a.hwnd, tClock)
		pPlaySound.Call(0, 0, 0) // Glocke ggf. verstummen lassen
		a.setStatus("Timer zurückgesetzt", false)
	case "dec", "inc":
		d := minute
		if id == "dec" {
			d = -minute
		}
		switch {
		case a.tRunning: // laufende Zeit verlängern/verkürzen
			if a.timerLeft()+d >= time.Second {
				a.tEnd = a.tEnd.Add(d)
				a.tTotal += d
				if a.tTotal < a.timerLeft() {
					a.tTotal = a.timerLeft()
				}
			}
		case a.timerIdle() || a.tDone: // Dauer einstellen (1–99 Minuten)
			s := a.tSet + int(d/time.Second)
			if s < 60 || s > 99*60 {
				break
			}
			a.tSet, a.tDone = s, false
			a.tLeft = time.Duration(s) * time.Second
			a.saveSettings()
		default: // angehalten
			if a.tLeft+d >= time.Second {
				a.tLeft += d
			}
		}
	}
	a.invalidate()
}

func (a *App) clockTick() {
	if !a.tRunning {
		pKillTimer.Call(a.hwnd, tClock)
		return
	}
	if a.timerLeft() <= 0 {
		a.tRunning, a.tDone, a.tLeft = false, true, 0
		pKillTimer.Call(a.hwnd, tClock)
		playBell()
		a.setStatus("Die Arbeitszeit ist um", false)
	}
	a.invalidate()
}

func playBell() {
	if bellSound == nil {
		bellSound = BellWAV()
	}
	const sndAsync, sndNoDefault, sndMemory = 0x1, 0x2, 0x4
	pPlaySound.Call(uintptr(unsafe.Pointer(&bellSound[0])), 0, sndAsync|sndNoDefault|sndMemory)
}

// Ringfarbe: grün, in der letzten Minute gelb, in den letzten 10 Sekunden rot
func timerColor(left time.Duration, done bool) (r, g, b uint32) {
	switch {
	case done || left <= 10*time.Second:
		return 0xDC, 0x26, 0x26
	case left <= time.Minute:
		return 0xEA, 0xB3, 0x08
	}
	return 0x16, 0xA3, 0x4A
}

func f32(v float64) uintptr { return uintptr(math.Float32bits(float32(v))) }

// drawArc zeichnet einen Ring-Abschnitt ab 12 Uhr im Uhrzeigersinn (sweep in Grad).
// Mit GDI+ geglättet, sonst einfache GDI-Linie.
func drawArc(dc uintptr, r rect, width int32, sweep float64, cr, cg, cb uint32) {
	if sweep <= 0.2 {
		return
	}
	inset := float64(width) / 2
	x, y := float64(r.L)+inset, float64(r.T)+inset
	w, h := float64(r.R-r.L)-2*inset, float64(r.B-r.T)-2*inset
	if gdipToken != 0 {
		var g, pen uintptr
		pGdipCreateFromHDC.Call(dc, uintptr(unsafe.Pointer(&g)))
		if g != 0 {
			pGdipSetSmoothing.Call(g, 4) // AntiAlias
			argb := uintptr(0xFF000000 | cr<<16 | cg<<8 | cb)
			pGdipCreatePen1.Call(argb, f32(float64(width)), 2, uintptr(unsafe.Pointer(&pen))) // UnitPixel
			if pen != 0 {
				if sweep < 360 {
					pGdipSetPenStartCap.Call(pen, 2) // runde Enden
					pGdipSetPenEndCap.Call(pen, 2)
				}
				pGdipDrawArc.Call(g, pen, f32(x), f32(y), f32(w), f32(h), f32(-90), f32(sweep))
				pGdipDeletePen.Call(pen)
			}
			pGdipDeleteGraphics.Call(g)
			return
		}
	}
	// Ersatz ohne GDI+: GDI zeichnet gegen den Uhrzeigersinn vom Start- zum Endpunkt
	pen, _, _ := pCreatePen.Call(0, uintptr(width), rgb(cr, cg, cb))
	op, _, _ := pSelectObject.Call(dc, pen)
	cx, cy := x+w/2, y+h/2
	th := sweep * math.Pi / 180
	sx, sy := cx+w*math.Sin(th), cy-h*math.Cos(th)
	ix, iy := int32(x), int32(y)
	pArc.Call(dc, uintptr(ix), uintptr(iy), uintptr(ix+int32(w)), uintptr(iy+int32(h)),
		uintptr(int32(sx)), uintptr(int32(sy)), uintptr(int32(cx)), uintptr(int32(y)))
	pSelectObject.Call(dc, op)
	pDeleteObject.Call(pen)
}

func (a *App) paintTimer(dc uintptr, l layout) {
	fill(dc, rect{0, l.head, a.w, l.head + l.timerH}, cStatus)
	fill(dc, rect{0, l.head + l.timerH - a.sc(1), a.w, l.head + l.timerH}, cAbsent)

	left := a.timerLeft()
	frac := 1.0
	if !a.timerIdle() && a.tTotal > 0 {
		frac = float64(left) / float64(a.tTotal)
	}
	if a.tDone {
		frac = 0
	}
	if frac > 1 {
		frac = 1
	}
	rr := a.ringRect(l)
	ringW := a.sc(6)
	drawArc(dc, rr, ringW, 360, 0xE4, 0xE8, 0xEF) // Hintergrundring
	cr, cg, cb := timerColor(left, a.tDone)
	drawArc(dc, rr, ringW, 360*frac, cr, cg, cb)

	secs := int((left + time.Second - 1) / time.Second)
	digits := fmt.Sprintf("%02d:%02d", secs/60, secs%60)
	dcol := cText
	if a.tDone || (a.tRunning && left <= 10*time.Second) {
		dcol = cRed
	} else if !a.tRunning && !a.timerIdle() {
		dcol = cMuted // angehalten
	}
	b0 := a.timerBtnRect(0, l)
	text(dc, digits, rect{rr.R + a.sc(6), l.head, b0.L - a.sc(4), l.head + l.timerH}, a.fClock, dcol, dtCenter)

	for k, id := range timerBtns {
		r := a.timerBtnRect(k, l)
		bg := cTile
		if a.hover.kind == "tbtn" && a.hover.id == id {
			bg = cRowHot
		}
		round(dc, r, a.sc(5), bg)
		lbl := map[string]string{"dec": "−1", "inc": "+1", "play": "▶", "stop": "■"}[id]
		f := a.fSym
		if id == "dec" || id == "inc" {
			f = a.fItem
		}
		if id == "play" && a.tRunning {
			lbl = "❚❚"
		}
		text(dc, lbl, r, f, cText, dtCenter)
	}
}

// ---------- Größe / Spalten ----------

func (a *App) setZoom(i int) {
	if i < 0 || i >= len(zooms) {
		return
	}
	a.zoomIdx = i
	a.storeProfile()
	a.makeFonts()
	a.setStatus(fmt.Sprintf("Größe %d %% (für diesen Bildschirm)", int(zooms[i]*100+0.5)), false)
	a.relayout()
}

func (a *App) setCols(c int) {
	if c < 0 || c > maxCols {
		return
	}
	a.cols = c
	a.storeProfile()
	a.setStatus(a.colsLabel()+" (für diesen Bildschirm)", false)
	a.relayout()
}

func (a *App) colsLabel() string {
	if a.cols == 0 {
		return "Spalten: automatisch"
	}
	return "Spalten: " + strconv.Itoa(a.cols)
}

// ---------- Layout ----------

type layout struct {
	head, status, pad, gap, btnW, rowH int32
	timerH                             int32 // Höhe des Timer-Bereichs (0 = ausgeblendet)
	tileW, tileH, zoneW                int32
	itemW, itemH, top, foot            int32 // Raster für Übertrag/Übersicht
	cols, rows                         int
}

// gridFit verteilt n Einträge auf Spalten, sodass sie in die Höhe avail passen.
func gridFit(n int, avail, itemH int32, maxRows int) (int, int) {
	fit := 1
	if itemH > 0 && avail > itemH {
		fit = int(avail / itemH)
	}
	if maxRows > 0 && fit > maxRows {
		fit = maxRows
	}
	if n < 1 {
		n = 1
	}
	cols := (n + fit - 1) / fit
	return cols, (n + cols - 1) / cols
}

func (a *App) lay() layout {
	l := layout{
		head: a.sc(26), status: a.sc(18), pad: a.sc(5), gap: a.sc(4), btnW: a.sc(24), rowH: a.sc(30),
		tileW: a.sc(118), tileH: a.sc(38), zoneW: a.sc(30), top: a.sc(20), foot: a.sc(38),
	}
	wa := a.workArea()
	H := wa.B - wa.T - 2
	switch a.view {
	case vLesson:
		if a.timerShown {
			l.timerH = a.sc(64)
		}
		n := len(a.students)
		avail := H - l.head - l.timerH - l.status - 2*l.pad + l.gap
		l.cols, l.rows = gridFit(n, avail, l.tileH+l.gap, 15)
		if a.cols > 0 && n > 0 {
			c := a.cols
			if c > n {
				c = n
			}
			r := (n + c - 1) / c
			if int32(r)*(l.tileH+l.gap) <= avail { // passt die gewünschte Spaltenzahl in die Höhe?
				l.cols, l.rows = c, r
			}
		}
	case vTransfer:
		l.itemW, l.itemH = a.sc(290), a.sc(24)
		l.cols, l.rows = gridFit(len(a.tvCur()), H-l.head-l.status-2*l.pad-l.top-l.foot, l.itemH, 0)
	case vOverview:
		l.itemW, l.itemH = a.sc(330), a.sc(22)
		l.cols, l.rows = gridFit(len(a.ovRows), H-l.head-l.status-2*l.pad-l.top-l.foot, l.itemH, 0)
	}
	return l
}

func (a *App) headerButtons() []string {
	switch a.view {
	case vLesson:
		return []string{"close", "min", "menu", "timer", "rand", "undo"}
	case vSelect:
		return []string{"close", "min", "side", "zoom"}
	case vTransfer:
		return []string{"close", "min", "next", "prev"}
	}
	return []string{"close", "min"}
}

func (a *App) btnEnabled(b string) bool {
	switch b {
	case "undo":
		return len(a.undo) > 0
	case "prev":
		return a.tvIdx > 0
	case "next":
		return a.tvIdx < len(a.tvKeys)-1
	}
	return true
}

func (a *App) btnRect(i int, l layout) rect {
	r := a.w - int32(i+1)*l.btnW - a.sc(2)
	return rect{r, a.sc(1), r + l.btnW - a.sc(1), l.head - a.sc(1)}
}

// tileRect: Feld an Anzeigeposition pos (siehe a.order).
func (a *App) tileRect(pos int, l layout) rect {
	col, row := int32(pos/l.rows), int32(pos%l.rows)
	x := l.pad + col*(l.tileW+l.gap)
	y := l.head + l.timerH + l.pad + row*(l.tileH+l.gap)
	return rect{x, y, x + l.tileW, y + l.tileH}
}

// Timer-Bereich: Ring links, Digitalanzeige, rechts 2×2 Knöpfe (−1, +1, Start/Pause, Stopp)
var timerBtns = []string{"dec", "inc", "play", "stop"}

func (a *App) ringRect(l layout) rect {
	d := l.timerH - a.sc(12)
	x, y := l.pad+a.sc(3), l.head+a.sc(6)
	return rect{x, y, x + d, y + d}
}

func (a *App) timerBtnRect(k int, l layout) rect {
	bw := a.sc(30)
	bh := (l.timerH - a.sc(14)) / 2
	x0 := a.w - l.pad - 2*bw - a.sc(4)
	x := x0 + int32(k%2)*(bw+a.sc(4))
	y := l.head + a.sc(5) + int32(k/2)*(bh+a.sc(4))
	return rect{x, y, x + bw, y + bh}
}

func (a *App) itemRect(i int, l layout) rect {
	col, row := int32(i/l.rows), int32(i%l.rows)
	x := l.pad + col*(l.itemW+l.gap)
	y := l.head + l.pad + l.top + row*l.itemH
	return rect{x, y, x + l.itemW, y + l.itemH - a.sc(2)}
}

func (a *App) footRect(k, count int, l layout) rect {
	y0 := l.head + l.pad + l.top + int32(l.rows)*l.itemH + a.sc(5)
	y1 := y0 + l.foot - a.sc(10)
	bw := (a.w - 2*l.pad - int32(count-1)*l.gap) / int32(count)
	x := l.pad + int32(k)*(bw+l.gap)
	return rect{x, y0, x + bw, y1}
}

func (a *App) footLabels() []string {
	if a.view == vOverview {
		return []string{"Als Excel-Datei öffnen", "Zurück"}
	}
	if a.lesson {
		return []string{"Zurück zur Stunde"}
	}
	return []string{"Fertig – zur Klassenauswahl"}
}

func (a *App) rowRect(i int, l layout) rect {
	y := l.head + l.pad + int32(i)*l.rowH
	return rect{l.pad, y, a.w - l.pad, y + l.rowH - a.sc(2)}
}

// Zeilen der Auswahlseite: Klassen + 2 Ordner-Einträge
func (a *App) selRows() int { return len(a.classes) + 2 }

type menuItem struct {
	id, label string
	stepper   bool // links − / rechts +
	check     bool // Kästchen zum Abhaken
	checked   bool
}

func (a *App) menuItems() []menuItem {
	side := "rechts"
	if a.side == 1 {
		side = "links"
	}
	order := "wie in der Datei"
	if a.sortAlpha {
		order = "alphabetisch"
	}
	return []menuItem{
		{id: "end", label: "Stunde beenden"},
		{id: "transfer", label: "Übertrag für Lehrmeister"},
		{id: "overview", label: "Übersicht"},
		{id: "switch", label: "Klasse wechseln"},
		{id: "size", label: fmt.Sprintf("Größe: %d %%", int(zooms[a.zoomIdx]*100+0.5)), stepper: true},
		{id: "cols", label: a.colsLabel(), stepper: true},
		{id: "order", label: "Reihenfolge: " + order},
		{id: "fair", label: "Zufall: wenig Beiträge bevorzugen", check: true, checked: a.fairRand},
		{id: "side", label: "Fensterseite: " + side},
		{id: "back", label: "Zurück zur Stunde"},
	}
}

func (a *App) relayout() {
	if a.hwnd == 0 {
		return
	}
	l := a.lay()
	var w, h int32
	switch a.view {
	case vLesson:
		w = 2*l.pad + int32(l.cols)*l.tileW + int32(l.cols-1)*l.gap
		h = l.head + l.timerH + 2*l.pad + int32(l.rows)*(l.tileH+l.gap) - l.gap + l.status
	case vTransfer, vOverview:
		w = 2*l.pad + int32(l.cols)*l.itemW + int32(l.cols-1)*l.gap
		h = l.head + l.pad + l.top + int32(l.rows)*l.itemH + l.foot + l.status
	case vMenu:
		w = a.sc(250)
		h = l.head + 2*l.pad + int32(len(a.menuItems()))*l.rowH + l.status
	default:
		w = a.sc(250)
		h = l.head + 2*l.pad + int32(a.selRows())*l.rowH + l.status
	}
	if min := int32(len(a.headerButtons())+4) * l.btnW; w < min {
		w = min
	}
	if a.collapsed {
		h = l.head + l.timerH + 2 // Namensliste eingeklappt, Timer bleibt sichtbar
	}
	a.w, a.h = w, h
	w += 2 // Rahmen
	h += 2

	wa := a.workArea()
	var x, y int32
	if a.userMoved {
		var r rect
		pGetWindowRect.Call(a.hwnd, uintptr(unsafe.Pointer(&r)))
		x, y = r.L, r.T
		if a.side == 0 { // rechts verankert: rechte Kante halten
			x = r.R - w
		}
	} else {
		if a.side == 0 {
			x = wa.R - w
		} else {
			x = wa.L
		}
		y = wa.T + (wa.B-wa.T-h)/2
	}
	// im sichtbaren Bereich halten
	if x+w > wa.R {
		x = wa.R - w
	}
	if x < wa.L {
		x = wa.L
	}
	if y+h > wa.B {
		y = wa.B - h
	}
	if y < wa.T {
		y = wa.T
	}
	pSetWindowPos.Call(a.hwnd, hwndTopmost, uintptr(x), uintptr(y), uintptr(w), uintptr(h), swpNoActivate)
	a.invalidate()
}

func (a *App) invalidate() { pInvalidateRect.Call(a.hwnd, 0, 0) }

// ---------- Fonts ----------

func mkFont(px int32, bold bool, face string) uintptr {
	wt := 400
	if bold {
		wt = 700
	}
	f, _, _ := pCreateFontW.Call(uintptr(-px), 0, 0, 0, uintptr(wt), 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(u16(face))))
	return f
}

func (a *App) makeFonts() {
	for _, f := range []uintptr{a.fName, a.fScore, a.fBtn, a.fHead, a.fSmall, a.fItem, a.fSym, a.fClock} {
		if f != 0 {
			pDeleteObject.Call(f)
		}
	}
	a.fName = mkFont(a.sc(13), true, "Segoe UI")
	a.fScore = mkFont(a.sc(13), true, "Segoe UI")
	a.fBtn = mkFont(a.sc(20), true, "Segoe UI")
	a.fHead = mkFont(a.sc(12.5), true, "Segoe UI")
	a.fSmall = mkFont(a.sc(11), false, "Segoe UI")
	a.fItem = mkFont(a.sc(12), false, "Segoe UI")
	a.fSym = mkFont(a.sc(14), false, "Segoe UI Symbol")
	a.fClock = mkFont(a.sc(30), true, "Segoe UI")
}

// ---------- Zeichnen ----------

func fill(dc uintptr, r rect, c uintptr) {
	b, _, _ := pCreateSolidBrush.Call(c)
	pFillRect.Call(dc, uintptr(unsafe.Pointer(&r)), b)
	pDeleteObject.Call(b)
}

func round(dc uintptr, r rect, rad int32, c uintptr) {
	b, _, _ := pCreateSolidBrush.Call(c)
	ob, _, _ := pSelectObject.Call(dc, b)
	np, _, _ := pGetStockObject.Call(8) // NULL_PEN
	op, _, _ := pSelectObject.Call(dc, np)
	pRoundRect.Call(dc, uintptr(r.L), uintptr(r.T), uintptr(r.R+1), uintptr(r.B+1), uintptr(rad), uintptr(rad))
	pSelectObject.Call(dc, op)
	pSelectObject.Call(dc, ob)
	pDeleteObject.Call(b)
}

func text(dc uintptr, s string, r rect, font, color uintptr, flags uintptr) {
	pSelectObject.Call(dc, font)
	pSetTextColor.Call(dc, color)
	pDrawTextW.Call(dc, uintptr(unsafe.Pointer(u16(s))), ^uintptr(0), uintptr(unsafe.Pointer(&r)), flags|dtSingleLine|dtVCenter|dtNoPrefix|dtEndEllipsis)
}

func scoreStr(v int) string {
	if v > 0 {
		return "+" + strconv.Itoa(v)
	}
	if v < 0 {
		return "−" + strconv.Itoa(-v)
	}
	return "0"
}

func scoreColor(v int) uintptr {
	if v > 0 {
		return cGreen
	}
	if v < 0 {
		return cRed
	}
	return cMuted
}

func shortDate(d string) string {
	if p := strings.Split(d, "."); len(p) == 3 {
		return p[0] + "." + p[1] + "."
	}
	return d
}

var btnLabel = map[string]string{"close": "×", "min": "–", "side": "↔", "zoom": "A", "menu": "≡",
	"rand": "⚄", "undo": "↺", "prev": "‹", "next": "›", "timer": "◷"}

func (a *App) title() string {
	switch a.view {
	case vLesson:
		if a.collapsed {
			plus, minus := 0, 0
			for _, s := range a.students {
				if s.Score() > 0 {
					plus++
				} else if s.Score() < 0 {
					minus++
				}
			}
			return fmt.Sprintf("%s  (%d+ / %d−)", a.className, plus, minus)
		}
		return fmt.Sprintf("%s · Std. %d", a.className, a.key.No)
	case vMenu:
		return "Menü · " + a.className
	case vTransfer:
		if len(a.tvKeys) == 0 {
			return a.tvClass
		}
		k := a.tvKeys[a.tvIdx]
		t := fmt.Sprintf("%s · %s Std. %d", a.tvClass, shortDate(k.Date), k.No)
		if a.lesson && a.tvClass == a.className && k == a.key {
			t += " (läuft)"
		}
		return t
	case vOverview:
		return "Übersicht · " + a.className
	}
	return "Mitarbeit – Klasse wählen"
}

func (a *App) paint(dc uintptr) {
	l := a.lay()
	pSetBkMode.Call(dc, 1) // TRANSPARENT
	fill(dc, rect{0, 0, a.w, a.h}, cBg)

	// Kopfzeile
	fill(dc, rect{0, 0, a.w, l.head}, cHeader)
	btns := a.headerButtons()
	titleR := rect{a.sc(8), 0, a.w - int32(len(btns))*l.btnW - a.sc(4), l.head}
	text(dc, a.title(), titleR, a.fHead, cHeaderTxt, dtLeft)
	for i, b := range btns {
		r := a.btnRect(i, l)
		en := a.btnEnabled(b)
		if en && a.hover.kind == "btn" && a.hover.id == b {
			c := cHeaderBtn
			if b == "close" {
				c = rgb(0xC4, 0x2B, 0x1C)
			}
			round(dc, r, a.sc(4), c)
		}
		lbl := btnLabel[b]
		if b == "min" && a.collapsed {
			lbl = "▢"
		}
		col := cHeaderTxt
		if !en {
			col = cDisabled
		}
		if b == "rand" && a.shuffle > 0 {
			col = cPick
		}
		if b == "timer" && (a.tRunning || a.tDone) { // läuft der Timer, zeigt der Knopf seine Farbe
			cr, cg, cb := timerColor(a.timerLeft(), a.tDone)
			col = rgb(cr, cg, cb)
		}
		text(dc, lbl, r, a.fSym, col, dtCenter)
	}
	if l.timerH > 0 {
		a.paintTimer(dc, l)
	}
	if a.collapsed {
		return
	}

	switch a.view {
	case vLesson:
		a.paintLesson(dc, l)
	case vMenu:
		a.paintMenu(dc, l)
	case vTransfer:
		a.paintTransfer(dc, l)
	case vOverview:
		a.paintOverview(dc, l)
	default:
		a.paintSelect(dc, l)
	}

	// Statuszeile
	sr := rect{0, a.h - l.status, a.w, a.h}
	fill(dc, sr, cStatus)
	st := a.status
	col := cMuted
	if a.statusErr {
		col = cRed
	}
	if a.view == vLesson && a.hover.kind == "tile" {
		s := a.students[a.hover.idx]
		col = cText
		if s.Absent {
			st = s.Name + ": abwesend · Mitte = wieder da"
		} else {
			st = fmt.Sprintf("%s: +%d / −%d", s.Name, s.Plus, s.Minus)
			if a.hover.zone == zMiddle {
				st += " · Mitte = abwesend"
			}
		}
	}
	if a.view == vLesson && a.hover.kind == "btn" {
		switch a.hover.id {
		case "undo":
			st, col = "Letzten Klick rückgängig machen", cText
		case "rand":
			st, col = "Zufällig ein anwesendes Kind auswählen", cText
		case "menu":
			st, col = "Menü: Stunde beenden, Übertrag, Übersicht, Optionen …", cText
		case "timer":
			st, col = "Timer für Arbeitsphasen ein-/ausblenden", cText
		case "min":
			st, col = "Namensliste ein-/ausklappen", cText
		}
	}
	if a.view == vLesson && a.hover.kind == "tbtn" {
		col = cText
		switch a.hover.id {
		case "dec":
			st = "1 Minute weniger"
		case "inc":
			st = "1 Minute mehr"
		case "play":
			st = "Start / Pause"
		case "stop":
			st = "Zurücksetzen"
		}
	}
	text(dc, st, rect{sr.L + a.sc(6), sr.T, sr.R - a.sc(4), sr.B}, a.fSmall, col, dtLeft)
}

func (a *App) paintLesson(dc uintptr, l layout) {
	for pos, i := range a.order {
		s := a.students[i]
		r := a.tileRect(pos, l)
		if i == a.pick {
			d := a.sc(2)
			round(dc, rect{r.L - d, r.T - d, r.R + d, r.B + d}, a.sc(8), cPick)
		}
		hov := a.hover.kind == "tile" && a.hover.idx == i
		mid := rect{r.L + l.zoneW + a.sc(2), r.T + a.sc(2), r.R - l.zoneW - a.sc(2), r.T + (r.B-r.T)/2 + a.sc(1)}
		mid2 := rect{mid.L, mid.B - a.sc(2), mid.R, r.B - a.sc(2)}

		if s.Absent {
			bg := cAbsent
			if hov {
				bg = cRowHot
			}
			round(dc, r, a.sc(6), bg)
			text(dc, s.Short, rect{r.L, mid.T, r.R, mid.B}, a.fName, cAbsentTxt, dtCenter)
			text(dc, "abw.", rect{r.L, mid2.T, r.R, mid2.B}, a.fSmall, cAbsentTxt, dtCenter)
			continue
		}

		bg := cTile
		if s.Score() > 0 {
			bg = cTilePos
		} else if s.Score() < 0 {
			bg = cTileNeg
		}
		round(dc, r, a.sc(6), bg)
		mz := rect{r.L, r.T, r.L + l.zoneW, r.B}
		pz := rect{r.R - l.zoneW, r.T, r.R, r.B}
		mc, pc := cMinusZone, cPlusZone
		if (hov && a.hover.zone == zMinus) || (a.flashIdx == i && a.flashZone == zMinus) {
			mc = cMinusHot
		}
		if (hov && a.hover.zone == zPlus) || (a.flashIdx == i && a.flashZone == zPlus) {
			pc = cPlusHot
		}
		round(dc, mz, a.sc(6), mc)
		fill(dc, rect{mz.R - a.sc(6), mz.T, mz.R, mz.B}, mc)
		round(dc, pz, a.sc(6), pc)
		fill(dc, rect{pz.L, pz.T, pz.L + a.sc(6), pz.B}, pc)
		text(dc, "−", mz, a.fBtn, cRed, dtCenter)
		text(dc, "+", pz, a.fBtn, cGreen, dtCenter)
		text(dc, s.Short, mid, a.fName, cText, dtCenter)
		text(dc, scoreStr(s.Score()), mid2, a.fScore, scoreColor(s.Score()), dtCenter)
	}
}

func (a *App) paintSelect(dc uintptr, l layout) {
	for i := 0; i < a.selRows(); i++ {
		r := a.rowRect(i, l)
		hov := a.hover.kind == "row" && a.hover.idx == i
		var lbl string
		c, f := cText, a.fName
		switch {
		case i < len(a.classes):
			lbl = a.classes[i]
			bg := cTile
			if hov {
				bg = cRowHot
			}
			round(dc, r, a.sc(6), bg)
		case i == len(a.classes):
			lbl, c, f = "Klassenlisten-Ordner öffnen …", cMuted, a.fSmall
		default:
			lbl, c, f = "Auswertungs-Ordner öffnen …", cMuted, a.fSmall
		}
		if hov && i >= len(a.classes) {
			round(dc, r, a.sc(6), cRowHot)
		}
		text(dc, lbl, rect{r.L + a.sc(10), r.T, r.R - a.sc(6), r.B}, f, c, dtLeft)
	}
}

func (a *App) paintMenu(dc uintptr, l layout) {
	for i, m := range a.menuItems() {
		r := a.rowRect(i, l)
		hov := a.hover.kind == "row" && a.hover.idx == i
		if m.stepper {
			round(dc, r, a.sc(6), cTile)
			mz := rect{r.L, r.T, r.L + l.zoneW, r.B}
			pz := rect{r.R - l.zoneW, r.T, r.R, r.B}
			mc, pc := cStepZone, cStepZone
			if hov && a.hover.zone == zMinus {
				mc = cRowHot
			}
			if hov && a.hover.zone == zPlus {
				pc = cRowHot
			}
			round(dc, mz, a.sc(6), mc)
			fill(dc, rect{mz.R - a.sc(6), mz.T, mz.R, mz.B}, mc)
			round(dc, pz, a.sc(6), pc)
			fill(dc, rect{pz.L, pz.T, pz.L + a.sc(6), pz.B}, pc)
			text(dc, "−", mz, a.fBtn, cText, dtCenter)
			text(dc, "+", pz, a.fBtn, cText, dtCenter)
			text(dc, m.label, rect{mz.R, r.T, pz.L, r.B}, a.fName, cText, dtCenter)
			continue
		}
		bg, c, f := cTile, cText, a.fName
		if m.id == "back" || m.check {
			c, f = cMuted, a.fItem
		}
		if m.check {
			c = cText
		}
		if hov {
			bg = cRowHot
		}
		round(dc, r, a.sc(6), bg)
		lx := r.L + a.sc(10)
		if m.check {
			box := "☐"
			bc := cMuted
			if m.checked {
				box, bc = "☑", cGreen
			}
			text(dc, box, rect{r.L + a.sc(6), r.T, r.L + a.sc(26), r.B}, a.fSym, bc, dtCenter)
			lx = r.L + a.sc(28)
		}
		text(dc, m.label, rect{lx, r.T, r.R - a.sc(6), r.B}, f, c, dtLeft)
	}
}

func (a *App) paintFoot(dc uintptr, l layout) {
	labels := a.footLabels()
	for k, lbl := range labels {
		r := a.footRect(k, len(labels), l)
		bg := cHeader
		if a.hover.kind == "foot" && a.hover.idx == k {
			bg = cHeaderBtn
		}
		round(dc, r, a.sc(6), bg)
		text(dc, lbl, r, a.fItem, cHeaderTxt, dtCenter)
	}
}

// Spalten im Übertrag: Haken | Name | Wert | Anmerkung
func (a *App) tvCols(r rect) (chk, name, val, note rect) {
	chk = rect{r.L + a.sc(2), r.T, r.L + a.sc(20), r.B}
	note = rect{r.R - a.sc(78), r.T, r.R - a.sc(4), r.B}
	val = rect{note.L - a.sc(40), r.T, note.L - a.sc(4), r.B}
	name = rect{chk.R, r.T, val.L - a.sc(4), r.B}
	return
}

func (a *App) paintTransfer(dc uintptr, l layout) {
	recs := a.tvCur()
	for c := 0; c < l.cols; c++ {
		x := l.pad + int32(c)*(l.itemW+l.gap)
		_, name, val, note := a.tvCols(rect{x, l.head + l.pad, x + l.itemW, l.head + l.pad + l.top})
		text(dc, "Name", name, a.fSmall, cMuted, dtLeft)
		text(dc, "Wert", val, a.fSmall, cMuted, dtCenter)
		text(dc, "Anmerkung", note, a.fSmall, cMuted, dtLeft)
	}
	for i, r := range recs {
		rr := a.itemRect(i, l)
		done := a.tvDone[r.Name]
		bg := cTile
		if done {
			bg = cDone
		}
		if a.hover.kind == "item" && a.hover.idx == i {
			bg = cRowHot
		}
		round(dc, rr, a.sc(5), bg)
		chk, name, val, note := a.tvCols(rr)
		tc := cText
		if done {
			tc = cAbsentTxt
			text(dc, "✓", chk, a.fSym, cGreen, dtCenter)
		}
		text(dc, r.Name, name, a.fItem, tc, dtLeft)
		vs, vc := scoreStr(r.Value), scoreColor(r.Value)
		if r.Absent {
			vs, vc = "abw.", cMuted
		}
		if done {
			vc = cAbsentTxt
		}
		text(dc, vs, val, a.fName, vc, dtCenter)
		text(dc, r.Note, note, a.fSmall, cMuted, dtLeft)
	}
	a.paintFoot(dc, l)
}

var ovTitles = []string{"Std", "abw", "+", "−", "Σ", "Ø"}
var ovWidths = []float64{28, 28, 30, 30, 34, 38}

// ovCells liefert Namensbereich und die Zahlenspalten der Übersicht.
func (a *App) ovCells(r rect) (rect, []rect) {
	cells := make([]rect, len(ovWidths))
	x := r.R - a.sc(4)
	for i := len(ovWidths) - 1; i >= 0; i-- {
		w := a.sc(ovWidths[i])
		cells[i] = rect{x - w, r.T, x, r.B}
		x -= w
	}
	return rect{r.L + a.sc(6), r.T, x - a.sc(4), r.B}, cells
}

func (a *App) paintOverview(dc uintptr, l layout) {
	for c := 0; c < l.cols; c++ {
		x := l.pad + int32(c)*(l.itemW+l.gap)
		name, cells := a.ovCells(rect{x, l.head + l.pad, x + l.itemW, l.head + l.pad + l.top})
		text(dc, "Name", name, a.fSmall, cMuted, dtLeft)
		for i, t := range ovTitles {
			text(dc, t, cells[i], a.fSmall, cMuted, dtCenter)
		}
	}
	for i, s := range a.ovRows {
		rr := a.itemRect(i, l)
		round(dc, rr, a.sc(5), cTile)
		name, cells := a.ovCells(rr)
		text(dc, s.Name, name, a.fItem, cText, dtLeft)
		vals := []string{strconv.Itoa(s.Lessons), strconv.Itoa(s.Absent), strconv.Itoa(s.Plus), strconv.Itoa(s.Minus), scoreStr(s.Score), s.Avg()}
		for k, v := range vals {
			c, f := cText, a.fItem
			if k == 4 {
				c, f = scoreColor(s.Score), a.fName
			}
			if k == 1 || k == 5 {
				c = cMuted
			}
			text(dc, v, cells[k], f, c, dtCenter)
		}
	}
	a.paintFoot(dc, l)
}

// ---------- Eingabe ----------

func inRect(x, y int32, r rect) bool { return x >= r.L && x < r.R && y >= r.T && y < r.B }

func (a *App) hitTest(x, y int32) hit {
	l := a.lay()
	if y < l.head {
		for i, b := range a.headerButtons() {
			r := a.btnRect(i, l)
			if x >= r.L && x < r.R {
				return hit{kind: "btn", id: b}
			}
		}
		return hit{kind: "drag"}
	}
	if l.timerH > 0 && y < l.head+l.timerH {
		for k, id := range timerBtns {
			if inRect(x, y, a.timerBtnRect(k, l)) {
				return hit{kind: "tbtn", id: id}
			}
		}
		return hit{kind: "drag"} // am Timer-Hintergrund lässt sich das Fenster auch verschieben
	}
	if a.collapsed {
		return hit{}
	}
	switch a.view {
	case vLesson:
		for pos, i := range a.order {
			r := a.tileRect(pos, l)
			if inRect(x, y, r) {
				z := zMiddle
				if x < r.L+l.zoneW {
					z = zMinus
				} else if x >= r.R-l.zoneW {
					z = zPlus
				}
				return hit{kind: "tile", idx: i, zone: z}
			}
		}
	case vSelect:
		for i := 0; i < a.selRows(); i++ {
			if inRect(x, y, a.rowRect(i, l)) {
				return hit{kind: "row", idx: i}
			}
		}
	case vMenu:
		for i, m := range a.menuItems() {
			r := a.rowRect(i, l)
			if inRect(x, y, r) {
				z := zMiddle
				if m.stepper && x < r.L+l.zoneW {
					z = zMinus
				} else if m.stepper && x >= r.R-l.zoneW {
					z = zPlus
				}
				return hit{kind: "row", id: m.id, idx: i, zone: z}
			}
		}
	case vTransfer, vOverview:
		labels := a.footLabels()
		for k := range labels {
			if inRect(x, y, a.footRect(k, len(labels), l)) {
				return hit{kind: "foot", idx: k}
			}
		}
		if a.view == vTransfer {
			for i := range a.tvCur() {
				if inRect(x, y, a.itemRect(i, l)) {
					return hit{kind: "item", idx: i}
				}
			}
		}
	}
	return hit{}
}

func (a *App) onButton(id string) {
	if !a.btnEnabled(id) {
		return
	}
	switch id {
	case "close":
		a.quit()
	case "min":
		a.collapsed = !a.collapsed
		a.relayout()
	case "side":
		a.toggleSide()
	case "zoom":
		a.setZoom((a.zoomIdx + 1) % len(zooms))
	case "menu":
		a.view, a.hover = vMenu, hit{}
		a.setStatus("Größe und Spalten gelten je Bildschirm", false)
		a.relayout()
	case "rand":
		a.random()
	case "timer":
		a.timerShown = !a.timerShown
		a.relayout()
	case "undo":
		a.undoLast()
	case "prev", "next":
		if id == "prev" {
			a.tvIdx--
		} else {
			a.tvIdx++
		}
		a.tvDone = map[string]bool{}
		a.relayout()
	}
}

func (a *App) toggleSide() {
	a.side = 1 - a.side
	a.userMoved = false
	a.saveSettings()
	a.relayout()
}

func (a *App) onMenu(id string, z zone) {
	switch id {
	case "end":
		a.endLesson()
	case "transfer":
		a.openTransfer(a.className, a.key)
	case "overview":
		a.openOverview()
	case "switch":
		a.leaveLesson()
	case "size":
		if z == zMinus {
			a.setZoom(a.zoomIdx - 1)
		} else if z == zPlus {
			a.setZoom(a.zoomIdx + 1)
		}
	case "cols":
		if z == zMinus {
			a.setCols(a.cols - 1)
		} else if z == zPlus {
			a.setCols(a.cols + 1)
		}
	case "order":
		a.sortAlpha = !a.sortAlpha
		a.order = DisplayOrder(a.students, a.sortAlpha)
		a.saveSettings()
		a.relayout()
	case "fair":
		a.fairRand = !a.fairRand
		a.saveSettings()
		if a.fairRand {
			a.setStatus("Zufall bevorzugt Kinder mit wenig Beiträgen", false)
		} else {
			a.setStatus("Echter Zufall", false)
		}
		a.relayout()
	case "side":
		a.toggleSide()
	case "back":
		a.back()
	}
}

func openFolder(p string) {
	os.MkdirAll(p, 0755)
	pShellExecuteW.Call(0, uintptr(unsafe.Pointer(u16("open"))), uintptr(unsafe.Pointer(u16(p))), 0, 0, 1)
}

func (a *App) onDown(x, y int32, right bool) {
	h := a.hitTest(x, y)
	switch h.kind {
	case "drag":
		if right {
			return
		}
		a.dragging = true
		pGetCursorPos.Call(uintptr(unsafe.Pointer(&a.dragStart)))
		pGetWindowRect.Call(a.hwnd, uintptr(unsafe.Pointer(&a.dragWin)))
		pSetCapture.Call(a.hwnd)
	case "btn":
		if !right {
			a.onButton(h.id)
		}
	case "tbtn":
		if !right {
			a.onTimerBtn(h.id)
		}
	case "tile":
		switch {
		case right, h.zone == zMinus: // Rechtsklick = Minus
			a.addPoint(h.idx, false)
		case h.zone == zPlus:
			a.addPoint(h.idx, true)
		default:
			a.toggleAbsent(h.idx)
		}
	case "row":
		if right {
			return
		}
		if a.view == vMenu {
			a.onMenu(h.id, h.zone)
			return
		}
		switch {
		case h.idx < len(a.classes):
			if a.startLesson(a.classes[h.idx]) {
				a.relayout()
			}
		case h.idx == len(a.classes):
			openFolder(a.classDir)
		default:
			openFolder(a.outDir)
		}
	case "item":
		if recs := a.tvCur(); h.idx < len(recs) {
			n := recs[h.idx].Name
			a.tvDone[n] = !a.tvDone[n]
			a.invalidate()
		}
	case "foot":
		if a.view == vOverview && h.idx == 0 {
			a.exportOverview()
			return
		}
		a.back()
	}
}

func (a *App) onMove(x, y int32) {
	if a.dragging {
		var p point
		pGetCursorPos.Call(uintptr(unsafe.Pointer(&p)))
		nx := a.dragWin.L + p.X - a.dragStart.X
		ny := a.dragWin.T + p.Y - a.dragStart.Y
		pSetWindowPos.Call(a.hwnd, 0, uintptr(nx), uintptr(ny), 0, 0, swpNoSize|swpNoZOrder|swpNoActivate)
		if p.X != a.dragStart.X || p.Y != a.dragStart.Y {
			a.userMoved = true
		}
		return
	}
	if !a.tracking {
		t := trackMouseEvent{cbSize: uint32(unsafe.Sizeof(trackMouseEvent{})), dwFlags: 2, hwndTrack: a.hwnd}
		pTrackMouseEvent.Call(uintptr(unsafe.Pointer(&t)))
		a.tracking = true
	}
	h := a.hitTest(x, y)
	if h != a.hover {
		a.hover = h
		a.invalidate()
	}
}

func lparamXY(lp uintptr) (int32, int32) {
	return int32(int16(lp & 0xFFFF)), int32(int16((lp >> 16) & 0xFFFF))
}

func wndProc(hwnd, msg, wp, lp uintptr) uintptr {
	a := app
	switch msg {
	case wmPaint:
		var ps paintStruct
		hdc, _, _ := pBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		var cr rect
		pGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&cr)))
		mem, _, _ := pCreateCompatibleDC.Call(hdc)
		bmp, _, _ := pCreateCompatibleBitmap.Call(hdc, uintptr(cr.R), uintptr(cr.B))
		old, _, _ := pSelectObject.Call(mem, bmp)
		a.w, a.h = cr.R, cr.B
		a.paint(mem)
		pBitBlt.Call(hdc, 0, 0, uintptr(cr.R), uintptr(cr.B), mem, 0, 0, 0x00CC0020)
		pSelectObject.Call(mem, old)
		pDeleteObject.Call(bmp)
		pDeleteDC.Call(mem)
		pEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		return 0
	case wmEraseBkgnd:
		return 1
	case wmMouseActivate:
		return 3 // MA_NOACTIVATE: Tafelprogramm behält den Fokus
	case wmLButtonDown, wmRButtonDown:
		x, y := lparamXY(lp)
		a.onDown(x, y, msg == wmRButtonDown)
		return 0
	case wmLButtonUp:
		if a.dragging {
			a.dragging = false
			pReleaseCapture.Call()
			a.updateMonitor() // evtl. auf anderen Bildschirm gezogen
		}
		return 0
	case wmMouseMove:
		x, y := lparamXY(lp)
		a.onMove(x, y)
		return 0
	case wmMouseLeave:
		a.tracking = false
		if a.hover != (hit{}) {
			a.hover = hit{}
			a.invalidate()
		}
		return 0
	case wmTimer:
		switch wp {
		case tTopmost:
			pSetWindowPos.Call(hwnd, hwndTopmost, 0, 0, 0, 0, swpNoMove|swpNoSize|swpNoActivate)
			if a.dirty && a.save() {
				a.invalidate()
			}
		case tFlash:
			pKillTimer.Call(hwnd, tFlash)
			a.flashIdx = -1
			a.invalidate()
		case tShuffle:
			a.shuffleTick()
		case tPick:
			pKillTimer.Call(hwnd, tPick)
			a.pick = -1
			a.invalidate()
		case tClock:
			a.clockTick()
		}
		return 0
	case wmDpiChanged:
		a.updateMonitor()
		return 0
	case wmDisplayChange:
		a.updateMonitor()
		a.relayout()
		return 0
	case wmClose:
		a.quit()
		return 0
	case wmDestroy:
		pPostQuitMessage.Call(0)
		return 0
	}
	r, _, _ := pDefWindowProcW.Call(hwnd, msg, wp, lp)
	return r
}

func msgBox(text string, flags uintptr) int {
	r, _, _ := pMessageBoxW.Call(app.hwnd, uintptr(unsafe.Pointer(u16(text))), uintptr(unsafe.Pointer(u16("Mitarbeit"))), flags|mbTopmost)
	return int(r)
}

func main() {
	runtime.LockOSThread()
	// Skalierung je Bildschirm (Windows 10/11); sonst wie bisher systemweit
	if pSetProcessDpiAwarenessContext.Find() == nil {
		pSetProcessDpiAwarenessContext.Call(^uintptr(3)) // DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2 (-4)
	} else {
		pSetProcessDPIAware.Call()
	}

	// GDI+ für den geglätteten Timer-Ring (fehlt es, wird einfach gezeichnet)
	if pGdiplusStartup.Find() == nil {
		in := struct {
			version                    uint32
			debugCallback              uintptr
			suppressBg, suppressCodecs int32
		}{version: 1}
		if r, _, _ := pGdiplusStartup.Call(uintptr(unsafe.Pointer(&gdipToken)), uintptr(unsafe.Pointer(&in)), 0); r != 0 {
			gdipToken = 0
		}
	}

	a := app
	exe, err := os.Executable()
	if err == nil {
		a.baseDir = filepath.Dir(exe)
	} else {
		a.baseDir, _ = os.Getwd()
	}
	a.classDir = filepath.Join(a.baseDir, "Klassen")
	a.outDir = filepath.Join(a.baseDir, "Auswertung")
	a.loadSettings()

	dc, _, _ := pGetDC.Call(0)
	dpiX, _, _ := pGetDeviceCaps.Call(dc, 88)
	pReleaseDC.Call(0, dc)
	if dpiX > 0 {
		a.sysDpi = float64(dpiX) / 96.0
	}
	a.dpi = a.sysDpi
	a.refreshClasses()
	a.setStatus("Klasse antippen zum Starten", false)

	hInst, _, _ := pGetModuleHandleW.Call(0)
	cursor, _, _ := pLoadCursorW.Call(0, 32512)
	icon, _, _ := pLoadIconW.Call(hInst, 1)
	if icon == 0 {
		icon, _, _ = pLoadIconW.Call(0, 32512)
	}
	cls := u16("MitarbeitFenster")
	wc := wndClassEx{
		cbSize:        uint32(unsafe.Sizeof(wndClassEx{})),
		lpfnWndProc:   syscall.NewCallback(wndProc),
		hInstance:     hInst,
		hIcon:         icon,
		hIconSm:       icon,
		hCursor:       cursor,
		lpszClassName: cls,
	}
	pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
	hwnd, _, _ := pCreateWindowExW.Call(wsExTopmost|wsExNoActivate|wsExAppWindow, uintptr(unsafe.Pointer(cls)),
		uintptr(unsafe.Pointer(u16("Mitarbeit"))), wsPopup|wsBorder, 0, 0, 100, 100, 0, 0, hInst, 0)
	if hwnd == 0 {
		return
	}
	a.hwnd = hwnd

	// Klasse direkt per Startparameter, z. B. Verknüpfung: Mitarbeit.exe 7b
	if len(os.Args) > 1 {
		want := strings.TrimSuffix(strings.Join(os.Args[1:], " "), ".txt")
		for _, c := range a.classes {
			if strings.EqualFold(c, want) {
				a.startLesson(c)
				break
			}
		}
	}

	a.updateMonitor() // Skalierung, Größe und Spalten des Bildschirms übernehmen
	a.relayout()
	pShowWindow.Call(hwnd, 4) // SW_SHOWNOACTIVATE
	pSetTimer.Call(hwnd, tTopmost, 3000, 0)

	var m msgT
	for {
		r, _, _ := pGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		pDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
}
