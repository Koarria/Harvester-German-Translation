# Harvester – ScummVM-Konverter v1.1.2

Inoffizielle, kostenlose deutsche Fanübersetzung. GOG / DOSBox bleibt v1.1.1.

## Voraussetzungen

- Eigene unterstützte englische GOG-Version von Harvester
- Installierte deutsche GOG-Fassung v1.1.1
- Windows mit regulärem .NET Framework
- Genügend Speicherplatz für eine separate ScummVM-Spielkopie

## Installation

1. Falls noch nicht vorhanden, die [deutsche GOG-Fassung v1.1.1](https://github.com/Koarria/Harvester-German-Translation/releases/latest) installieren.
2. Dieses ZIP vollständig entpacken und `Harvester_ScummVM_Deutsch_Konverter.exe` starten.
3. Englische Originalinstallation, deutsche GOG-Installation und einen separaten Ausgabe-Oberordner auswählen.
4. Untertitelmodus ohne / 10 px / 11 px wählen (11 px voreingestellt).
5. Auf „ScummVM-Kopie erstellen“ klicken und den erzeugten Ordner in ScummVM über „Spiel hinzufügen“ auswählen.

Die vorhandenen GOG-Installationen und Spielstände bleiben unverändert. DOSBox-Spielstände werden nicht übernommen. Vorhandene ScummVM-Spielstände können weiterhin verwendet werden. Windows-Reparse-Points (z. B. Junctions) sind in beteiligten Pfaden nicht zulässig; Netzlaufwerke und Sonderpfade sind nicht gesondert getestet. Zwei fest in der ScummVM-Engine hinterlegte Antworten von Steves Vater bleiben englisch.

Die englische HARVEST.EXE wird nur für die Spielerkennung kopiert. Sie wird nicht ausgeführt. Die interne Versionsanzeige „C#-RC1 (v1.1.1)“ ist beabsichtigt: Der Konverter wurde nach dem erfolgreichen Ingame-Test nicht neu kompiliert.

Empfohlene Grafikeinstellungen stehen in `SCUMMVM_EINSTELLUNGEN.txt`. Die Prüfsumme der EXE steht in `SHA256SUMS.txt`.

[Quellcode, Buildnachweis und aktuelle Sicherheitsprüfung](https://github.com/Koarria/Harvester-German-Translation/blob/main/docs/QUELLCODE_PRUEFUNG_NEXUS.md)

Das Originalspiel ist nicht enthalten. Die Rechte am Originalspiel verbleiben bei den jeweiligen Rechteinhabern.
