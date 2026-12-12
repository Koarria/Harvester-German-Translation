# Harvester – DOSBox-Staging-Zusatzinstaller

Für die deutsche GOG-Fassung 1.2.0 oder 1.1.1. Optional; kein Ersatz für die GOG-Übersetzung. [Spieler-ZIP](https://github.com/Koarria/Harvester-German-Translation/releases/download/v1.2.0/Harvester_Staging_Zusatzinstaller.zip) · [Installationsanleitung](LIES_MICH.txt) · [Quellarchiv](https://github.com/Koarria/Harvester-German-Translation/releases/download/v1.2.0/Harvester_Staging_Source_v1.2.0.zip).

Freigegebener U028-Quellstand (12.12.2026). Go 1.23.2, Windows x64, native Win32-Oberfläche, keine zusätzliche Python- oder Go-Laufzeit. Patchmanifeste, Buildskript, Quell- und Testcode unverändert aus dem freigegebenen Master. `Build_Windows_x64.cmd` für einen lokalen Neubau; `go test -v -count=1 ./...` für synthetische Tests (DOSBox vorher beenden). [BUILD.md](BUILD.md) ist die historische Entwicklungs-/Builddokumentation, deren frühere offene Tests durch die [abschließende Abnahme](QA/U028a_Abnahme.json) ersetzt werden.

- 44/44 automatisierte Tests; Windows-Crossbuild und go vet erfolgreich. Reproduzierbar im gleichen lokalen Buildumfeld.
- Praktischer Test mit GOG 1.1.1 und 1.2.0, Spielstart, Speichern/Laden, Untertitel, Menü/Schriften und Kopierbutton erfolgreich.
- Spieler-EXE SHA-256: `ab35af26dca7e9fa7c0d815050f5f196080dc4c399db34e30fd2a66ac6440843`.
- Spieler-ZIP SHA-256: `4ffff567813ad61ab737bd4aa07879eab7755b89d1ec32daa2d2bb4d61c74ee9`.
- Der Release übernimmt das bereits freigegebene ZIP unverändert. Kein Neubau für die Veröffentlichung. Keine neue Virenscannerfreigabe.

DOSBox Staging ist nicht im Paket enthalten. Getestet mit 0.83.1, andere Versionen nicht pauschal garantiert. Keine Originalspielinstallation oder Spielstände enthalten.
