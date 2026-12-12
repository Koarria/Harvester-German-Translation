# Staging-Zusatzinstaller – Quellcode, Build und QA (intern U026)

Native Go-/Win32-GUI für Windows x64, Standardbibliothek und Windows-System-DLLs,
CGO_ENABLED=0. Keine Python-Laufzeit, keine Go-Laufzeitinstallation, kein Netzwerk.
Go 1.23.2 wurde für den Build verwendet. `Build_Windows_x64.cmd` baut die GUI-EXE
mit `-trimpath -buildvcs=false -ldflags="-s -w -H=windowsgui"`. Zweimaliger Build
im gleichen Umfeld ergab identische Bytes. Die GUI startet ohne Konsolenfenster.
CLI mit `--root ... --modes mit|ohne|alle --yes` bleibt für QA erhalten
(für sichtbare Konsolenausgabe eine separate lokale QA-Binärdatei ohne
`-H=windowsgui` bauen).

## Schutz

`U016_manifest.json` und `configs.json` sind exakt byteidentisch zu U018c.
Die bisherigen U016-Patchregeln bleiben unverändert. Zusätzlich werden die
freigegebenen Menü- und Schriftpatches aus MenuPatch.json angewandt.
Neue Startpfade sind zentral in `layouts` definiert, aus den unveränderten
Konfigurationen werden ausschließlich die erlaubten Pfad-/CONF-Tokens ersetzt.
Das Windows-Prozess-Guard nutzt direkt den Toolhelp-Snapshot, ohne tasklist-
Konsolenprozess. DOSBox Staging Portable bleibt manuell bereitzustellen. 0.83.1 ist der praktisch
geprüfte Stand, keine feste Versionsanforderung. Neuere Versionen sind nicht
garantiert kompatibel, werden aber nicht durch eine Versionssperre ausgeschlossen.
Die Fortschrittsanzeige zählt tatsächlich abgeschlossene Prüf-/CD-/Commitphasen,
keine geschätzte Renderzeit. GOG-Dateien und cloud_saves werden nicht geändert.

## Test

`go test -v -count=1 ./...`: synthetische ISO-/Patch-Fixtures, alte und neue
GOG-Strukturen, beide und jeweils einzelne Modi, U018c-Parität,
Fehler/Übernahme/Rückbau, Ordnererkennung, Fortschritt. `go vet ./...` auch
für Windows x64. Keine originalen Spielbytes werden für die Tests benötigt.
Unter Windows müssen auch für die synthetischen Tests alle DOSBox-Instanzen
geschlossen sein. Die Referenz-SHA der künstlichen Ausgabe stammt aus dem
unveränderten U018c-Build mit demselben `fixture_test.go` und dem
`U018c_Baseline_Test.go.txt` aus dem QA-Verzeichnis (für Reproduktion in den
U018c-Quellordner als baseline_test.go kopieren).

U018d: GUI, Installation mit Videountertiteln, Spielstart, Speichern/Laden,
Untertitel und Umlaute vom Nutzer bestätigt. U018e: neue GUI-Beschriftung,
neutraler Nachweisname und erweiterte Ordnersuche; 33 synthetische Tests
bestanden. Die echte Windows-Ausführung dieser neuen EXE ist noch offen.
Keine Antivirusfreigabe. Die QA-CLI ist kein Bestandteil des Spielerpakets.

Die Ordnersuche prüft die EXE-Umgebung und exakt benannte Spieleordner an
typischen Orten auf lokalen Festplatten. Kein rekursiver Scan, keine
Netzlaufwerke. Mehrdeutige Treffer erfordern manuelle Auswahl.
Der Spielordner wird weiterhin erst nach SHA-Prüfung akzeptiert.
StagingUpgrade/Pruefnachweis.json enthält ein neutrales Schema und verständliche
Modusnamen. Alte Upgrade-/Zwischenstände bleiben durch den Konfliktschutz gesperrt.

## U026 Integration

44 bestandene Testfälle einschließlich Untertests. Die synthetische Integrationsprüfung verwendet drei GOG-Ausgangsstände (alt/legacy, alt/flat, neu/flat) und beide Modi. Der U016-Ausgangsstand wird aus der neuen GOG-EXE durch die exakt geprüfte inverse Menüdifferenz im Speicher rekonstruiert. Die neue Staging-EXE ist für alle drei Fälle identisch. Die separate MNDE.INI wird im Ziel und in der Staging-CD1 erzeugt; GOG und cloud_saves bleiben unangetastet. Windows-Crossbuild und go vet bestanden. Tatsächlicher Start mit MNDE.INI und GUI-Abnahme noch offen.

## U027 – Anleitungsbereinigung

U026 wurde vom Nutzer mit GOG 1.2.0 und einer älteren deutschen GOG-1.1.1-Installation praktisch erfolgreich getestet (12.12.2026). U027 ändert nur die ZIP-Anleitung, den Hinweis bei fehlender DOSBox-Staging-EXE und die GUI-Anordnung. Alle Patchregeln und Konfigurationen bleiben exakt unverändert.

## U028 – Ordnername kopieren

U027: GOG-Installer und Staging-Anleitung vom Nutzer am 12.12.2026
praktisch bestätigt. U028 ergänzt ausschließlich ein schreibgeschütztes
Feld mit DOSBox-Staging und einen Kopierbutton (nativer WM_COPY-Befehl).
Die GUI erhält 36 logische Pixel zusätzliche Höhe; alle nachfolgenden
Steuerelemente werden gemeinsam verschoben. Keine Änderung der Patchlogik,
Startdateien, Spielstände oder Konfigurationen. Windows-Clipboard-Nachtest
steht noch aus.
