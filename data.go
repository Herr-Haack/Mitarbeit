package main

// Plattformunabhängige Logik: Klassenlisten lesen, Kürzel bilden, CSV pflegen.

import (
	"errors"
	"os"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"
)

type Student struct {
	Name  string // voller Name (Spaltenüberschrift in der CSV)
	Short string // Anzeige im Feld
	Score int    // Bilanz heute
}

// cp1252 0x80-0x9F (der Rest entspricht Latin-1)
var cp1252 = [32]rune{
	'€', 0x81, '‚', 'ƒ', '„', '…', '†', '‡', 'ˆ', '‰', 'Š', '‹', 'Œ', 0x8D, 'Ž', 0x8F,
	0x90, '‘', '’', '“', '”', '•', '–', '—', '˜', '™', 'š', '›', 'œ', 0x9D, 'ž', 'Ÿ',
}

// decodeText erkennt UTF-8 (mit/ohne BOM), UTF-16 (mit BOM) und sonst Windows-1252 (ANSI).
func decodeText(b []byte) string {
	if len(b) >= 3 && b[0] == 0xEF && b[1] == 0xBB && b[2] == 0xBF {
		return string(b[3:])
	}
	if len(b) >= 2 && ((b[0] == 0xFF && b[1] == 0xFE) || (b[0] == 0xFE && b[1] == 0xFF)) {
		le := b[0] == 0xFF
		b = b[2:]
		u := make([]uint16, 0, len(b)/2)
		for i := 0; i+1 < len(b); i += 2 {
			if le {
				u = append(u, uint16(b[i])|uint16(b[i+1])<<8)
			} else {
				u = append(u, uint16(b[i])<<8|uint16(b[i+1]))
			}
		}
		return string(utf16.Decode(u))
	}
	if utf8.Valid(b) {
		return string(b)
	}
	var sb strings.Builder
	for _, c := range b {
		if c >= 0x80 && c <= 0x9F {
			sb.WriteRune(cp1252[c-0x80])
		} else {
			sb.WriteRune(rune(c))
		}
	}
	return sb.String()
}

func readText(path string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return decodeText(b), nil
}

// ParseClass liest eine Namensliste. Eine Zeile pro Kind.
// Optional mit eigenem Kürzel: "Max Mustermann; MaM". Leere Zeilen und Zeilen mit # werden ignoriert.
func ParseClass(text string) []Student {
	var list []Student
	seen := map[string]bool{}
	text = strings.TrimPrefix(text, "\xEF\xBB\xBF")
	for _, line := range strings.Split(strings.ReplaceAll(text, "\r", ""), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		name, short := line, ""
		if i := strings.IndexAny(line, ";\t"); i >= 0 {
			name, short = strings.TrimSpace(line[:i]), strings.TrimSpace(line[i+1:])
		}
		name = strings.Join(strings.Fields(name), " ")
		if name == "" || seen[strings.ToLower(name)] {
			continue
		}
		seen[strings.ToLower(name)] = true
		list = append(list, Student{Name: name, Short: short})
	}
	assignShorts(list)
	return list
}

// splitName liefert Vor- und Nachname ("Max Mustermann" oder "Mustermann, Max").
func splitName(name string) (first, last string) {
	if i := strings.Index(name, ","); i >= 0 {
		return strings.TrimSpace(name[i+1:]), strings.TrimSpace(name[:i])
	}
	f := strings.Fields(name)
	if len(f) == 1 {
		return f[0], ""
	}
	return f[0], f[len(f)-1]
}

const maxShort = 8

func truncRunes(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "."
}

// assignShorts: Vorname; bei doppelten Vornamen zusätzlich Anfang des Nachnamens ("Max M.").
func assignShorts(list []Student) {
	firstCount := map[string]int{}
	for _, s := range list {
		f, _ := splitName(s.Name)
		firstCount[strings.ToLower(f)]++
	}
	for i := range list {
		if list[i].Short != "" {
			continue
		}
		f, l := splitName(list[i].Name)
		if firstCount[strings.ToLower(f)] <= 1 || l == "" {
			list[i].Short = truncRunes(f, maxShort)
			continue
		}
		// so viele Buchstaben des Nachnamens wie nötig
		lr := []rune(l)
		var short string
		for k := 1; k <= len(lr); k++ {
			cand := string(lr[:k])
			unique := true
			for j := range list {
				if j == i {
					continue
				}
				f2, l2 := splitName(list[j].Name)
				if strings.EqualFold(f2, f) && strings.HasPrefix(strings.ToLower(l2), strings.ToLower(cand)) {
					unique = false
					break
				}
			}
			if unique || k == len(lr) {
				fr := []rune(f)
				room := maxShort - k - 2 // Platz für Vorname
				if room < 2 {
					room = 2
				}
				fs := f
				if len(fr) > room {
					fs = string(fr[:room])
				}
				short = fs + " " + cand + "."
				break
			}
		}
		list[i].Short = short
	}
	// Absicherung: verbleibende Dubletten durchnummerieren
	count := map[string]int{}
	for _, s := range list {
		count[s.Short]++
	}
	n := map[string]int{}
	for i := range list {
		if count[list[i].Short] > 1 {
			n[list[i].Short]++
			list[i].Short = list[i].Short + strconv.Itoa(n[list[i].Short])
		}
	}
}

// ---------- CSV (Trennzeichen ";" für deutsches Excel) ----------

func parseCSV(text string) [][]string {
	var rows [][]string
	var row []string
	var field strings.Builder
	inQ := false
	r := []rune(text)
	for i := 0; i < len(r); i++ {
		c := r[i]
		if inQ {
			if c == '"' {
				if i+1 < len(r) && r[i+1] == '"' {
					field.WriteRune('"')
					i++
				} else {
					inQ = false
				}
			} else {
				field.WriteRune(c)
			}
			continue
		}
		switch c {
		case '"':
			inQ = true
		case ';':
			row = append(row, field.String())
			field.Reset()
		case '\r':
		case '\n':
			row = append(row, field.String())
			field.Reset()
			rows = append(rows, row)
			row = nil
		default:
			field.WriteRune(c)
		}
	}
	if field.Len() > 0 || len(row) > 0 {
		row = append(row, field.String())
		rows = append(rows, row)
	}
	// komplett leere Zeilen entfernen
	out := rows[:0]
	for _, rw := range rows {
		empty := true
		for _, f := range rw {
			if strings.TrimSpace(f) != "" {
				empty = false
				break
			}
		}
		if !empty {
			out = append(out, rw)
		}
	}
	return out
}

func csvField(s string) string {
	if strings.ContainsAny(s, ";\"\n\r") {
		return `"` + strings.ReplaceAll(s, `"`, `""`) + `"`
	}
	return s
}

func readCSV(path string) ([][]string, error) {
	text, err := readText(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	return parseCSV(text), nil
}

func sameName(a, b string) bool {
	return strings.EqualFold(strings.TrimSpace(a), strings.TrimSpace(b))
}

func colIndex(header []string, name string) int {
	for i, h := range header {
		if i > 0 && sameName(h, name) {
			return i
		}
	}
	return -1
}

// LoadToday liest bereits gespeicherte Werte des heutigen Tages (z. B. zweite Stunde am selben Tag).
func LoadToday(path, date string, students []Student) (found bool, err error) {
	rows, err := readCSV(path)
	if err != nil || len(rows) < 2 {
		return false, err
	}
	header := rows[0]
	for _, rw := range rows[1:] {
		if len(rw) == 0 || strings.TrimSpace(rw[0]) != date {
			continue
		}
		for i := range students {
			c := colIndex(header, students[i].Name)
			if c >= 0 && c < len(rw) {
				if v, e := strconv.Atoi(strings.TrimSpace(rw[c])); e == nil {
					students[i].Score = v
				}
			}
		}
		return true, nil
	}
	return false, nil
}

// SaveToday schreibt/aktualisiert die Zeile für das Datum. Neue Kinder bekommen eine neue Spalte,
// bestehende Spalten und Zeilen bleiben erhalten.
func SaveToday(path, date string, students []Student) error {
	rows, err := readCSV(path)
	if err != nil {
		return err
	}
	var header []string
	if len(rows) > 0 && strings.EqualFold(strings.TrimSpace(rows[0][0]), "Datum") {
		header = rows[0]
		rows = rows[1:]
	} else {
		header = []string{"Datum"}
		rows = nil
	}
	for _, s := range students {
		if colIndex(header, s.Name) < 0 {
			header = append(header, s.Name)
		}
	}
	idx := -1
	for i, rw := range rows {
		if len(rw) > 0 && strings.TrimSpace(rw[0]) == date {
			idx = i
			break
		}
	}
	if idx < 0 {
		rows = append(rows, []string{date})
		idx = len(rows) - 1
	}
	for i := range rows {
		for len(rows[i]) < len(header) {
			rows[i] = append(rows[i], "")
		}
	}
	for _, s := range students {
		rows[idx][colIndex(header, s.Name)] = strconv.Itoa(s.Score)
	}
	sortRowsByDate(rows)

	var sb strings.Builder
	sb.WriteString("\xEF\xBB\xBF") // BOM, damit Excel Umlaute richtig anzeigt
	all := append([][]string{header}, rows...)
	for _, rw := range all {
		for j, f := range rw {
			if j > 0 {
				sb.WriteString(";")
			}
			sb.WriteString(csvField(f))
		}
		sb.WriteString("\r\n")
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, []byte(sb.String()), 0644); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return err
	}
	return nil
}

// dateKey macht aus "19.11.2026" "20261119"; unbekannte Formate bleiben an ihrer Stelle (stabil).
func dateKey(s string) (string, bool) {
	p := strings.Split(strings.TrimSpace(s), ".")
	if len(p) != 3 {
		return "", false
	}
	for _, x := range p {
		for _, c := range x {
			if !unicode.IsDigit(c) {
				return "", false
			}
		}
	}
	d, m, y := p[0], p[1], p[2]
	if len(d) == 1 {
		d = "0" + d
	}
	if len(m) == 1 {
		m = "0" + m
	}
	if len(y) == 2 {
		y = "20" + y
	}
	return y + m + d, true
}

func sortRowsByDate(rows [][]string) {
	sort.SliceStable(rows, func(i, j int) bool {
		a, okA := dateKey(rows[i][0])
		b, okB := dateKey(rows[j][0])
		if okA && okB {
			return a < b
		}
		return false
	})
}
