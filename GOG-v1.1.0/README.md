# Harvester GOG Deutsch v1.1.0 – Quellcode und Ressourcen

Die GOG-Hauptversion beruht auf dem getesteten G033b1-Windows-Build. Technische
Neuinstallation und Ingame-Freigabe wurden in G034a bis G034c dokumentiert.
Der öffentliche Build wird in GitHub Actions unter Windows aus diesem
Quellstand erstellt; die getesteten Produktionsressourcen bleiben bytegleich.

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
`GOG_v1.1.0_build_output/`. Die Abhängigkeiten stehen in `source/requirements-build.txt`.
Kein Originalspiel für den Bau, nur für die spätere Installation erforderlich.

## Zuordnung zur geprüften EXE

- Ausgangscommit: `f4dc49bda935ff1763679a4bcaf67b20803d8228`
- SHA-256 des lokal getesteten G033b1-Referenzsetups (nicht der neue CI-Build):
  `598c5c8bcb76cfe1151f9d7d7de360bea8610538c5a7e3f95c6b675e30ad9117`
- SHA-256 des im lokal geprüften Referenzsetup eingebetteten C#-Patchers:
  `dc803d55eaf469c09bbb8a19be2a81064a3e7c3ed757d513a3b207ccff06c241`
- SHA-256 der eingebetteten Delta-ZIP:
  `b1d71b3ee63fd88e1919400b4579fccac8d1ac90bfc232f1e1ad9e713dd6d011`

Die Übersetzungsressourcen, Delta-Codecs, C#- und Go-Quellen sowie
Laufzeitlogik sind unverändert aus G033b1 übernommen. Nur der äußere und
innere Baupfad wurden für CI freigegeben, die GOG-only-Tests angepasst
und der Fenstertitel auf v1.1.0 gesetzt. Die native SHA-Sperre wird wie
beim Referenzbau in der Staging-Kopie durch den tatsächlichen Hash ersetzt.

Für die Quellcodeprüfung (z. B. Nexus Mods) ist der vollständige Git-Tag
[v1.1.0](https://github.com/Koarria/Harvester-German-Translation/tree/v1.1.0)
und das dort angehängte Source-ZIP maßgeblich. Der Build-Workflow
`.github/workflows/release-gog-v110.yml` baut genau diesen versionierten
Quellordner unter Windows mit Python 3.13. Er prüft alle Ressourcenlocks,
führt die Regressionstests und die eingefrorenen EXE-Preflights aus und
erzeugt die Spieler-ZIP. Die Release-Notizen enthalten den konkreten
Quellcommit, die Actions-Ausführung, die SHA-256-Werte und die verwendeten
Bauwerkzeuge. Der öffentliche CI-Build wird nicht als separat ingame-getestet
ausgegeben; die tatsächliche Installation wurde am G033b1-Referenzstand
mit identischen Übersetzungsressourcen getestet.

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

Die bisherige GOG-v1.0.0-/ScummVM-v1.0.1-Veröffentlichung bleibt erhalten.
Für ScummVM ist weiterhin das ältere öffentliche Installationspaar zu verwenden.

Siehe [Changelog](RELEASE_NOTES_v1.1.0.md).
