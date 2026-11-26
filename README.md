# Mitarbeit

Kleines Windows-Programm, um im Unterricht Plus- und Minuspunkte für die Mitarbeit einzutragen. Es zeigt die Kinder einer Klasse als schmale Leiste am Bildschirmrand (immer im Vordergrund) und speichert pro Tag die Bilanz in einer CSV-Datei, die sich direkt in Excel öffnen lässt.

**Download:** Die fertige `Mitarbeit.exe` gibt es unter [Releases](../../releases). Keine Installation nötig.

## Einrichten

1. `Mitarbeit.exe` in einen eigenen Ordner legen, z. B. auf dem Desktop oder einem USB-Stick.
2. Daneben einen Ordner `Klassen` anlegen (passiert beim ersten Start automatisch) und pro Klasse eine Textdatei, z. B. `7b.txt`. Eine Zeile pro Kind:

   ```
   Max Mustermann
   Mustermann, Max          (geht auch)
   Max Mustermann; MaxM     (eigenes Kürzel nach Semikolon)
   # Zeilen mit # werden ignoriert
   ```

   Angezeigt wird der Vorname, bei gleichen Vornamen automatisch „Max Mu.“ usw.

## In der Stunde

- `Mitarbeit.exe` starten und die Klasse antippen.
- Linke Seite eines Feldes **−** = Minuspunkt, rechte Seite **+** = Pluspunkt, Rechtsklick = Minuspunkt.
- Maus über einem Feld zeigt den vollen Namen in der Statuszeile.
- Das Fenster nimmt dem Tafelprogramm nicht den Fokus weg. An der dunklen Titelleiste lässt es sich verschieben.
- Knöpfe oben rechts: **≡** Klasse wechseln · **A** Größe (100–200 %) · **↔** linker/rechter Rand · **–** einklappen · **×** beenden.
- Direktstart einer Klasse per Verknüpfung: `Mitarbeit.exe 7b`

## Auswertung

- Ordner `Auswertung`, Datei `Mitarbeit_<Klasse>.csv` (Trennzeichen `;`, UTF-8, für deutsches Excel).
- Eine Zeile pro Tag, eine Spalte pro Kind, Inhalt = Bilanz aus Plus- und Minuspunkten.
- Jeder Klick wird sofort gespeichert. Zwei Stunden am selben Tag werden in derselben Zeile weitergezählt; neue Kinder bekommen eine neue Spalte.
- Solange die CSV in Excel geöffnet ist, kann nicht gespeichert werden (rote Meldung); das Programm versucht es alle 3 Sekunden erneut.

## Windows-Warnung beim ersten Start

Die Exe ist nicht signiert. Vor dem Entpacken bzw. Starten: Rechtsklick auf die heruntergeladene Datei → **Eigenschaften** → Haken bei **Zulassen** → OK. Alternativ in der Warnung „Weitere Informationen“ → „Trotzdem ausführen“.

## Selbst bauen

Mit [Go](https://go.dev) (läuft auch unter Linux/macOS als Cross-Compile):

```bash
GOOS=windows GOARCH=amd64 go build -ldflags "-H windowsgui -s -w" -o Mitarbeit.exe .
```

Unter Windows in PowerShell vorher `$env:GOOS="windows"` setzen oder einfach `go build -ldflags "-H windowsgui -s -w" -o Mitarbeit.exe .` ausführen.

Tests der Speicherlogik: `go test ./...`

## Aufbau

- `data.go` – Klassenlisten lesen (UTF-8/ANSI), Kürzel bilden, CSV lesen/schreiben
- `gui_windows.go` – Fenster mit der reinen Win32-API, keine externen Abhängigkeiten
- `main_other.go` – Platzhalter für Nicht-Windows-Systeme (für Tests)
