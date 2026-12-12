# Harvester GOG Deutsch 1.2.0 – Quellcode und Ressourcen

U019c basiert auf U019b und dem veröffentlichten GOG-v1.1.1-Programmstand mit den
freigegebenen G038b-Korrekturen für C044 und OVERNITE. Alle übrigen
Übersetzungsressourcen sind byteidentisch. Die beiden Videos wurden vom
Projektinhaber in GOG erfolgreich getestet.

## Inhalt und Nachbau

- `source/`: Installer, Dialog-/Delta-Patcher, Python-Laufzeit und Tests, C#-Quelltext.
- `renderer_source/`: Go-Quellen des mitgelieferten SHA-256-geprüften Rendering-Helfers.
- `source/payload/`: 329 Dateien, darunter 128 SRT-Dateien, 132 Masken,
  66 Renderpläne, zwei XML-Manifeste und der eigene Windows-Renderer.
  Die historischen 10px-Referenzen bleiben im Quellcode; die Spieler-EXE
  bündelt ausschließlich die 66 aktiven Masken, 62 aktiven SRT und vier gemeinsamen Endings.
  Erwartetes Spieler-Payload-Inventar: 202 Dateien inklusive neu kompiliertem C#-Patcher.
- `resources/delta/`: geprüfte Delta-ZIP, 35 Varianten für 33 Zielressourcen
  und 85 CD-Ressourcenzuweisungen.
- `build/`: bisheriger Windows-Bauablauf und SHA-256-Dateisperren.

Zum lokalen Nachbau dieses gesamten Verzeichnisses auf Windows (Python 3.13
64 Bit mit `py`-Launcher und .NET Framework 4.x C#-Compiler) das vorhandene
`build/Harvester_aus_Quellcode_bauen.cmd` starten. Ein neuer, ausschließlich
diesem Quellstand gewidmeter Entpackordner ist erforderlich. Die Go-Hilfs-EXE
wird unverändert mitgeliefert; ihr Quellcode liegt daneben. Sie kann separat
aus `renderer_source/bridge.go` und `renderer_source/render.go` mittels
`go build -o Harvester_K010_Renderer_G033.exe bridge.go render.go` nachgebaut
werden; ein byteidentischer Neubau ist nicht garantiert. Die gesperrte
mitgelieferte EXE bleibt daher Bestandteil des geprüften Bauprozesses.

Die lokale Bauroutine kompiliert den C#-Patcher erneut und setzt dessen tatsächlichen
SHA-256 im Staging. Der erneute Setup-Build ist funktional vorgesehen, nicht
als byteidentisch mit der veröffentlichten EXE garantiert. Ausgabeverzeichnis:
`GOG_v1.2.0_build_output/`. Die Abhängigkeiten stehen in `source/requirements-build.txt`.
Kein Originalspiel für den Bau, nur für die spätere Installation erforderlich.

## Zuordnung zur geprüften EXE

- Ausgangscommit: `f4dc49bda935ff1763679a4bcaf67b20803d8228`
- SHA-256 des lokal getesteten G033b1-Referenzsetups (nicht der neue CI-Build):
  `598c5c8bcb76cfe1151f9d7d7de360bea8610538c5a7e3f95c6b675e30ad9117`
- SHA-256 des im lokal geprüften Referenzsetup eingebetteten C#-Patchers:
  `dc803d55eaf469c09bbb8a19be2a81064a3e7c3ed757d513a3b207ccff06c241`
- SHA-256 der eingebetteten Delta-ZIP:
  `b1d71b3ee63fd88e1919400b4579fccac8d1ac90bfc232f1e1ad9e713dd6d011`

Die Entwicklungskandidaten U019c/U019d ändern ausschließlich Installerpfade,
Prüfzustände, Oberfläche und Laufzeitpaket. In der Spieleroberfläche steht nur
1.2.0; Bestätigung per Ja/Nein, Fortschrittsanzeige anhand geprüfter Filme/CDs.
Der zusätzliche Berichtsexport ist standardmäßig deaktiviert. Lokale XML-/JSON-
Prüfnachweise im Spielordner bleiben erhalten.
Regeln, Delta, native Renderer, historische Videomanifeste und aktive
Untertitel-/Masken-/Renderplan-Referenzen bleiben unverändert.
Python bleibt in der selbstständigen Setup-EXE eingebettet.
Zwei Starter nutzen weiterhin denselben cloud_saves-Ordner.
Der separate Workflow `.github/workflows/test-gog-u019a.yml` baut und prüft
den aktuellen Teststand U027 ohne Veröffentlichung. Erst die CI und ein gesonderter
Windows-/Ingame-Test erlauben eine praktische Freigabe.

U026 ergänzt nach der unveränderten Core-/Videoprüfung die freigegebenen
Menü- und Schriftkorrekturen. Der Abschluss schreibt nur die neu erzeugte
Spielkopie, prüft die unbeteiligten Ressourcen und behält bis zum Erfolg
Transaktionssicherungen. Ein harter Abbruch während der Übernahme wird nicht
automatisch fortgesetzt. Die CI prüft synthetische Daten; der neue
Gesamtinstaller U026 wurde am 12.12.2026 vom Nutzer praktisch geprüft, inklusive
Staging auf GOG 1.1.1. U027 ändert ausschließlich das Ausgabe-Encoding des
Python-Wrappers und des nativen Patchers sowie dessen Diagnose-Selbsttest.
Die CI prüft die tatsächlichen umgeleiteten stdout-/stderr-Bytes beider
Windows-EXEs; keine Änderungen an Spielpatches, Daten oder Prüflogik.

## Historische Kennzeichen und Rechte

Die gepinnten XML-/Delta-Daten tragen
historische interne Kennzeichen (u. a. `internal_rc`, `release_ready=false`,
`private_only=true`, `legal_clearance=false`). Das Laufzeitprogramm erwartet
diese unveränderten Daten. Die Kennzeichen wurden bewusst nicht umgeschrieben;
die technische Freigabe durch den Projektinhaber ist hiervon zu unterscheiden.
Sie bedeuten keine Rechtefreigabe. Keine Original-CDs, Original-HARVEST.EXE,
vollständigen Spielinstallationen oder Spielstände enthalten.
Das Projekt ist inoffiziell und nichtkommerziell; eine allgemeine freie
Softwarelizenz oder Rechtefreigabe ist nicht erklärt.

Die früheren Releases bleiben unverändert erhalten. Der veröffentlichte ScummVM-Konverter v1.1.2 bleibt unverändert. U027 ist ein interner Freigabekandidat, noch kein öffentlicher Release.

Siehe [Changelog](RELEASE_NOTES_v1.1.1.md).
