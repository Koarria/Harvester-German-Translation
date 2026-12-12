# Harvester ScummVM Deutsch v1.1.2 – C#-Konverter

Der Konverter 1.1.2 bleibt gegenüber seiner ursprünglichen Veröffentlichung unverändert. Seit GOG 1.2.0 gilt: **Für ScummVM weiterhin die deutsche GOG-Fassung v1.1.1 verwenden.** GOG 1.2.0 und Staging-Daten sind keine kompatiblen Eingaben. Beide benötigten Spieler-ZIPs sind im [gemeinsamen Release 1.2.0](https://github.com/Koarria/Harvester-German-Translation/releases/tag/v1.2.0) enthalten.

## Installation

1. Eigene unterstützte englische Harvester-GOG-Installation und deutsche GOG-Fassung v1.1.1 bereithalten.
2. [GOG v1.1.1 herunterladen](https://github.com/Koarria/Harvester-German-Translation/releases/download/v1.2.0/Harvester_GOG_Deutsch_v1.1.1.zip), falls noch nicht installiert.
3. Das ScummVM-v1.1.2-ZIP entpacken und `Harvester_ScummVM_Deutsch_Konverter.exe` starten.
4. Englischen GOG-Ordner, deutschen GOG-Ordner und einen separaten Ausgabe-Oberordner wählen.
5. Untertitelmodus ohne / 10 px / 11 px wählen (11 px voreingestellt). Neue Datenkopie erstellen und in ScummVM über „Spiel hinzufügen“ auswählen.

Windows mit .NET Framework ist erforderlich; Python wird zum Spielen nicht benötigt. Die EXE kopiert die englische HARVEST.EXE ausschließlich zur Spielerkennung und führt sie nicht aus. Bestehende Installationen, Zielordner und Spielstände werden nicht überschrieben; DOSBox-Spielstände werden nicht übernommen. Windows-Reparse-Points (z. B. Junctions) sind in beteiligten Pfaden nicht zulässig. Netzlaufwerke und Sonderpfade sind nicht gesondert getestet. Die beiden in ScummVM fest hinterlegten Vater-Antworten bleiben englisch.

## Build und Freigabe

Die veröffentlichte EXE ist **byteidentisch** mit dem C#-RC1 aus [Windows-Build 48049783006](https://github.com/Koarria/Harvester-German-Translation/actions/runs/48049783006). Lediglich der externe Dateiname und die ZIP-Dokumentation wurden angepasst. Die interne Versionsanzeige „C#-RC1 (v1.1.1)“ und die Assembly-Metadaten bleiben bewusst unverändert, damit die geprüfte EXE nicht neu gebaut werden muss.

- Exakter Buildcommit: `b8dcf0ac30220135528ed301668166e6f821a716`.
- EXE-SHA-256: `680e354c11f8f84ac7c796d3781689ef3cd95efa38f46186de233e24f9456e73`.
- 24 Python-Referenztests und 37 zusätzliche C#-Prüffälle bestanden; synthetische ISO-Daten aller drei Modi liefern dieselben Spieldateien wie der bisherige Konverter.
- Projektinhaber bestätigte am 08.12.2026: Ordnerwahl, Konvertierung, ScummVM-Spielstart, Speichern/Laden, Videos und Grafiken funktionieren. Kein vollständiger Spieldurchlauf oder separater Ingame-Test aller Modi wird behauptet.
- Beide eingebetteten XML-Manifeste sind unverändert gegenüber GOG/ScummVM v1.1.1.

Der aktuelle Stand der Sicherheitsprüfung einschließlich der Microsoft-Rückmeldung ist im [technischen Prüfnachweis](https://github.com/Koarria/Harvester-German-Translation/blob/main/docs/QUELLCODE_PRUEFUNG_NEXUS.md) dokumentiert. Der maschinenlesbare Buildnachweis befindet sich ausschließlich im Source-ZIP.

## Quellcode und lokaler Nachbau

Der vollständige Source-ZIP enthält die C#-Quellen, den Testtreiber, die Referenztests und deren Python-Quellen, die XML-Manifeste, den exakten CI-Buildworkflow sowie dieses Dokument und ein lokales Bauskript. Die Originalspieldateien sind nicht enthalten. Der Testtreiber ist ausschließlich für synthetische QA gedacht und ist **nicht** Bestandteil des Spieler-ZIPs.

Auf Windows den Source-ZIP in einen neuen Ordner entpacken. Python 3.13 (64 Bit) ist nur für die Regressionstests beim Nachbau erforderlich; der Compiler ist der .NET-Framework-C#-Compiler. In PowerShell im entpackten Ordner ausführen:

```powershell
.\ScummVM-v1.1.2\build.ps1
```

Der lokale Neubau erzeugt eine neue EXE im temporären Buildordner und kann einen anderen SHA-256-Wert haben. Er ist nicht die unveränderte, veröffentlichte RC1-EXE. Der offizielle Release wurde aus dem vorhandenen geprüften CI-Artefakt erstellt, nicht neu kompiliert.

Inoffizielles, nichtkommerzielles Fanprojekt; keine Rechtefreigabe behauptet.
