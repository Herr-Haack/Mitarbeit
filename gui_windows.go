//go:build windows

package main

// Fenster mit reiner Win32-API (keine Zusatzbibliotheken, keine Installation nötig).

import (
	"fmt"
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

	pRegisterClassExW   = user32.NewProc("RegisterClassExW")
	pCreateWindowExW    = user32.NewProc("CreateWindowExW")
	pDefWindowProcW     = user32.NewProc("DefWindowProcW")
	pGetMessageW        = user32.NewProc("GetMessageW")
	pTranslateMessage   = user32.NewProc("TranslateMessage")
	pDispatchMessageW   = user32.NewProc("DispatchMessageW")
	pPostQuitMessage    = user32.NewProc("PostQuitMessage")
	pDestroyWindow      = user32.NewProc("DestroyWindow")
	pBeginPaint         = user32.NewProc("BeginPaint")
	pEndPaint           = user32.NewProc("EndPaint")
	pInvalidateRect     = user32.NewProc("InvalidateRect")
	pFillRect           = user32.NewProc("FillRect")
	pDrawTextW          = user32.NewProc("DrawTextW")
	pSetWindowPos       = user32.NewProc("SetWindowPos")
	pGetWindowRect      = user32.NewProc("GetWindowRect")
	pGetClientRect      = user32.NewProc("GetClientRect")
	pShowWindow         = user32.NewProc("ShowWindow")
	pLoadCursorW        = user32.NewProc("LoadCursorW")
	pLoadIconW          = user32.NewProc("LoadIconW")
	pSetTimer           = user32.NewProc("SetTimer")
	pKillTimer          = user32.NewProc("KillTimer")
	pMessageBoxW        = user32.NewProc("MessageBoxW")
	pSetCapture         = user32.NewProc("SetCapture")
	pReleaseCapture     = user32.NewProc("ReleaseCapture")
	pGetCursorPos       = user32.NewProc("GetCursorPos")
	pTrackMouseEvent    = user32.NewProc("TrackMouseEvent")
	pGetDC              = user32.NewProc("GetDC")
	pReleaseDC          = user32.NewProc("ReleaseDC")
	pSetProcessDPIAware = user32.NewProc("SetProcessDPIAware")
	pMonitorFromWindow  = user32.NewProc("MonitorFromWindow")
	pMonitorFromPoint   = user32.NewProc("MonitorFromPoint")
	pGetMonitorInfoW    = user32.NewProc("GetMonitorInfoW")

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

	pGetModuleHandleW = kernel32.NewProc("GetModuleHandleW")
	pShellExecuteW    = shell32.NewProc("ShellExecuteW")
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
	dtVCenter     = 0x04
	dtSingleLine  = 0x20
	dtNoPrefix    = 0x800
	dtEndEllipsis = 0x8000

	mbOK               = 0x0
	mbAbortRetryIgnore = 0x2
	mbYesNo            = 0x4
	mbIconWarning      = 0x30
	mbIconInfo         = 0x40
	mbTopmost          = 0x40000
	idAbort            = 3
	idRetry            = 4
	idIgnore           = 5
	idYes              = 6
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

type monitorInfo struct {
	cbSize  uint32
	monitor rect
	work    rect
	flags   uint32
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
	cBg        = rgb(0xE6, 0xE9, 0xEE)
	cTile      = rgb(0xFF, 0xFF, 0xFF)
	cTilePos   = rgb(0xD9, 0xF2, 0xDF)
	cTileNeg   = rgb(0xFB, 0xE1, 0xE1)
	cText      = rgb(0x1F, 0x29, 0x37)
	cMuted     = rgb(0x6B, 0x72, 0x80)
	cGreen     = rgb(0x16, 0x7A, 0x3A)
	cRed       = rgb(0xB4, 0x23, 0x18)
	cPlusZone  = rgb(0xC8, 0xEB, 0xD1)
	cMinusZone = rgb(0xF6, 0xCF, 0xCF)
	cPlusHot   = rgb(0x9E, 0xDB, 0xAE)
	cMinusHot  = rgb(0xEE, 0xA9, 0xA9)
	cRowHot    = rgb(0xD5, 0xDE, 0xEC)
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

type hit struct {
	kind string // "btn", "tile", "row", "drag", ""
	id   string // Button-Name
	idx  int
	zone zone
}

type App struct {
	hwnd             uintptr
	baseDir          string
	classDir, outDir string

	lesson    bool
	classes   []string
	className string
	students  []Student
	csvPath   string
	date      string
	dirty     bool

	status    string
	statusErr bool

	side      int // 0 = rechts, 1 = links
	zoomIdx   int
	collapsed bool
	userMoved bool

	hover     hit
	tracking  bool
	dragging  bool
	dragStart point
	dragWin   rect

	flashIdx  int
	flashZone zone

	dpi                                float64
	fName, fScore, fBtn, fHead, fSmall uintptr

	w, h int32
}

var zooms = []float64{1.0, 1.25, 1.5, 1.75, 2.0}

var app = &App{flashIdx: -1}

func (a *App) sc(v float64) int32 { return int32(v*a.dpi*zooms[a.zoomIdx] + 0.5) }

// ---------- Einstellungen ----------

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
		v, _ := strconv.Atoi(strings.TrimSpace(kv[1]))
		switch strings.TrimSpace(kv[0]) {
		case "seite":
			if v == 0 || v == 1 {
				a.side = v
			}
		case "groesse":
			if v >= 0 && v < len(zooms) {
				a.zoomIdx = v
			}
		}
	}
}

func (a *App) saveSettings() {
	os.WriteFile(a.settingsPath(), []byte(fmt.Sprintf("seite=%d\r\ngroesse=%d\r\n", a.side, a.zoomIdx)), 0644)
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
	a.className = name
	a.students = st
	a.csvPath = filepath.Join(a.outDir, "Mitarbeit_"+name+".csv")
	a.date = time.Now().Format("02.01.2006")
	found, err := LoadToday(a.csvPath, a.date, a.students)
	a.lesson = true
	a.dirty = false
	switch {
	case err != nil:
		a.setStatus("CSV nicht lesbar: "+err.Error(), true)
	case found:
		a.setStatus("Heute schon Einträge – es wird weitergezählt", false)
	default:
		a.setStatus(fmt.Sprintf("%d Kinder · links − / rechts +", len(st)), false)
	}
	return true
}

func (a *App) setStatus(s string, isErr bool) { a.status, a.statusErr = s, isErr }

func (a *App) save() bool {
	if !a.lesson || !a.dirty {
		return true
	}
	if err := SaveToday(a.csvPath, a.date, a.students); err != nil {
		a.setStatus("Nicht gespeichert! CSV in Excel offen? Neuer Versuch läuft …", true)
		return false
	}
	a.dirty = false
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

func (a *App) addPoint(i, d int, z zone) {
	a.students[i].Score += d
	a.dirty = true
	a.flashIdx, a.flashZone = i, z
	pSetTimer.Call(a.hwnd, 2, 220, 0)
	a.save()
	a.invalidate()
}

// ---------- Layout ----------

type layout struct {
	head, status, pad, gap, tileW, tileH, zoneW, rowH, btnW int32
	cols, rows                                              int
}

func (a *App) lay() layout {
	l := layout{
		head: a.sc(26), status: a.sc(18), pad: a.sc(5), gap: a.sc(4),
		tileW: a.sc(118), tileH: a.sc(38), zoneW: a.sc(30), rowH: a.sc(30), btnW: a.sc(24),
	}
	if a.lesson {
		n := len(a.students)
		wa := a.workArea()
		avail := (wa.B - wa.T) - l.head - l.status - 2*l.pad + l.gap
		maxRows := int(avail / (l.tileH + l.gap))
		if maxRows > 15 {
			maxRows = 15
		}
		if maxRows < 1 {
			maxRows = 1
		}
		l.cols = (n + maxRows - 1) / maxRows
		l.rows = (n + l.cols - 1) / l.cols
	}
	return l
}

func (a *App) workArea() rect {
	var mon uintptr
	if a.hwnd != 0 {
		mon, _, _ = pMonitorFromWindow.Call(a.hwnd, 2)
	} else {
		mon, _, _ = pMonitorFromPoint.Call(0, 1)
	}
	mi := monitorInfo{cbSize: uint32(unsafe.Sizeof(monitorInfo{}))}
	pGetMonitorInfoW.Call(mon, uintptr(unsafe.Pointer(&mi)))
	return mi.work
}

func (a *App) headerButtons() []string {
	if a.lesson {
		return []string{"close", "min", "side", "zoom", "menu"}
	}
	return []string{"close", "min", "side", "zoom"}
}

func (a *App) btnRect(i int, l layout) rect {
	r := a.w - int32(i+1)*l.btnW - a.sc(2)
	return rect{r, a.sc(1), r + l.btnW - a.sc(1), l.head - a.sc(1)}
}

func (a *App) tileRect(i int, l layout) rect {
	col := int32(i / l.rows)
	row := int32(i % l.rows)
	x := l.pad + col*(l.tileW+l.gap)
	y := l.head + l.pad + row*(l.tileH+l.gap)
	return rect{x, y, x + l.tileW, y + l.tileH}
}

func (a *App) rowRect(i int, l layout) rect {
	y := l.head + l.pad + int32(i)*l.rowH
	return rect{l.pad, y, a.w - l.pad, y + l.rowH - a.sc(2)}
}

// Zeilen der Auswahlseite: Klassen + 2 Ordner-Einträge
func (a *App) selRows() int { return len(a.classes) + 2 }

func (a *App) relayout() {
	l := a.lay()
	var w, h int32
	if a.lesson {
		w = 2*l.pad + int32(l.cols)*l.tileW + int32(l.cols-1)*l.gap
		h = l.head + 2*l.pad + int32(l.rows)*(l.tileH+l.gap) - l.gap + l.status
	} else {
		w = a.sc(250)
		h = l.head + 2*l.pad + int32(a.selRows())*l.rowH + l.status
	}
	if min := int32(len(a.headerButtons())+3) * l.btnW; w < min {
		w = min
	}
	if a.collapsed {
		h = l.head + 2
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
		if a.collapsed {
			y = wa.T + (wa.B-wa.T-(a.lay().head+2))/2
		}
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

func mkFont(px int32, bold bool) uintptr {
	wt := 400
	if bold {
		wt = 700
	}
	f, _, _ := pCreateFontW.Call(uintptr(-px), 0, 0, 0, uintptr(wt), 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(u16("Segoe UI"))))
	return f
}

func (a *App) makeFonts() {
	for _, f := range []uintptr{a.fName, a.fScore, a.fBtn, a.fHead, a.fSmall} {
		if f != 0 {
			pDeleteObject.Call(f)
		}
	}
	a.fName = mkFont(a.sc(13), true)
	a.fScore = mkFont(a.sc(13), true)
	a.fBtn = mkFont(a.sc(20), true)
	a.fHead = mkFont(a.sc(12.5), true)
	a.fSmall = mkFont(a.sc(11), false)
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

var btnLabel = map[string]string{"close": "×", "min": "–", "side": "↔", "zoom": "A", "menu": "≡"}

func (a *App) paint(dc uintptr) {
	l := a.lay()
	pSetBkMode.Call(dc, 1) // TRANSPARENT
	fill(dc, rect{0, 0, a.w, a.h}, cBg)

	// Kopfzeile
	fill(dc, rect{0, 0, a.w, l.head}, cHeader)
	title := "Mitarbeit – Klasse wählen"
	if a.lesson {
		title = a.className
		if a.collapsed {
			plus, minus := 0, 0
			for _, s := range a.students {
				if s.Score > 0 {
					plus++
				} else if s.Score < 0 {
					minus++
				}
			}
			title = fmt.Sprintf("%s  (%d+ / %d−)", a.className, plus, minus)
		}
	}
	btns := a.headerButtons()
	titleR := rect{a.sc(8), 0, a.w - int32(len(btns))*l.btnW - a.sc(4), l.head}
	text(dc, title, titleR, a.fHead, cHeaderTxt, dtLeft)
	for i, b := range btns {
		r := a.btnRect(i, l)
		if a.hover.kind == "btn" && a.hover.id == b {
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
		text(dc, lbl, r, a.fHead, cHeaderTxt, dtCenter)
	}
	if a.collapsed {
		return
	}

	if a.lesson {
		for i, s := range a.students {
			r := a.tileRect(i, l)
			bg := cTile
			if s.Score > 0 {
				bg = cTilePos
			} else if s.Score < 0 {
				bg = cTileNeg
			}
			round(dc, r, a.sc(6), bg)
			hov := a.hover.kind == "tile" && a.hover.idx == i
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

			mid := rect{mz.R + a.sc(2), r.T + a.sc(2), pz.L - a.sc(2), r.T + (r.B-r.T)/2 + a.sc(1)}
			text(dc, s.Short, mid, a.fName, cText, dtCenter)
			sc := cMuted
			if s.Score > 0 {
				sc = cGreen
			} else if s.Score < 0 {
				sc = cRed
			}
			mid2 := rect{mid.L, mid.B - a.sc(2), mid.R, r.B - a.sc(2)}
			text(dc, scoreStr(s.Score), mid2, a.fScore, sc, dtCenter)
		}
	} else {
		for i := 0; i < a.selRows(); i++ {
			r := a.rowRect(i, l)
			hov := a.hover.kind == "row" && a.hover.idx == i
			var lbl string
			c := cText
			f := a.fName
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

	// Statuszeile
	sr := rect{0, a.h - l.status, a.w, a.h}
	fill(dc, sr, cStatus)
	st := a.status
	col := cMuted
	if a.statusErr {
		col = cRed
	}
	if a.lesson && a.hover.kind == "tile" {
		s := a.students[a.hover.idx]
		st = s.Name + ": " + scoreStr(s.Score)
		col = cText
	}
	text(dc, st, rect{sr.L + a.sc(6), sr.T, sr.R - a.sc(4), sr.B}, a.fSmall, col, dtLeft)
}

// ---------- Eingabe ----------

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
	if a.collapsed {
		return hit{}
	}
	if a.lesson {
		for i := range a.students {
			r := a.tileRect(i, l)
			if x >= r.L && x < r.R && y >= r.T && y < r.B {
				z := zMiddle
				if x < r.L+l.zoneW {
					z = zMinus
				} else if x >= r.R-l.zoneW {
					z = zPlus
				}
				return hit{kind: "tile", idx: i, zone: z}
			}
		}
	} else {
		for i := 0; i < a.selRows(); i++ {
			r := a.rowRect(i, l)
			if x >= r.L && x < r.R && y >= r.T && y < r.B {
				return hit{kind: "row", idx: i}
			}
		}
	}
	return hit{}
}

func (a *App) onButton(id string) {
	switch id {
	case "close":
		pSendClose(a.hwnd)
	case "min":
		a.collapsed = !a.collapsed
		a.relayout()
	case "side":
		a.side = 1 - a.side
		a.userMoved = false
		a.saveSettings()
		a.relayout()
	case "zoom":
		a.zoomIdx = (a.zoomIdx + 1) % len(zooms)
		a.saveSettings()
		a.makeFonts()
		a.relayout()
		a.setStatus(fmt.Sprintf("Größe %d %%", int(zooms[a.zoomIdx]*100)), false)
	case "menu":
		if !a.saveOrAsk() {
			return
		}
		a.lesson = false
		a.collapsed = false
		a.refreshClasses()
		a.setStatus("Klasse antippen zum Starten", false)
		a.relayout()
	}
}

func pSendClose(hwnd uintptr) {
	if app.saveOrAsk() {
		pDestroyWindow.Call(hwnd)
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
	case "tile":
		switch {
		case right:
			a.addPoint(h.idx, -1, zMinus) // Rechtsklick = Minus
		case h.zone == zMinus:
			a.addPoint(h.idx, -1, zMinus)
		case h.zone == zPlus:
			a.addPoint(h.idx, +1, zPlus)
		}
	case "row":
		if right {
			return
		}
		switch {
		case h.idx < len(a.classes):
			if a.startLesson(a.classes[h.idx]) {
				a.hover = hit{}
				a.relayout()
			}
		case h.idx == len(a.classes):
			openFolder(a.classDir)
		default:
			openFolder(a.outDir)
		}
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
		case 1:
			pSetWindowPos.Call(hwnd, hwndTopmost, 0, 0, 0, 0, swpNoMove|swpNoSize|swpNoActivate)
			if a.dirty && a.save() {
				a.invalidate()
			}
		case 2:
			pKillTimer.Call(hwnd, 2)
			a.flashIdx = -1
			a.invalidate()
		}
		return 0
	case wmDisplayChange:
		a.relayout()
		return 0
	case wmClose:
		pSendClose(hwnd)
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
	pSetProcessDPIAware.Call()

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
	a.dpi = float64(dpiX) / 96.0
	if a.dpi <= 0 {
		a.dpi = 1
	}
	a.makeFonts()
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

	a.relayout()
	pShowWindow.Call(hwnd, 4) // SW_SHOWNOACTIVATE
	pSetTimer.Call(hwnd, 1, 3000, 0)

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
