# Mitarbeit – Version 2

Kleines Windows-Programm, um im Unterricht Plus- und Minuspunkte für die Mitarbeit einzutragen. Es zeigt die Kinder einer Klasse als schmale Leiste am Bildschirmrand (immer im Vordergrund) und speichert **pro Unterrichtsstunde** Plus, Minus und Abwesenheit in einer CSV-Datei, die sich direkt in Excel öffnen lässt.

**Download:** Die fertige `Mitarbeit.exe` gibt es unter [Releases](../../releases). Keine Installation nötig.

Alle Daten bleiben auf dem eigenen Rechner. Es wird nichts ins Internet übertragen.

## Neu in Version 2

- **↺ Rückgängig:** nimmt den letzten Klick zurück (auch mehrfach).
- **Abwesend:** Feldmitte antippen → Kind ist ausgegraut, + und − sind gesperrt. Nochmal antippen → wieder da.
- **Plus und Minus getrennt:** Gespeichert wird pro Stunde, nicht mehr nur die Tagesbilanz.
- **⚄ Zufallsauswahl:** wählt ein anwesendes Kind aus (orange umrandet). Bis alle einmal dran waren, kommt niemand doppelt.
- **Menü ≡:** Stunde beenden · Übertrag für Lehrmeister · Übersicht · Klasse wechseln · Größe · Spalten · Fensterseite.
- **Übertrag für Lehrmeister:** pro Kind Wert −3 … +3 (Bilanz, bei ±3 abgeschnitten) und Anmerkung „+4 / −1“. Zeilen lassen sich beim Abtippen abhaken, mit ‹ › blättert man zu früheren Stunden.
- **Übersicht:** pro Kind anwesende Stunden, Abwesenheiten, Plus, Minus, Bilanz und Durchschnitt pro Stunde, auf Wunsch als Excel-Datei.
- **◷ Timer für Arbeitsphasen:** Digitaluhr mit farbigem Ring, der gegen den Uhrzeigersinn kleiner wird – grün, in der letzten Minute gelb, in den letzten 10 Sekunden rot. Am Ende ertönt ein sanftes Glockenläuten.
- **Getrennt einklappen:** **–** klappt die Namensliste ein, **◷** blendet den Timer ein/aus.
- **Reihenfolge:** wie in der Datei oder alphabetisch (Menü).
- **Zufall mit Vorrang für Stille (Menü, Haken):** Kinder ohne Beiträge in dieser Stunde werden deutlich häufiger gezogen.
- **Kurze Stunden verwerfen:** Wird eine Stunde mit weniger als 5 Einträgen (Plus + Minus) beendet, wird sie nicht gespeichert.
- **Größe und Spalten je Bildschirm:** 60–200 % und Spalten automatisch/1–6. Das Programm merkt sich die Einstellung pro Bildschirm (z. B. Laptop und Smartboard getrennt) und skaliert beim Verschieben auf einen anderen Bildschirm richtig.

## Einrichten

1. `Mitarbeit.exe` in einen eigenen Ordner legen, z. B. auf dem Desktop oder einem USB-Stick.
2. Daneben einen Ordner `Klassen` anlegen (passiert beim ersten Start automatisch) und pro Klasse eine Textdatei, z. B. `7b.txt`. Eine Zeile pro Kind:

   ```
   Max Mustermann
   Mustermann, Max          (geht auch)
   Max Mustermann; MaxM     (eigenes Kürzel nach Semikolon)
   # Zeilen mit # werden ignoriert
   ```

   Angezeigt wird der Vorname, bei gleichen Vornamen automatisch „Max Mu.“ usw. Tipp: Die Reihenfolge in der Datei ist auch die Reihenfolge im Übertrag – am besten so sortieren wie in Lehrmeister.

**Umstieg von Version 1:** Den Ordner `Klassen` und `Auswertung` neben die neue Exe kopieren. Beim ersten Öffnen einer Klasse wird die alte CSV automatisch umgewandelt, die alte Datei bleibt als `Mitarbeit_<Klasse>_Version1.csv` erhalten. Alte Tage erscheinen als je eine Stunde mit Bilanz (Plus/Minus waren damals nicht getrennt gespeichert).

### Zufallsauswahl vorher festlegen

In der Klassenliste ein `!` vor oder hinter den Namen setzen: `!Max Mustermann` oder `Max Mustermann!`.
Beim nächsten Klick auf **⚄** wird dieses Kind „zufällig“ gezogen – mit derselben Animation und Statuszeile wie sonst.

- `!` kommt zuerst dran, `!!` danach, `!!!` danach usw.; bei gleicher Anzahl gilt die Reihenfolge in der Datei.
- Nach dem Ziehen entfernt das Programm die Ausrufezeichen automatisch aus der Datei.
- Ist ein markiertes Kind abwesend, wird es übersprungen und behält seine Markierung.
- Die Datei wird bei jedem Ziehen neu gelesen – Markierungen können also auch während der Stunde gesetzt werden.

## In der Stunde

- `Mitarbeit.exe` starten und die Klasse antippen.
- Feld links **−** = Minuspunkt, rechts **+** = Pluspunkt, **Mitte** = abwesend, Rechtsklick = Minuspunkt.
- Maus über einem Feld zeigt den vollen Namen sowie Plus/Minus in der Statuszeile.
- Das Fenster nimmt dem Tafelprogramm nicht den Fokus weg. An der dunklen Titelleiste lässt es sich verschieben.
- Knöpfe oben rechts: **↺** rückgängig · **⚄** Zufall · **◷** Timer · **≡** Menü · **–** Namensliste einklappen · **×** beenden.
- Am Ende: **≡ → Stunde beenden**. Danach erscheint der Übertrag. Hat die Stunde weniger als 5 Einträge (Plus + Minus, Abwesenheiten zählen nicht), wird sie stattdessen ganz aus der CSV gelöscht – z. B. bei abgebrochener Dokumentation oder ausgefallener Stunde.

### Zufallsauswahl

- **Echter Zufall** (Standard): jedes anwesende Kind hat dieselbe Chance, nur nicht zweimal direkt hintereinander.
- **≡ → ☑ Zufall: wenig Beiträge bevorzugen:** Gewicht pro Kind = 1 / (1 + Beiträge)², Beiträge = Plus + Minus + Züge in dieser Stunde. Ohne Beitrag: Gewicht 1, mit einem: ¼, mit zwei: ⅑ … Die Statuszeile zeigt, wie viele noch ohne Beitrag sind.
- Mit `!` markierte Kinder (siehe oben) haben immer Vorrang.

### Timer

- **◷** in der Kopfzeile blendet den Timer über der Namensliste ein.
- **−1 / +1** stellt die Dauer in Minuten ein (1–99, wird gespeichert); bei laufendem Timer wird die Restzeit verlängert oder verkürzt.
- **▶** startet, **❚❚** hält an, **■** setzt zurück (und stoppt die Glocke).
- Der Timer läuft weiter, wenn er ausgeblendet oder die Namensliste eingeklappt ist; der ◷-Knopf zeigt dann die Ringfarbe.
- Am Timer-Hintergrund lässt sich das Fenster ebenfalls verschieben.
- Wird das Programm ohne „Stunde beenden“ geschlossen, fragt es nach. „Nein“ lässt die Stunde offen, sie wird beim nächsten Öffnen der Klasse am selben Tag fortgesetzt (z. B. Doppelstunde mit Pause).
- Direktstart einer Klasse per Verknüpfung: `Mitarbeit.exe 7b`

## Auswertung

- Ordner `Auswertung`, Datei `Mitarbeit_<Klasse>.csv` (Trennzeichen `;`, UTF-8, für deutsches Excel).
- Eine Zeile pro Kind und Stunde:
  `Datum;Stunde;Beginn;Ende;Name;Abwesend;Plus;Minus;Bilanz;Lehrmeister;Anmerkung`
- Jeder Klick wird sofort gespeichert. Solange die CSV in Excel geöffnet ist, kann nicht gespeichert werden (rote Meldung); das Programm versucht es alle 3 Sekunden erneut.
- Übersicht als Excel-Datei: `Übersicht_<Klasse>.csv` (wird bei jedem Öffnen neu erstellt).

## Einstellungen

`einstellungen.txt` neben der Exe, wird automatisch geschrieben:

```
seite=0                      (0 = rechts, 1 = links)
alphabetisch=0               (1 = alphabetisch sortieren)
zufall_bevorzugt=0           (1 = wenig Beiträge bevorzugen)
timer=300                    (Timerdauer in Sekunden)
groesse@\\.\DISPLAY1=4       (Stufe 0–9 = 60 … 200 %, je Bildschirm)
spalten@\\.\DISPLAY1=0       (0 = automatisch, 1–6)
```

Passt die gewünschte Spaltenzahl nicht in die Bildschirmhöhe, nimmt das Programm automatisch so viele Spalten wie nötig.

## Windows-Warnung beim ersten Start

Die Exe ist nicht signiert. Vor dem Entpacken bzw. Starten: Rechtsklick auf die heruntergeladene Datei → **Eigenschaften** → Haken bei **Zulassen** → OK. Alternativ in der Warnung „Weitere Informationen“ → „Trotzdem ausführen“.

## Selbst bauen

Mit [Go](https://go.dev) in PowerShell im Projektordner:

```powershell
go build -ldflags "-H windowsgui -s -w" -o Mitarbeit.exe .
```

Tests der Speicherlogik: `go test ./...`

## Aufbau

- `data.go` – Klassenlisten lesen (UTF-8/ANSI), Kürzel bilden, Stunden-CSV lesen/schreiben, Umwandlung aus Version 1, Übersicht
- `bell.go` – erzeugt das Glockenläuten (keine Sounddatei nötig)
- `gui_windows.go` – Fenster mit der reinen Win32-API (GDI+ für den Timer-Ring), keine externen Abhängigkeiten
- `main_other.go` – Platzhalter für Nicht-Windows-Systeme (für Tests)
