# Harvester – Deutsche Fanübersetzung (GOG und ScummVM)

Inoffizielle, kostenlose deutsche Fanübersetzung für **Harvester (1996)**.

Diese Fanübersetzung bietet deutsche Spieltexte und deutsche Untertitel für die **66 Videosequenzen** des Spiels. Die englische Originalvertonung bleibt erhalten.

## Downloads

| Variante | Download | Verwendung |
| --- | --- | --- |
| **GOG / DOSBox v1.1.1 (Hauptversion)** | [Harvester_GOG_Deutsch_v1.1.1.zip](../../releases/download/v1.1.2/Harvester_GOG_Deutsch_v1.1.1.zip) | Korrigierte Untertitel in C044 und OVERNITE; alle bisherigen Verbesserungen enthalten |
| **ScummVM v1.1.2** | [Harvester_ScummVM_Deutsch_Konverter_v1.1.2.zip](../../releases/download/v1.1.2/Harvester_ScummVM_Deutsch_Konverter_v1.1.2.zip) | C#-Konverter für GOG v1.1.1 |

Beide Spieler-Installer sind eigenständige Windows-EXEs ohne Python-Voraussetzung. Der ScummVM-Konverter v1.1.2 benötigt das reguläre .NET Framework.
Für GOG v1.1.1 eine neue deutsche Kopie aus der unterstützten englischen GOG-Installation erstellen.
Das öffentliche GOG-Setup wird unter Windows in GitHub Actions aus den freigegebenen Produktionsressourcen gebaut.

[**Änderungen in GOG v1.1.1**](GOG-v1.1.1/RELEASE_NOTES_v1.1.1.md) · [**Gemeinsamer Downloadbereich (GOG und ScummVM)**](../../releases/tag/v1.1.2) · [Ursprünglicher GOG-Release v1.1.1](../../releases/tag/v1.1.1) · [Vorherige Version v1.1.0](../../releases/tag/v1.1.0) · [Historisches Release](../../releases/tag/v1.0.0)

## Harvester Deutsch unter ScummVM

Der ScummVM-Konverter v1.1.2 verwendet die **aktuelle deutsche GOG-Fassung v1.1.1**. Die beiden fest in der ScummVM-Engine hinterlegten Antwortoptionen von Steves Vater bleiben englisch; DOSBox-EXE-Korrekturen werden nicht von ScummVM ausgeführt.

Für [ScummVM](https://www.scummvm.org/downloads/): Zunächst die deutsche GOG-Fassung v1.1.1 installieren. Im Konverter die englische Originalinstallation, die neue deutsche Installation und einen neuen Ausgabe-Oberordner wählen. Den Untertitelmodus wählen (11 px vorausgewählt) und anschließend den erzeugten Ordner in ScummVM hinzufügen. DOSBox-Spielstände werden nicht automatisch übernommen.

Der neue C#-Konverter v1.1.2 ist byteidentisch mit dem am 08.12.2026 praktisch getesteten C#-RC1. Ordnerauswahl, Konvertierung, Spielstart, Speichern/Laden, Videos und Grafiken wurden erfolgreich geprüft. Die interne Anzeige bleibt deshalb C#-RC1 (v1.1.1). [VirusTotal-Bericht](https://www.virustotal.com/gui/file/680e354c11f8f84ac7c796d3781689ef3cd95efa38f46186de233e24f9456e73): 2/69 Erkennungen (Microsoft und SecureAge) am 08.12.2026; keine bestätigte Fehlalarm- oder Antivirus-Freigabe. Sicherheitssoftware nicht deaktivieren, bei Erkennung nicht ausführen. Die frühere Python-Version bleibt im Release v1.1.1 erhalten.

[Empfohlene ScummVM-Einstellungen](docs/SCUMMVM_EINSTELLUNGEN.md)

## Quellcode und deutsche Übersetzungsdaten

**[Technische Quellcodeprüfung für Nexus Mods (GOG v1.1.1 / ScummVM v1.1.2)](docs/QUELLCODE_PRUEFUNG_NEXUS.md)** – beide Windows-EXEs, exakter Buildcommit, Nachbau, Tests und Prüfsummen. Die nicht versionierten Ordner `source/`, `resources/` und ältere Dokumente in `release/` dokumentieren historische Releases; für die aktuellen Fassungen gelten die unten verlinkten versionierten Quellordner.

- **[GOG v1.1.1 – Quellcode, Delta, Ressourcen und lokaler Nachbau](GOG-v1.1.1/README.md)** – kompletter neuer GOG-Stand, einschließlich Python-, C#- und Go-Quellcode.
- [GOG v1.1.1 – vollständiges Quellarchiv](../../releases/download/v1.1.2/Harvester_GOG_Deutsch_Source_v1.1.1.zip) und [Übersetzungsressourcen](../../releases/download/v1.1.2/Harvester_GOG_Deutsch_Resources_v1.1.1.zip).
- [ScummVM v1.1.2 – C#-Quellcode, Nachbau, Freigabe und Sicherheitsstatus](ScummVM-v1.1.2/README.md) und [Source-ZIP](../../releases/download/v1.1.2/Harvester_ScummVM_Deutsch_Source_v1.1.2.zip).
- Der bisherige Python-Konverter v1.1.1 und sein [versionierter v1.1.1-Quellstand](ScummVM-v1.1.1/README.md) bleiben erhalten.
- [Historischer GOG-v1.0.0-/ScummVM-v1.0.1-Quellstand](https://github.com/Koarria/Harvester-German-Translation/tree/v1.0.1) bleibt getrennt erhalten.

Das GOG-Setup v1.1.1 wurde aus dem G033b1-Programmstand und G038b-Übersetzungsressourcen über GitHub Actions gebaut. ScummVM v1.1.2 verwendet den separat gebauten, praktisch getesteten C#-Konverter unverändert. Die Buildnachweise und SHA-256-Werte stehen bei den jeweiligen Releases. Die Fanübersetzung enthält abgeleitete Spielressourcen, keine vollständigen Originalspielmedien. Die Veröffentlichung stellt keine urheberrechtliche Genehmigung dar.

## Voraussetzungen

- Eine eigene, unterstützte englische **GOG-Version von Harvester**
- **Windows**
- Genügend freier Speicherplatz für eine separate deutsche Spielkopie

Andere Fassungen (z. B. Steam oder CD-Versionen) werden nicht pauschal unterstützt.

## Installation

1. `Harvester_GOG_Deutsch_Setup.exe` starten.
2. Den Ordner der englischen GOG-Installation und den gewünschten übergeordneten Zielordner auswählen.
3. Auf **„Deutsch installieren“** klicken und die Sicherheitsabfrage mit `JA` bestätigen.
4. Der Installer prüft die Spieldateien automatisch per SHA-256. Erst danach erstellt er im gewählten Ziel den neuen Ordner `Harvester GOG Deutsch`.

Die englische Installation wird nicht überschrieben. Bereits vorhandene deutsche Zielordner werden ebenfalls nicht überschrieben.

## Spiel starten

Im neu erstellten Ordner `Harvester GOG Deutsch` stehen drei Startdateien bereit:

| Startdatei | Wirkung |
| --- | --- |
| `Harvester_Deutsch_ohne_Videountertitel.cmd` | Deutsche Spieltexte, ohne Videountertitel |
| `Harvester_Deutsch_mit_10px_Videountertiteln.cmd` | Deutsche Spieltexte und 10-px-Videountertitel |
| `Harvester_Deutsch_mit_11px_Videountertiteln.cmd` | Deutsche Spieltexte und 11-px-Videountertitel |

Die englische Sprachausgabe bleibt erhalten. Die Videountertitel geben gesprochene Dialoge wieder. Einige Beschriftungen und Grafiken bleiben englisch.

### DOSBox-Grafikeinstellungen (GOG-Version)

Die deutsche Version liegt in einem eigenen Spielordner und verwendet **eigene DOSBox-Konfigurationsdateien**. Die drei deutschen CMD-Starter laden die gemeinsame `dosbox_harvester.conf` aus **`Harvester GOG Deutsch`** und zusätzlich je eine Konfiguration für den Untertitelmodus. **Änderungen am DOSBox Configurator der ursprünglichen englischen GOG-Installation wirken sich später nicht automatisch auf die deutsche Kopie aus.**

Für Vollbild, Grafikmodus, Seitenverhältnis, Skalierung oder Mausgeschwindigkeit bei beendetem Spiel **die Datei `Harvester GOG Deutsch/dosbox_harvester.conf` sichern und anschließend mit einem Texteditor anpassen**. Die drei `dosbox_harvester_single_*.conf`-Dateien und CMD-Starter für reine Grafikänderungen unverändert lassen. Eine Neuinstallation ist nicht nötig.

**[Schritt-für-Schritt-Anleitung zu den DOSBox-Einstellungen](docs/DOSBOX_EINSTELLUNGEN.md)**

## Getesteter Umfang

Der veröffentlichte Installer v1.1.0 wurde mit einer englischen GOG-Installation unter Windows erfolgreich getestet. Bestätigt wurden für GOG v1.1.0 die erfolgreiche Neuinstallation, Hauptmenü und Intro, freie Dialogtexteingabe, Speichern/Laden, CD-Wechsel sowie die korrigierte lange Sparky-Dialogfassung. Alle 132 Videovarianten entsprachen damals den freigegebenen Referenzprüfsummen. Für v1.1.1 wurden alle 66 Videos manuell angehört und C044 sowie OVERNITE mit dem G038b-Testpatch in GOG erfolgreich getestet. Das GOG-Setup v1.1.1 wurde automatisch geprüft; der C#-Konverter v1.1.2 wurde zusätzlich praktisch im Spiel getestet. Ein separater Ingame-Test des neu gebauten GOG-Setups wird nicht behauptet.

Die automatische Installationsprüfung umfasst 66 Videoquellen, 132 Untertitelvarianten (10/11 px), sechs Video-CD-Abbilder und drei Startmöglichkeiten. Nicht jede einzelne Videosequenz wurde im letzten Test erneut durchgespielt.

## Hinweis

Dies ist ein **inoffizielles, nichtkommerzielles Fanprojekt** und steht in keiner Verbindung zu den Entwicklern, Publishern oder GOG. Die Rechte am Originalspiel liegen bei ihren jeweiligen Rechteinhabern. Es wird keine vollständige Original-GOG-Installation mitgeliefert.

Die Fanübersetzung ersetzt nicht den Erwerb des Spiels.
