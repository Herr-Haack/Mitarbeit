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

func TestCP1252(t *testing.T) {
	if decodeText([]byte{'J', 0xFC, 'r', 'g', 'e', 'n'}) != "Jürgen" {
		t.Fatal("cp1252")
	}
}

func TestCSV(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "k.csv")
	st := ParseClass("Anna Ährlich\nBen Bauer")
	st[0].Score = 3
	st[1].Score = -1
	if err := SaveToday(p, "19.11.2026", st); err != nil {
		t.Fatal(err)
	}
	st[0].Score = 4
	if err := SaveToday(p, "19.11.2026", st); err != nil {
		t.Fatal(err)
	}
	st2 := ParseClass("Anna Ährlich\nBen Bauer\nCem Can")
	st2[2].Score = 2
	if err := SaveToday(p, "20.11.2026", st2); err != nil {
		t.Fatal(err)
	}
	if err := SaveToday(p, "18.11.2026", st2); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(p)
	s := string(b)
	t.Log("\n" + s)
	want := "\xEF\xBB\xBFDatum;Anna Ährlich;Ben Bauer;Cem Can\r\n18.11.2026;0;0;2\r\n19.11.2026;4;-1;\r\n20.11.2026;0;0;2\r\n"
	if s != want {
		t.Fatalf("got %q", s)
	}
	chk := ParseClass("Ben Bauer\nAnna Ährlich")
	ok, err := LoadToday(p, "19.11.2026", chk)
	if !ok || err != nil || chk[0].Score != -1 || chk[1].Score != 4 {
		t.Fatal(chk, err)
	}
	// Excel speichert als ANSI ohne BOM -> muss trotzdem lesbar sein
	ansi := strings.ReplaceAll(strings.TrimPrefix(s, "\xEF\xBB\xBF"), "Ä", "\xC4")
	os.WriteFile(p, []byte(ansi), 0644)
	chk[1].Score = 0
	LoadToday(p, "19.11.2026", chk)
	if chk[1].Score != 4 {
		t.Fatal("ansi")
	}
}
