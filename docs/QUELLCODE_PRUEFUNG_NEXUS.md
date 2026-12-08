# Harvester Deutsch – Technische Quellcodeprüfung für Nexus Mods

Die aktuelle Kombination ist **GOG/DOSBox v1.1.1 + ScummVM-Konverter v1.1.2 (C#)**. Dieses Dokument dient der technischen Nachvollziehbarkeit, nicht als Zusage einer Antivirus-, Nexus- oder Rechtefreigabe.

## ScummVM v1.1.2: exakter veröffentlichter Build

- [ScummVM-Release v1.1.2](https://github.com/Koarria/Harvester-German-Translation/releases/tag/v1.1.2), [Spieler-ZIP](https://github.com/Koarria/Harvester-German-Translation/releases/download/v1.1.2/Harvester_ScummVM_Deutsch_Konverter_v1.1.2.zip), [vollständiger Source-ZIP](https://github.com/Koarria/Harvester-German-Translation/releases/download/v1.1.2/Harvester_ScummVM_Deutsch_Source_v1.1.2.zip).
- [C#-Quellcode des exakten Buildcommits](https://github.com/Koarria/Harvester-German-Translation/tree/b8dcf0ac30220135528ed301668166e6f821a716/ScummVM-CSharp-Candidate), [Windows-Build- und Testworkflow](https://github.com/Koarria/Harvester-German-Translation/blob/b8dcf0ac30220135528ed301668166e6f821a716/.github/workflows/test-scummvm-csharp.yml), [erfolgreicher Buildlauf](https://github.com/Koarria/Harvester-German-Translation/actions/runs/48049783006).
- EXE-SHA-256: `680e354c11f8f84ac7c796d3781689ef3cd95efa38f46186de233e24f9456e73`.
- Der Release verwendet den unveränderten C#-RC1 aus dem Buildartefakt; es erfolgte kein erneutes Kompilieren. Der externe Name wurde zu `Harvester_ScummVM_Deutsch_Konverter.exe` geändert; die interne Versionsanzeige bleibt C#-RC1 (v1.1.1).
- 24 Python-Referenztests, 37 zusätzliche C#-Prüffälle und EXE-Selbsttest bestanden. Synthetische ISO-Differenztests für alle drei Untertitelmodi. Am 08.12.2026 vom Projektinhaber praktisch bestätigt: Konvertierung, Spielstart, Speichern/Laden, Videos, Grafiken. Kein vollständiger Spieldurchlauf oder separater Ingame-Test aller Modi behauptet.
- Beide eingebetteten XML-Dateien entsprechen bytegleich GOG v1.1.1. Kein Netzwerkzugriff oder Start fremder Programme im Konverter-Kern. .NET Framework/Windows Forms; kein PyInstaller im C#-Programm. Keine vollständigen Originalspielmedien.
- [Nachbau und Installation](../ScummVM-v1.1.2/README.md). Der lokale Nachbau kann andere EXE-Bytes ergeben; die veröffentlichte EXE stammt vom exakten obigen Build. SHA-256 der neuen Downloadarchive steht im Release.

### Microsoft-Analyse und aktueller Prüfstand (08.12.2026)

Die unveränderte ScummVM-v1.1.2-EXE wurde Microsoft Security Intelligence zur Prüfung der ursprünglich über VirusTotal gemeldeten Erkennung `Trojan:Win32/Wacatac.B!ml` eingereicht. Laut der dem Projektinhaber am 08.12.2026 vorliegenden Analysten-Rückmeldung ergaben Microsofts Scanner keinen positiven Befund; auch lagen keine Telemetrie-Hinweise für die eingereichte Datei vor. Microsoft kündigte an, den Vorgang ohne weitere Maßnahmen zu schließen. Der zugehörige Portalstatus lautete zum Zeitpunkt der Rückmeldung noch „In progress“; ein abschließendes Statusetikett „Not malware“ ist damit nicht belegt.

Die spätere VirusTotal-Neuanalyse zeigte keine Microsoft-Erkennung mehr. Zwei andere Scanner meldeten die EXE weiterhin (2/67); der aktuelle Bericht ist unter [VirusTotal – EXE-SHA-256](https://www.virustotal.com/gui/file/680e354c11f8f84ac7c796d3781689ef3cd95efa38f46186de233e24f9456e73) einsehbar. Das Ergebnis ist keine allgemeine Antivirus-Freigabe. Bei einer Erkennung Sicherheitssoftware nicht deaktivieren und die Datei unabhängig prüfen lassen.

### Paketaufteilung

Spieler-ZIP: unveränderte Konverter-EXE, kurze Installationsanleitung, ScummVM-Einstellungen und SHA-256-Prüfsumme der EXE. Der maschinenlesbare Buildnachweis `BUILD_NACHWEIS.json` verbleibt im vollständigen Source-ZIP. Die Quellen, Referenztests und der ursprüngliche CI-Buildnachweis werden unverändert archiviert. Zeitgebundene Antivirus-Angaben im ursprünglichen Source-ZIP dokumentieren den damaligen Veröffentlichungsstand; diese Seite enthält die spätere Microsoft-Rückmeldung.


## SHA-256 der ScummVM-v1.1.2-Archive

- `Harvester_ScummVM_Deutsch_Konverter_v1.1.2.zip`: `1d7c714f8e168917f277f76e221860529e917bf7a666c214dbc1d6e6a18ab361`
- `Harvester_ScummVM_Deutsch_Source_v1.1.2.zip`: `221857768123f2fcfaa4c5b89be87de46d4b136798b29067df70ce991ccdc17c`

Ursprüngliches Spieler-ZIP (vor der reinen Dokumentationsbereinigung am 08.12.2026): `a1c92287f92274533bfee55a3f7e679ddbd74428a79fea79d98e628f9ef4fa3d`. Die EXE, der Source-ZIP und die GOG-Archive sind unverändert.

## GOG v1.1.1 und bisheriger Python-Konverter

GOG v1.1.1 bleibt unverändert. Der bisherige ScummVM-Python-Konverter v1.1.1 ist historisch und nicht mehr die empfohlene aktuelle Version. Der folgende Prüfstand dokumentiert die unveränderten Artefakte des gemeinsamen Releases v1.1.1.

### Ursprünglicher Prüfstand: GOG und ScummVM v1.1.1 (G038b)

- [Gemeinsamer Release v1.1.1 mit Buildnachweis und Prüfsummen](https://github.com/Koarria/Harvester-German-Translation/releases/tag/v1.1.1)
- [Unveränderlicher Buildcommit](https://github.com/Koarria/Harvester-German-Translation/tree/b241de2f5d56897a4b2f0c235f0dca77884fc411)
- [Windows-Build beider EXEs, Regressionstests und Veröffentlichung](https://github.com/Koarria/Harvester-German-Translation/actions/runs/48043573390)
- [GOG: vollständiger Quellcode, Ressourcen und Nachbau](https://github.com/Koarria/Harvester-German-Translation/tree/b241de2f5d56897a4b2f0c235f0dca77884fc411/GOG-v1.1.1)
- [ScummVM: vollständiger Quellcode und Nachbau](https://github.com/Koarria/Harvester-German-Translation/tree/b241de2f5d56897a4b2f0c235f0dca77884fc411/ScummVM-v1.1.1)
- [GOG-Quellarchiv](https://github.com/Koarria/Harvester-German-Translation/releases/download/v1.1.1/Harvester_GOG_Deutsch_Source_v1.1.1.zip), [GOG-Ressourcenarchiv](https://github.com/Koarria/Harvester-German-Translation/releases/download/v1.1.1/Harvester_GOG_Deutsch_Resources_v1.1.1.zip), [ScummVM-Quellarchiv](https://github.com/Koarria/Harvester-German-Translation/releases/download/v1.1.1/Harvester_ScummVM_Deutsch_Source_v1.1.1.zip)

Die versionierten Source-ZIPs enthalten die 383 GOG- bzw. 17 ScummVM-Dateien des exakten Buildcommits. Für die Prüfung der jeweiligen v1.1.1-EXEs diese Archive oder die entsprechenden versionierten Quellordner verwenden, nicht die historischen Verzeichnisse `source/` und `resources/` aus v1.0.0/v1.0.1.

## Zuordnung der Spieler-EXEs und Nachbau

| Variante | Programmquellen und Build |
| --- | --- |
| GOG / DOSBox | [Python, C# und Go](https://github.com/Koarria/Harvester-German-Translation/tree/b241de2f5d56897a4b2f0c235f0dca77884fc411/GOG-v1.1.1), [Windows-Bauskript](https://github.com/Koarria/Harvester-German-Translation/blob/b241de2f5d56897a4b2f0c235f0dca77884fc411/GOG-v1.1.1/build/Harvester_aus_Quellcode_bauen.ps1) |
| ScummVM | [Python-Konverter und Tests](https://github.com/Koarria/Harvester-German-Translation/tree/b241de2f5d56897a4b2f0c235f0dca77884fc411/ScummVM-v1.1.1/source), [Windows-Bauskript](https://github.com/Koarria/Harvester-German-Translation/blob/b241de2f5d56897a4b2f0c235f0dca77884fc411/ScummVM-v1.1.1/build.ps1) |

Der [gemeinsame GitHub-Actions-Workflow](https://github.com/Koarria/Harvester-German-Translation/blob/b241de2f5d56897a4b2f0c235f0dca77884fc411/.github/workflows/release-v111.yml) baut beide Windows-EXEs mit Python 3.13 (64 Bit) und PyInstaller. Der GOG-Bau kompiliert den eigenen C#-Patcher neu, kontrolliert die Ressourcensperren und verifiziert 330 eingebettete Payload-Dateien einschließlich des nativen Patchers. Die mitgelieferte SHA-256-gesperrte Go-Renderer-EXE besitzt daneben ihren vollständigen Go-Quellcode. Der ScummVM-Bau führt 24 Regressionstests, einen eingefrorenen EXE-Selbsttest und die Prüfung beider eingebetteter XML-Dateien durch. Die Manifeste stimmen bytegleich mit GOG überein. Alle fünf ZIPs werden vor Veröffentlichung geprüft und nach Upload erneut per SHA-256 verifiziert.

Zum lokalen Nachbau die jeweiligen vollständigen Source-ZIPs in separate neue Ordner entpacken und den Anleitungen in den versionierten README-Dateien folgen. Ein byteidentischer Neubau der EXEs ist nicht garantiert; ein Originalspiel wird zum Bauen nicht benötigt, wohl aber zur Nutzung der Übersetzung.

## Freigabeumfang

G038b korrigiert die Untertitel von C044 und OVERNITE in 10 und 11 px. Die übrigen 64 Videos sowie die bisherige Übersetzung, Delta-Ressourcen und EXE-Korrekturen bleiben erhalten. Alle 66 Videos wurden vom Projektinhaber manuell angehört; beide korrigierten Videos wurden mit dem G038/G038b-Testpatch in GOG freigegeben. Die neu gebauten EXEs sind automatisch geprüft, jedoch nicht separat ingame-getestet. Ein gesonderter Ingame-Test des Python-Konverters v1.1.1 oder des 10-px-Modus und eine Antivirus-Freigabe werden nicht behauptet.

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
