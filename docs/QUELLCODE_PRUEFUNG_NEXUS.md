# Harvester Deutsch – Technische Quellcodeprüfung für Nexus Mods

Dieses Dokument ermöglicht externen Prüfern die Nachvollziehbarkeit der beiden veröffentlichten Windows-EXEs. Es ist keine Zusage einer Freigabe durch Nexus Mods oder die Rechteinhaber.

## Aktueller Prüfstand: GOG und ScummVM v1.1.1 (G038b)

- [Gemeinsamer Release v1.1.1 mit Buildnachweis und Prüfsummen](https://github.com/Koarria/Harvester-German-Translation/releases/tag/v1.1.1)
- [Unveränderlicher Buildcommit](https://github.com/Koarria/Harvester-German-Translation/tree/b241de2f5d56897a4b2f0c235f0dca77884fc411)
- [Windows-Build beider EXEs, Regressionstests und Veröffentlichung](https://github.com/Koarria/Harvester-German-Translation/actions/runs/48043573390)
- [GOG: vollständiger Quellcode, Ressourcen und Nachbau](https://github.com/Koarria/Harvester-German-Translation/tree/b241de2f5d56897a4b2f0c235f0dca77884fc411/GOG-v1.1.1)
- [ScummVM: vollständiger Quellcode und Nachbau](https://github.com/Koarria/Harvester-German-Translation/tree/b241de2f5d56897a4b2f0c235f0dca77884fc411/ScummVM-v1.1.1)
- [GOG-Quellarchiv](https://github.com/Koarria/Harvester-German-Translation/releases/download/v1.1.1/Harvester_GOG_Deutsch_Source_v1.1.1.zip), [GOG-Ressourcenarchiv](https://github.com/Koarria/Harvester-German-Translation/releases/download/v1.1.1/Harvester_GOG_Deutsch_Resources_v1.1.1.zip), [ScummVM-Quellarchiv](https://github.com/Koarria/Harvester-German-Translation/releases/download/v1.1.1/Harvester_ScummVM_Deutsch_Source_v1.1.1.zip)

Die versionierten Source-ZIPs enthalten die 383 GOG- bzw. 17 ScummVM-Dateien des exakten Buildcommits. Für die aktuelle Prüfung diese Archive oder die entsprechenden versionierten Quellordner verwenden, nicht die historischen Verzeichnisse `source/` und `resources/` aus v1.0.0/v1.0.1.

## Zuordnung der Spieler-EXEs und Nachbau

| Variante | Programmquellen und Build |
| --- | --- |
| GOG / DOSBox | [Python, C# und Go](https://github.com/Koarria/Harvester-German-Translation/tree/b241de2f5d56897a4b2f0c235f0dca77884fc411/GOG-v1.1.1), [Windows-Bauskript](https://github.com/Koarria/Harvester-German-Translation/blob/b241de2f5d56897a4b2f0c235f0dca77884fc411/GOG-v1.1.1/build/Harvester_aus_Quellcode_bauen.ps1) |
| ScummVM | [Python-Konverter und Tests](https://github.com/Koarria/Harvester-German-Translation/tree/b241de2f5d56897a4b2f0c235f0dca77884fc411/ScummVM-v1.1.1/source), [Windows-Bauskript](https://github.com/Koarria/Harvester-German-Translation/blob/b241de2f5d56897a4b2f0c235f0dca77884fc411/ScummVM-v1.1.1/build.ps1) |

Der [gemeinsame GitHub-Actions-Workflow](https://github.com/Koarria/Harvester-German-Translation/blob/b241de2f5d56897a4b2f0c235f0dca77884fc411/.github/workflows/release-v111.yml) baut beide Windows-EXEs mit Python 3.13 (64 Bit) und PyInstaller. Der GOG-Bau kompiliert den eigenen C#-Patcher neu, kontrolliert die Ressourcensperren und verifiziert 330 eingebettete Payload-Dateien einschließlich des nativen Patchers. Die mitgelieferte SHA-256-gesperrte Go-Renderer-EXE besitzt daneben ihren vollständigen Go-Quellcode. Der ScummVM-Bau führt 24 Regressionstests, einen eingefrorenen EXE-Selbsttest und die Prüfung beider eingebetteter XML-Dateien durch. Die Manifeste stimmen bytegleich mit GOG überein. Alle fünf ZIPs werden vor Veröffentlichung geprüft und nach Upload erneut per SHA-256 verifiziert.

Zum lokalen Nachbau die jeweiligen vollständigen Source-ZIPs in separate neue Ordner entpacken und den Anleitungen in den versionierten README-Dateien folgen. Ein byteidentischer Neubau der EXEs ist nicht garantiert; ein Originalspiel wird zum Bauen nicht benötigt, wohl aber zur Nutzung der Übersetzung.

## Freigabeumfang

G038b korrigiert die Untertitel von C044 und OVERNITE in 10 und 11 px. Die übrigen 64 Videos sowie die bisherige Übersetzung, Delta-Ressourcen und EXE-Korrekturen bleiben erhalten. Alle 66 Videos wurden vom Projektinhaber manuell angehört; beide korrigierten Videos wurden mit dem G038/G038b-Testpatch in GOG freigegeben. Die neu gebauten EXEs sind automatisch geprüft, jedoch nicht separat ingame-getestet. Ein gesonderter ScummVM- oder 10-px-Ingame-Test und eine Antivirus-Freigabe werden nicht behauptet.

## SHA-256 der veröffentlichten Downloadarchive

| Datei | SHA-256 |
| --- | --- |
| [Harvester_GOG_Deutsch_Resources_v1.1.1.zip](https://github.com/Koarria/Harvester-German-Translation/releases/download/v1.1.1/Harvester_GOG_Deutsch_Resources_v1.1.1.zip) | `3d46b31d04bdbbb98c628d9dddc9b75abecaf08609a3f437922416d33f58d11e` |
| [Harvester_GOG_Deutsch_Source_v1.1.1.zip](https://github.com/Koarria/Harvester-German-Translation/releases/download/v1.1.1/Harvester_GOG_Deutsch_Source_v1.1.1.zip) | `00ac864fa265f899d4a8bbf7eba051cc8f27a1c0ce6b61b03ae1ed927e4f1f72` |
| [Harvester_GOG_Deutsch_v1.1.1.zip](https://github.com/Koarria/Harvester-German-Translation/releases/download/v1.1.1/Harvester_GOG_Deutsch_v1.1.1.zip) | `63185efb94cd33a062ad5308ef994bf1c0fdfb97c6e5847a9b70dd465e2f7fef` |
| [Harvester_ScummVM_Deutsch_Konverter_v1.1.1.zip](https://github.com/Koarria/Harvester-German-Translation/releases/download/v1.1.1/Harvester_ScummVM_Deutsch_Konverter_v1.1.1.zip) | `1f65a37acde96fa33e01d209009f68155c54d2b229c5db28c83ce8afb943eb51` |
| [Harvester_ScummVM_Deutsch_Source_v1.1.1.zip](https://github.com/Koarria/Harvester-German-Translation/releases/download/v1.1.1/Harvester_ScummVM_Deutsch_Source_v1.1.1.zip) | `644fa728582b78e52d07d0a031f6b5688596e4ba65c9ab4cf7f7d74dfac2a8c2` |

Die Prüfsummen der beiden Windows-EXEs, des nativen Patchers und des Deltas stehen im [Buildnachweis des Releases](https://github.com/Koarria/Harvester-German-Translation/releases/tag/v1.1.1#buildnachweis-und-quellcodeprüfung).

## Historische Dokumentation und Rechte

Die bisherigen Releases [v1.1.0](https://github.com/Koarria/Harvester-German-Translation/releases/tag/v1.1.0) und [v1.0.0](https://github.com/Koarria/Harvester-German-Translation/releases/tag/v1.0.0) bleiben erhalten. Die [frühere Nexus-Prüfanleitung zum Stand v1.0.0/v1.0.1](https://github.com/Koarria/Harvester-German-Translation/blob/948f4f98ba0356dcdc87adb07a96dbd072442b69/docs/QUELLCODE_PRUEFUNG_NEXUS.md) ist weiterhin unverändert einsehbar.

Inoffizielles, kostenloses, nichtkommerzielles Fanprojekt. Keine vollständigen Originalspielmedien oder Spielstände werden mitgeliefert. Die Veröffentlichung behauptet keine Rechtefreigabe. Sicherheitssoftware bei einer Erkennung nicht deaktivieren; stattdessen Erkennungsbezeichnung und Prüfsumme zur Prüfung melden.
