package main

// Plattformunabhängige Logik: Klassenlisten lesen, Kürzel bilden, Stunden-CSV pflegen, Übersicht.

import (
	"errors"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"
)

type Student struct {
	Name   string // voller Name (wie in der Klassenliste)
	Short  string // Anzeige im Feld
	Plus   int    // Pluspunkte in dieser Stunde
	Minus  int    // Minuspunkte in dieser Stunde
	Absent bool   // in dieser Stunde abwesend
}

func (s Student) Score() int { return s.Plus - s.Minus }

// Clamp3 begrenzt die Bilanz auf die Lehrmeister-Skala −3 … +3.
func Clamp3(v int) int {
	if v > 3 {
		return 3
	}
	if v < -3 {
		return -3
	}
	return v
}

// NoteFor erzeugt die Standard-Anmerkung, z. B. "+4 / −1".
func NoteFor(plus, minus int) string {
	if plus == 0 && minus == 0 {
		return ""
	}
	return fmt.Sprintf("+%d / −%d", plus, minus)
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

// parseLine zerlegt eine Zeile der Klassenliste. Ausrufezeichen am Anfang oder Ende markieren
// ein Kind für die nächste Zufallsauswahl (Anzahl = Reihenfolge: "!" zuerst, dann "!!" …).
func parseLine(line string) (name, short string, marks int, ok bool) {
	line = strings.TrimSpace(line)
	if line == "" || strings.HasPrefix(line, "#") {
		return "", "", 0, false
	}
	for strings.HasPrefix(line, "!") {
		marks++
		line = strings.TrimSpace(line[1:])
	}
	for strings.HasSuffix(line, "!") {
		marks++
		line = strings.TrimSpace(line[:len(line)-1])
	}
	name = line
	if i := strings.IndexAny(line, ";\t"); i >= 0 {
		name, short = strings.TrimSpace(line[:i]), strings.TrimSpace(line[i+1:])
	}
	name = strings.Join(strings.Fields(name), " ")
	return name, short, marks, name != ""
}

func classLines(text string) []string {
	return strings.Split(strings.ReplaceAll(strings.TrimPrefix(text, "\xEF\xBB\xBF"), "\r", ""), "\n")
}

// ParseClass liest eine Namensliste. Eine Zeile pro Kind.
// Optional mit eigenem Kürzel: "Max Mustermann; MaM". Leere Zeilen und Zeilen mit # werden ignoriert.
func ParseClass(text string) []Student {
	var list []Student
	seen := map[string]bool{}
	for _, line := range classLines(text) {
		name, short, _, ok := parseLine(line)
		if !ok || seen[strings.ToLower(name)] {
			continue
		}
		seen[strings.ToLower(name)] = true
		list = append(list, Student{Name: name, Short: short})
	}
	assignShorts(list)
	return list
}

// NextMarked liefert das markierte Kind mit den wenigsten "!" (bei Gleichstand das erste in der Datei).
// skip schließt Kinder aus (z. B. abwesende); deren Markierung bleibt erhalten.
func NextMarked(text string, skip func(name string) bool) (string, bool) {
	best, bestMarks := "", 0
	for _, line := range classLines(text) {
		name, _, marks, ok := parseLine(line)
		if !ok || marks == 0 || (skip != nil && skip(name)) {
			continue
		}
		if bestMarks == 0 || marks < bestMarks {
			best, bestMarks = name, marks
		}
	}
	return best, bestMarks > 0
}

// RemoveMark entfernt die Ausrufezeichen beim genannten Kind; alles andere bleibt unverändert.
func RemoveMark(text, name string) (string, bool) {
	lines := strings.Split(text, "\n")
	for i, raw := range lines {
		n, _, marks, ok := parseLine(raw)
		if !ok || marks == 0 || !sameName(n, name) {
			continue
		}
		cr := strings.HasSuffix(raw, "\r")
		bom := strings.HasPrefix(raw, "\xEF\xBB\xBF")
		l := strings.TrimSpace(strings.TrimPrefix(strings.TrimSuffix(raw, "\r"), "\xEF\xBB\xBF"))
		l = strings.TrimSpace(strings.Trim(l, "! \t"))
		if bom {
			l = "\xEF\xBB\xBF" + l
		}
		if cr {
			l += "\r"
		}
		lines[i] = l
		return strings.Join(lines, "\n"), true
	}
	return text, false
}

// writeFileSafe schreibt über eine Zwischendatei, damit bei Fehlern nichts halb geschrieben ist.
func writeFileSafe(path string, b []byte) error {
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0644); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return err
	}
	return nil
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

// writeCSV schreibt UTF-8 mit BOM (damit Excel Umlaute richtig anzeigt) über eine Zwischendatei.
func writeCSV(path string, rows [][]string) error {
	var sb strings.Builder
	sb.WriteString("\xEF\xBB\xBF")
	for _, rw := range rows {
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

func sameName(a, b string) bool {
	return strings.EqualFold(strings.TrimSpace(a), strings.TrimSpace(b))
}

// ---------- Stunden-Datei ----------
//
// Eine Zeile pro Kind und Stunde:
// Datum;Stunde;Beginn;Ende;Name;Abwesend;Plus;Minus;Bilanz;Lehrmeister;Anmerkung
// "Ende" ist leer, solange die Stunde noch läuft.

var csvHeader = []string{"Datum", "Stunde", "Beginn", "Ende", "Name", "Abwesend", "Plus", "Minus", "Bilanz", "Lehrmeister", "Anmerkung"}

type Record struct {
	Date, Start, End string
	No               int
	Name             string
	Absent           bool
	PM               bool // Plus/Minus bekannt (false bei Daten aus Version 1)
	Plus, Minus      int
	Score            int
	Value            int // Lehrmeister −3 … +3
	Note             string
}

type LessonKey struct {
	Date string
	No   int
}

func (r Record) Key() LessonKey { return LessonKey{r.Date, r.No} }

func atoi(s string) int { v, _ := strconv.Atoi(strings.TrimSpace(s)); return v }

// readRecords liest die Stunden-Datei. Eine Datei im alten Format (Version 1: eine Zeile pro Tag,
// eine Spalte pro Kind) wird im Speicher umgewandelt; old meldet das.
func readRecords(path string) (recs []Record, old bool, err error) {
	text, err := readText(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, false, nil
		}
		return nil, false, err
	}
	rows := parseCSV(text)
	if len(rows) == 0 {
		return nil, false, nil
	}
	head := rows[0]
	col := map[string]int{}
	for i, h := range head {
		col[strings.ToLower(strings.TrimSpace(h))] = i
	}
	get := func(rw []string, name string) string {
		if i, ok := col[name]; ok && i < len(rw) {
			return strings.TrimSpace(rw[i])
		}
		return ""
	}
	if _, ok := col["stunde"]; !ok {
		if _, isV1 := col["datum"]; isV1 && len(head) > 0 && strings.EqualFold(strings.TrimSpace(head[0]), "Datum") {
			return convertV1(rows), true, nil
		}
		return nil, false, errors.New("unbekanntes Dateiformat")
	}
	for _, rw := range rows[1:] {
		r := Record{
			Date:  get(rw, "datum"),
			No:    atoi(get(rw, "stunde")),
			Start: get(rw, "beginn"),
			End:   get(rw, "ende"),
			Name:  get(rw, "name"),
			Note:  get(rw, "anmerkung"),
			Score: atoi(get(rw, "bilanz")),
			Value: atoi(get(rw, "lehrmeister")),
		}
		if r.Date == "" || r.Name == "" {
			continue
		}
		r.Absent = get(rw, "abwesend") != ""
		p, m := get(rw, "plus"), get(rw, "minus")
		if p != "" || m != "" {
			r.PM, r.Plus, r.Minus = true, atoi(p), atoi(m)
		}
		recs = append(recs, r)
	}
	return recs, false, nil
}

// convertV1 übernimmt die Tagesbilanzen aus Version 1 als je eine beendete Stunde.
func convertV1(rows [][]string) []Record {
	var recs []Record
	head := rows[0]
	for _, rw := range rows[1:] {
		if len(rw) == 0 || strings.TrimSpace(rw[0]) == "" {
			continue
		}
		for c := 1; c < len(rw) && c < len(head); c++ {
			v := strings.TrimSpace(rw[c])
			if v == "" {
				continue
			}
			n, err := strconv.Atoi(v)
			if err != nil {
				continue
			}
			recs = append(recs, Record{
				Date: strings.TrimSpace(rw[0]), No: 1, End: "-",
				Name: strings.TrimSpace(head[c]), Score: n, Value: Clamp3(n), Note: "aus Version 1",
			})
		}
	}
	sortRecords(recs)
	return recs
}

func writeRecords(path string, recs []Record) error {
	rows := [][]string{csvHeader}
	for _, r := range recs {
		abs, plus, minus, val := "", "", "", strconv.Itoa(r.Value)
		if r.Absent {
			abs, val = "ja", ""
		}
		if r.PM {
			plus, minus = strconv.Itoa(r.Plus), strconv.Itoa(r.Minus)
		}
		rows = append(rows, []string{r.Date, strconv.Itoa(r.No), r.Start, r.End, r.Name, abs, plus, minus,
			strconv.Itoa(r.Score), val, r.Note})
	}
	return writeCSV(path, rows)
}

// backupV1 sichert eine Datei im alten Format, bevor sie überschrieben wird.
func backupV1(path string) (string, error) {
	base := strings.TrimSuffix(path, ".csv") + "_Version1"
	backup := base + ".csv"
	for i := 2; ; i++ {
		if _, err := os.Stat(backup); errors.Is(err, os.ErrNotExist) {
			break
		}
		backup = base + "_" + strconv.Itoa(i) + ".csv"
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return backup, os.WriteFile(backup, b, 0644)
}

// Migrate wandelt eine Datei aus Version 1 um (mit Sicherungskopie). Gibt den Namen der Sicherung zurück.
func Migrate(path string) (backup string, err error) {
	recs, old, err := readRecords(path)
	if err != nil || !old {
		return "", err
	}
	if backup, err = backupV1(path); err != nil {
		return "", err
	}
	return backup, writeRecords(path, recs)
}

// dateKey macht aus "19.11.2026" "20261119"; unbekannte Formate bleiben an ihrer Stelle (stabil).
func dateKey(s string) (string, bool) {
	p := strings.Split(strings.TrimSpace(s), ".")
	if len(p) != 3 {
		return "", false
	}
	for _, x := range p {
		if x == "" {
			return "", false
		}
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

func keyLess(a, b LessonKey) bool {
	ka, okA := dateKey(a.Date)
	kb, okB := dateKey(b.Date)
	if okA && okB && ka != kb {
		return ka < kb
	}
	if (okA && okB) || a.Date == b.Date {
		return a.No < b.No
	}
	return false
}

func sortRecords(recs []Record) {
	sort.SliceStable(recs, func(i, j int) bool { return keyLess(recs[i].Key(), recs[j].Key()) })
}

// Lessons liefert alle Stunden der Datei in zeitlicher Reihenfolge.
func Lessons(recs []Record) []LessonKey {
	seen := map[LessonKey]bool{}
	var keys []LessonKey
	for _, r := range recs {
		if !seen[r.Key()] {
			seen[r.Key()] = true
			keys = append(keys, r.Key())
		}
	}
	sort.SliceStable(keys, func(i, j int) bool { return keyLess(keys[i], keys[j]) })
	return keys
}

// LessonRecords liefert die Zeilen einer Stunde.
func LessonRecords(recs []Record, k LessonKey) []Record {
	var out []Record
	for _, r := range recs {
		if r.Key() == k {
			out = append(out, r)
		}
	}
	return out
}

// StudentRecords macht aus dem Stand der laufenden Stunde CSV-Zeilen.
func StudentRecords(k LessonKey, start, end string, students []Student) []Record {
	out := make([]Record, 0, len(students))
	for _, s := range students {
		out = append(out, Record{
			Date: k.Date, No: k.No, Start: start, End: end, Name: s.Name, Absent: s.Absent,
			PM: true, Plus: s.Plus, Minus: s.Minus, Score: s.Score(), Value: Clamp3(s.Score()),
			Note: NoteFor(s.Plus, s.Minus),
		})
	}
	return out
}

// ReplaceLesson ersetzt alle Zeilen einer Stunde durch neue.
func ReplaceLesson(recs []Record, k LessonKey, repl []Record) []Record {
	out := make([]Record, 0, len(recs)+len(repl))
	for _, r := range recs {
		if r.Key() != k {
			out = append(out, r)
		}
	}
	out = append(out, repl...)
	sortRecords(out)
	return out
}

// OpenLesson sucht die Stunde für heute: Ist die letzte Stunde von heute noch nicht beendet,
// wird sie fortgesetzt (Werte werden in students geladen). Sonst beginnt eine neue Stunde.
func OpenLesson(path, date string, students []Student) (k LessonKey, start string, resumed bool, err error) {
	recs, _, err := readRecords(path)
	if err != nil {
		return LessonKey{date, 1}, "", false, err
	}
	maxNo, open := 0, false
	for _, r := range recs {
		if r.Date != date {
			continue
		}
		if r.No > maxNo {
			maxNo, open, start = r.No, false, ""
		}
		if r.No == maxNo && r.End == "" {
			open, start = true, r.Start
		}
	}
	if !open {
		return LessonKey{date, maxNo + 1}, "", false, nil
	}
	k = LessonKey{date, maxNo}
	for _, r := range LessonRecords(recs, k) {
		for i := range students {
			if sameName(students[i].Name, r.Name) {
				students[i].Plus, students[i].Minus, students[i].Absent = r.Plus, r.Minus, r.Absent
			}
		}
	}
	return k, start, true, nil
}

// SaveLesson schreibt die Zeilen einer Stunde; alle anderen Stunden bleiben unverändert.
func SaveLesson(path string, k LessonKey, start, end string, students []Student) error {
	recs, old, err := readRecords(path)
	if err != nil {
		return err
	}
	if old {
		if _, err := backupV1(path); err != nil {
			return err
		}
	}
	return writeRecords(path, ReplaceLesson(recs, k, StudentRecords(k, start, end, students)))
}

// MinEntries: Stunden mit weniger Plus-/Minuspunkten werden beim Beenden nicht gespeichert.
const MinEntries = 5

// Entries zählt alle Plus- und Minuspunkte der Stunde (Abwesenheiten zählen nicht).
func Entries(students []Student) int {
	n := 0
	for _, s := range students {
		n += s.Plus + s.Minus
	}
	return n
}

// RemoveLesson löscht alle Zeilen einer Stunde aus der Datei.
func RemoveLesson(path string, k LessonKey) error {
	recs, old, err := readRecords(path)
	if err != nil || len(LessonRecords(recs, k)) == 0 {
		return err
	}
	if old {
		if _, err := backupV1(path); err != nil {
			return err
		}
	}
	return writeRecords(path, ReplaceLesson(recs, k, nil))
}

// sortKey für die alphabetische Anzeige (Umlaute wie Grundbuchstaben).
var umlautRepl = strings.NewReplacer("ä", "a", "ö", "o", "ü", "u", "ß", "ss", "é", "e", "è", "e")

func sortKey(s string) string { return umlautRepl.Replace(strings.ToLower(s)) }

// DisplayOrder liefert die Anzeigereihenfolge: wie in der Datei oder alphabetisch nach angezeigtem Namen.
func DisplayOrder(students []Student, alpha bool) []int {
	order := make([]int, len(students))
	for i := range order {
		order[i] = i
	}
	if alpha {
		sort.SliceStable(order, func(x, y int) bool {
			a, b := students[order[x]], students[order[y]]
			if ka, kb := sortKey(a.Short), sortKey(b.Short); ka != kb {
				return ka < kb
			}
			return sortKey(a.Name) < sortKey(b.Name)
		})
	}
	return order
}

// PickWeights: Gewicht für die bevorzugte Zufallsauswahl. Wer in dieser Stunde noch keine Einträge hat
// und noch nicht gezogen wurde, hat Gewicht 1; mit jedem Eintrag/Zug sinkt es stark (1/(1+n)²).
func PickWeight(entries int) float64 {
	return 1 / float64((1+entries)*(1+entries))
}

// ---------- Übersicht ----------

type Summary struct {
	Name               string
	Lessons, Absent    int // anwesend / abwesend
	Plus, Minus, Score int
}

// Avg ist die durchschnittliche Bilanz pro anwesender Stunde ("" ohne Stunden).
func (s Summary) Avg() string {
	if s.Lessons == 0 {
		return ""
	}
	return strings.Replace(fmt.Sprintf("%.1f", float64(s.Score)/float64(s.Lessons)), ".", ",", 1)
}

// Summarize zählt pro Kind über alle Stunden. Reihenfolge: names, danach weitere Namen aus der Datei.
func Summarize(recs []Record, names []string) []Summary {
	var out []Summary
	idx := map[string]int{}
	add := func(n string) int {
		k := strings.ToLower(strings.TrimSpace(n))
		if i, ok := idx[k]; ok {
			return i
		}
		idx[k] = len(out)
		out = append(out, Summary{Name: n})
		return len(out) - 1
	}
	for _, n := range names {
		add(n)
	}
	for _, r := range recs {
		s := &out[add(r.Name)]
		if r.Absent {
			s.Absent++
			continue
		}
		s.Lessons++
		s.Plus += r.Plus
		s.Minus += r.Minus
		s.Score += r.Score
	}
	return out
}

// WriteOverview speichert die Übersicht als eigene CSV-Datei.
func WriteOverview(path string, sums []Summary) error {
	rows := [][]string{{"Name", "Stunden anwesend", "Abwesend", "Plus", "Minus", "Bilanz", "Bilanz pro Stunde"}}
	for _, s := range sums {
		rows = append(rows, []string{s.Name, strconv.Itoa(s.Lessons), strconv.Itoa(s.Absent),
			strconv.Itoa(s.Plus), strconv.Itoa(s.Minus), strconv.Itoa(s.Score), s.Avg()})
	}
	return writeCSV(path, rows)
}
