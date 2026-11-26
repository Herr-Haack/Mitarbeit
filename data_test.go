package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestShorts(t *testing.T) {
	l := ParseClass("\xEF\xBB\xBFMax Mustermann\nMax Müller\nMaximilian Schröder\n\n# Kommentar\nLea Schmidt; LeS\nMüller, Jonas\nMax Mustermann\n")
	got := []string{}
	for _, s := range l {
		got = append(got, s.Name+"="+s.Short)
	}
	t.Log(got)
	if len(l) != 5 {
		t.Fatalf("len %d", len(l))
	}
	if l[0].Short == l[1].Short || l[3].Short != "LeS" || l[4].Short != "Jonas" {
		t.Fatal(got)
	}
}

func TestMarks(t *testing.T) {
	txt := "# Kommentar!\r\nAnna Beispiel\r\n!!Ben Muster\r\nClara Test; Cla!\r\n !David Probe \r\n"
	st := ParseClass(txt)
	if len(st) != 4 || st[1].Name != "Ben Muster" || st[2].Short != "Cla" || st[3].Name != "David Probe" {
		t.Fatal(st)
	}
	// "!" vor "!!", bei Gleichstand Reihenfolge der Datei
	n, ok := NextMarked(txt, nil)
	if !ok || n != "Clara Test" {
		t.Fatal(n)
	}
	// abwesende überspringen
	n, _ = NextMarked(txt, func(s string) bool { return s == "Clara Test" })
	if n != "David Probe" {
		t.Fatal(n)
	}
	txt, ok = RemoveMark(txt, "Clara Test")
	if !ok || txt != "# Kommentar!\r\nAnna Beispiel\r\n!!Ben Muster\r\nClara Test; Cla\r\n !David Probe \r\n" {
		t.Fatalf("%q", txt)
	}
	txt, _ = RemoveMark(txt, "David Probe")
	n, _ = NextMarked(txt, nil)
	if n != "Ben Muster" {
		t.Fatal(n)
	}
	txt, _ = RemoveMark(txt, "Ben Muster")
	if _, ok := NextMarked(txt, nil); ok || !strings.Contains(txt, "\r\nBen Muster\r\nClara") {
		t.Fatalf("%q", txt)
	}
}

func TestDiscardShortLesson(t *testing.T) {
	p := filepath.Join(t.TempDir(), "k.csv")
	st := ParseClass("Anna\nBen")
	st[0].Plus, st[1].Minus = 5, 1
	SaveLesson(p, LessonKey{"18.11.2026", 1}, "08:00", "08:45", st)
	st[0].Plus, st[1].Minus, st[1].Absent = 3, 1, true
	SaveLesson(p, LessonKey{"19.11.2026", 1}, "08:00", "", st) // läuft noch
	if Entries(st) != 4 || Entries(st) >= MinEntries {
		t.Fatal(Entries(st))
	}
	if err := RemoveLesson(p, LessonKey{"19.11.2026", 1}); err != nil {
		t.Fatal(err)
	}
	recs, _, _ := readRecords(p)
	if keys := Lessons(recs); len(keys) != 1 || keys[0].Date != "18.11.2026" {
		t.Fatal(keys)
	}
	// nicht vorhandene Stunde / Datei: kein Fehler
	if err := RemoveLesson(filepath.Join(t.TempDir(), "x.csv"), LessonKey{"1.1.2026", 1}); err != nil {
		t.Fatal(err)
	}
}

func TestOrderAndWeights(t *testing.T) {
	st := ParseClass("Zoe Zimmer\nÖzil Orhan\nAnna Beispiel\nOle Olsen")
	got := []string{}
	for _, i := range DisplayOrder(st, true) {
		got = append(got, st[i].Short)
	}
	if strings.Join(got, ",") != "Anna,Ole,Özil,Zoe" {
		t.Fatal(got)
	}
	if o := DisplayOrder(st, false); o[0] != 0 || o[3] != 3 {
		t.Fatal(o)
	}
	if PickWeight(0) != 1 || PickWeight(1) != 0.25 || PickWeight(3) >= PickWeight(2) {
		t.Fatal("Gewichte")
	}
}

func TestBell(t *testing.T) {
	w := BellWAV()
	if string(w[0:4]) != "RIFF" || string(w[8:16]) != "WAVEfmt " || len(w) != 44+2*5*44100 {
		t.Fatal(len(w))
	}
}

func TestCP1252(t *testing.T) {
	if decodeText([]byte{'J', 0xFC, 'r', 'g', 'e', 'n'}) != "Jürgen" {
		t.Fatal("cp1252")
	}
}

func TestClampNote(t *testing.T) {
	if Clamp3(5) != 3 || Clamp3(-7) != -3 || Clamp3(2) != 2 {
		t.Fatal("clamp")
	}
	if NoteFor(4, 1) != "+4 / −1" || NoteFor(0, 0) != "" {
		t.Fatal(NoteFor(4, 1))
	}
}

func TestLessons(t *testing.T) {
	p := filepath.Join(t.TempDir(), "k.csv")
	day := "19.11.2026"

	st := ParseClass("Anna Ährlich\nBen Bauer\nCem Can")
	k, start, resumed, err := OpenLesson(p, day, st)
	if err != nil || resumed || k.No != 1 || start != "" {
		t.Fatal(k, resumed, err)
	}
	st[0].Plus, st[0].Minus = 5, 1
	st[1].Minus = 2
	st[2].Absent = true
	if err := SaveLesson(p, k, "08:00", "", st); err != nil {
		t.Fatal(err)
	}

	// Programm neu gestartet, Stunde nicht beendet -> fortsetzen
	st2 := ParseClass("Ben Bauer\nAnna Ährlich\nCem Can")
	k2, start2, resumed, _ := OpenLesson(p, day, st2)
	if !resumed || k2 != k || start2 != "08:00" || st2[1].Plus != 5 || st2[0].Minus != 2 || !st2[2].Absent {
		t.Fatal(k2, resumed, st2)
	}

	// beenden -> nächster Start ist Stunde 2
	if err := SaveLesson(p, k2, start2, "08:45", st2); err != nil {
		t.Fatal(err)
	}
	st3 := ParseClass("Anna Ährlich\nBen Bauer\nCem Can")
	k3, _, resumed, _ := OpenLesson(p, day, st3)
	if resumed || k3.No != 2 || st3[0].Plus != 0 {
		t.Fatal(k3, resumed)
	}
	st3[2].Plus = 1
	SaveLesson(p, k3, "10:00", "10:45", st3)
	// frühere Stunde wird davor einsortiert
	SaveLesson(p, LessonKey{"18.11.2026", 1}, "09:00", "09:45", st3)

	b, _ := os.ReadFile(p)
	s := string(b)
	t.Log("\n" + s)
	if !strings.HasPrefix(s, "\xEF\xBB\xBFDatum;Stunde;Beginn;Ende;Name;Abwesend;Plus;Minus;Bilanz;Lehrmeister;Anmerkung\r\n18.11.2026;1;") {
		t.Fatal("Kopf/Sortierung")
	}
	if !strings.Contains(s, "19.11.2026;1;08:00;08:45;Anna Ährlich;;5;1;4;3;+5 / −1\r\n") {
		t.Fatal("Zeile Anna")
	}
	if !strings.Contains(s, "19.11.2026;1;08:00;08:45;Cem Can;ja;0;0;0;;\r\n") {
		t.Fatal("Zeile Cem abwesend")
	}

	recs, old, err := readRecords(p)
	if err != nil || old {
		t.Fatal(err)
	}
	keys := Lessons(recs)
	if len(keys) != 3 || keys[0].Date != "18.11.2026" || keys[2].No != 2 {
		t.Fatal(keys)
	}
	sum := Summarize(recs, []string{"Anna Ährlich", "Ben Bauer", "Cem Can"})
	// Anna: 3 Stunden anwesend, nur Stunde 1 mit +5/−1
	if sum[0].Lessons != 3 || sum[0].Plus != 5 || sum[0].Score != 4 || sum[0].Avg() != "1,3" {
		t.Fatal(sum[0])
	}
	if sum[2].Absent != 1 || sum[2].Lessons != 2 || sum[2].Plus != 2 {
		t.Fatal(sum[2])
	}

	// Excel speichert als ANSI ohne BOM -> muss trotzdem lesbar sein
	ansi := strings.ReplaceAll(strings.TrimPrefix(s, "\xEF\xBB\xBF"), "Ä", "\xC4")
	ansi = strings.ReplaceAll(ansi, "−", "-")
	os.WriteFile(p, []byte(ansi), 0644)
	recs, _, _ = readRecords(p)
	if recs[0].Name != "Anna Ährlich" {
		t.Fatal("ansi", recs[0].Name)
	}
}

func TestMigrateV1(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "Mitarbeit_7b.csv")
	v1 := "\xEF\xBB\xBFDatum;Anna Ährlich;Ben Bauer\r\n18.11.2026;5;-1\r\n19.11.2026;2;\r\n"
	os.WriteFile(p, []byte(v1), 0644)

	backup, err := Migrate(p)
	if err != nil || filepath.Base(backup) != "Mitarbeit_7b_Version1.csv" {
		t.Fatal(backup, err)
	}
	if b, _ := os.ReadFile(backup); string(b) != v1 {
		t.Fatal("Sicherung")
	}
	recs, old, err := readRecords(p)
	if err != nil || old || len(recs) != 3 {
		t.Fatal(recs, old, err)
	}
	if recs[0].Value != 3 || recs[0].Score != 5 || recs[0].PM || recs[0].Note != "aus Version 1" {
		t.Fatal(recs[0])
	}
	// alte Tage gelten als beendet: heute (19.11.) beginnt Stunde 2
	st := ParseClass("Anna Ährlich\nBen Bauer")
	k, _, resumed, _ := OpenLesson(p, "19.11.2026", st)
	if resumed || k.No != 2 {
		t.Fatal(k, resumed)
	}
	// zweites Migrate tut nichts
	if b, err := Migrate(p); b != "" || err != nil {
		t.Fatal(b, err)
	}
}
