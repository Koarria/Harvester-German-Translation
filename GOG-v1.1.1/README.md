# Harvester GOG Deutsch v1.1.1 – Quellcode und Ressourcen

v1.1.1 basiert auf dem unveränderten GOG-v1.1.0-Programmstand und den
freigegebenen G038b-Korrekturen für C044 und OVERNITE. Alle übrigen
Übersetzungsressourcen sind byteidentisch. Die beiden Videos wurden vom
Projektinhaber in GOG erfolgreich getestet.

## Inhalt und Nachbau

- `source/`: Installer, Dialog-/Delta-Patcher, Python-Laufzeit und Tests, C#-Quelltext.
- `renderer_source/`: Go-Quellen des mitgelieferten SHA-256-geprüften Rendering-Helfers.
- `source/payload/`: 329 Dateien, darunter 128 SRT-Dateien, 132 Masken,
  66 Renderpläne, zwei XML-Manifeste und der eigene Windows-Renderer.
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
`GOG_v1.1.1_build_output/`. Die Abhängigkeiten stehen in `source/requirements-build.txt`.
Kein Originalspiel für den Bau, nur für die spätere Installation erforderlich.

## Zuordnung zur geprüften EXE

- Ausgangscommit: `f4dc49bda935ff1763679a4bcaf67b20803d8228`
- SHA-256 des lokal getesteten G033b1-Referenzsetups (nicht der neue CI-Build):
  `598c5c8bcb76cfe1151f9d7d7de360bea8610538c5a7e3f95c6b675e30ad9117`
- SHA-256 des im lokal geprüften Referenzsetup eingebetteten C#-Patchers:
  `dc803d55eaf469c09bbb8a19be2a81064a3e7c3ed757d513a3b207ccff06c241`
- SHA-256 der eingebetteten Delta-ZIP:
  `b1d71b3ee63fd88e1919400b4579fccac8d1ac90bfc232f1e1ad9e713dd6d011`

Delta-Codecs, C#- und Go-Quellen sowie die Laufzeitlogik bleiben gegenüber
v1.1.0 unverändert, abgesehen von den neuen Manifest-Prüfsummen und
Versionsanzeigen. Die neuen Videomasken und SRT-Dateien sind G038b.
Der GitHub-Actions-Workflow `.github/workflows/release-v111.yml` baut
beide Windows-EXEs, führt Regressionstests und eingebettete Ressourcenprüfungen
aus und erstellt die Release-Pakete. Der konkrete Buildcommit und SHA-256-Werte
stehen im Release-Buildnachweis. Ein separater Ingame-Test des neuen
Installers oder der ScummVM-Fassung wird nicht behauptet.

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

Die früheren Releases bleiben unverändert erhalten. Für ScummVM den passenden Konverter v1.1.1 mit GOG v1.1.1 verwenden.

Siehe [Changelog](RELEASE_NOTES_v1.1.1.md).
