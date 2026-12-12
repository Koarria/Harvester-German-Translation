# Harvester – Deutsche Fanübersetzung

Deutsche Spieltexte, Menüs, übersetzte Grafiken und deutsche Untertitel für 66 Videosequenzen von **Harvester (1996)**. Die englische Originalvertonung bleibt erhalten. Inoffizielles, kostenloses Fanprojekt.

## Downloads – welcher Installer ist der richtige?

| Spielvariante | Download | Benötigt |
| --- | --- | --- |
| **GOG / DOSBox 1.2.0 (Hauptversion)** | [GOG-Installer 1.2.0](https://github.com/Koarria/Harvester-German-Translation/releases/download/v1.2.0/Harvester_GOG_Deutsch_v1.2.0.zip) | Eigene unterstützte englische GOG-Version |
| **DOSBox Staging (optional, empfohlen bei DOSBox-Mausproblemen)** | [Staging-Zusatzinstaller](https://github.com/Koarria/Harvester-German-Translation/releases/download/v1.2.0/Harvester_Staging_Zusatzinstaller.zip) | Deutsche GOG-Kopie 1.2.0 oder 1.1.1 und separat bereitgestelltes DOSBox Staging |
| **ScummVM 1.1.2 (unverändert)** | [ScummVM-Konverter 1.1.2](https://github.com/Koarria/Harvester-German-Translation/releases/download/v1.2.0/Harvester_ScummVM_Deutsch_Konverter_v1.1.2.zip) | Eigene englische GOG-Version und deutsche GOG-Kopie **1.1.1** |
| GOG 1.1.1 (nur als ältere Basis für ScummVM) | [GOG-Installer 1.1.1](https://github.com/Koarria/Harvester-German-Translation/releases/download/v1.2.0/Harvester_GOG_Deutsch_v1.1.1.zip) | Eigene unterstützte englische GOG-Version |

**Nur GOG spielen?** Es genügt der GOG-Installer 1.2.0. Staging und ScummVM sind getrennte optionale Alternativen. Alle benötigten Dateien liegen im [gemeinsamen Release v1.2.0](https://github.com/Koarria/Harvester-German-Translation/releases/tag/v1.2.0).

## Installation unter Windows

### 1. GOG / DOSBox – Hauptversion

1. Eigene unterstützte englische GOG-Version installieren. Spiel und DOSBox beenden.
2. ZIP des GOG-Installers 1.2.0 entpacken und `Harvester_GOG_Deutsch_Setup.exe` starten.
3. Englischen Spielordner und vorhandenen Ziel-Oberordner wählen. Auf „Deutsch installieren“ klicken und mit „Ja“ bestätigen.
4. Die automatische SHA-256- und Speicherplatzprüfung abwarten. Der Installer erstellt einen **neuen** Ordner `Harvester GOG Deutsch`. Weder das englische Original noch ein bestehender deutscher Zielordner werden überschrieben. Für eine weitere deutsche Kopie einen anderen Ziel-Oberordner wählen.
5. Im neuen Spielordner `Harvester_Deutsch_mit_Videountertiteln.cmd` (empfohlen) oder `Harvester_Deutsch_ohne_Videountertitel.cmd` starten.

Eine separate Python-Installation ist nicht erforderlich. Für die Installation ist genügend freier Speicherplatz für die Spielkopie und vorübergehend sechs zusätzliche CD-Abbildkopien nötig. Spielstände vor Änderungen extern sichern. Die Prüfnachweise liegen im Spielordner; kein zusätzlicher Bericht im Windows-Dokumenteordner.

### 2. DOSBox Staging – optionaler Zusatzinstaller

1. Zunächst eine unterstützte deutsche GOG-Kopie 1.2.0 (oder vorhandene 1.1.1) bereithalten. Sie darf noch kein Staging-Upgrade enthalten.
2. Windows-x64-ZIP von [DOSBox Staging](https://www.dosbox-staging.org/) herunterladen und entpacken. Den enthaltenen vollständigen Ordner (z. B. `dosbox-staging-v0.83.1`) samt allen Dateien und Unterordnern in den deutschen Harvester-Spielordner verschieben und dort in `DOSBox-Staging` umbenennen. Der Zusatzinstaller bietet einen Kopierbutton für diesen Namen.
3. Richtig: `Harvester GOG Deutsch\DOSBox-Staging\dosbox.exe`. Die EXE darf nicht in einem weiteren Versionsunterordner liegen.
4. Alle DOSBox-Instanzen schließen, Spielstände extern sichern, Staging-ZIP entpacken und `Harvester_Staging_Setup.exe` starten. Deutschen Spielordner wählen; bei erfolgloser automatischer Suche „Durchsuchen …“ verwenden.
5. Mit Videountertiteln (empfohlen), ohne Videountertitel oder beide Varianten auswählen. „Staging installieren“ und „Ja“ wählen.
6. Mit `Harvester_Deutsch_Staging_mit_Videountertiteln.cmd` bzw. `Harvester_Deutsch_Staging_ohne_Videountertitel.cmd` starten.

Der Zusatzinstaller ist nativ (Go/Win32), benötigt kein Python und lädt DOSBox Staging nicht selbst herunter. Getestet mit DOSBox Staging 0.83.1; neuere Versionen sind möglich, aber nicht pauschal geprüft. Die ursprünglichen GOG-Starter bleiben verwendbar. GOG und Staging verwenden innerhalb derselben Spielkopie den gemeinsamen Ordner `cloud_saves`; vor dem Wechsel Spiel vollständig beenden. Kein Überschreiben bereits installierter Staging-Upgrades. Bei Fehlern das Protokoll sichern und nichts manuell löschen.

### 3. ScummVM – getrennte Alternative

**Wichtig: Der unveränderte Konverter 1.1.2 benötigt die deutsche GOG-Fassung 1.1.1. Nicht GOG 1.2.0 und nicht die Staging-Spieldaten auswählen.** Beide benötigten ZIPs liegen in diesem Release.

1. Englische GOG-Version und deutsche GOG-Fassung **1.1.1** bereitstellen (bei Bedarf den hier mitgelieferten älteren GOG-Installer verwenden).
2. ScummVM-Konverter-ZIP entpacken, `Harvester_ScummVM_Deutsch_Konverter.exe` starten und englische, deutsche 1.1.1- sowie separate Ausgabe-Oberordner wählen.
3. Untertitelmodus wählen (11 px voreingestellt). Neue Datenkopie erstellen und in [ScummVM](https://www.scummvm.org/downloads/) über „Spiel hinzufügen“ deren Hauptordner auswählen.

Windows mit .NET Framework ist erforderlich, kein Python zum Spielen. DOSBox-Spielstände werden nicht automatisch in ScummVM übernommen. Die beiden fest in der ScummVM-Engine eingebauten Vater-Antworten bleiben englisch; DOSBox-EXE-Korrekturen und die neuen 1.2.0-Menü-/Staging-Verbesserungen sind nicht Bestandteil dieses unveränderten Konverters.

[Grafikeinstellungen für klassisches GOG-DOSBox](docs/DOSBOX_EINSTELLUNGEN.md) · [ScummVM-Einstellungen](docs/SCUMMVM_EINSTELLUNGEN.md)

## Neuerungen in GOG 1.2.0 und dem optionalen Staging-Zusatzinstaller

- Überarbeitete Bestätigungsdialoge „Neues Spiel?“ und „Harvester beenden?“: zentrierte Überschriften, symmetrische Schaltflächen und angepasste Mausbereiche.
- Spieltipps: korrigierte Positionen und Hover-/Klickbereiche; „Schließen“ einheitlich.
- Deutsch beschriftete Speicherplätze `SPIEL 01–25`, einheitliche Lade-/Speicherhinweise, „Oder:“ statt des überlappenden „Thema“.
- Feinkorrekturen der Menüschrift; zusätzliche angepasste Dialogschrift in Staging. Bereits freigegebene Spieltexte, Grafiken und Videountertitel bleiben erhalten, abgesehen von den ausdrücklich genannten Menükorrekturen.
- GOG-Installer: Ja/Nein-Bestätigung, Fortschrittsanzeige, korrektes UTF-8-Protokoll; zwei verständliche Startvarianten (mit/ohne Videountertitel). Keine alte zusätzliche Untertitelgröße im Spielerpaket.
- Optionaler DOSBox-Staging-Zusatzinstaller mit grafischer Ordnerwahl, Fortschrittsanzeige, Prüfnachweis und Kopierbutton. Separate Staging-Dateien, gemeinsame Spielstände; deutsche Sonderzeicheneingabe und Unterstützung der geprüften Umschreibungen ae/oe/ue/ss. DOSBox Staging reagierte bei den praktischen Tests zuverlässiger auf Mausaktionen am Schachrätsel; keine Garantie für sämtliche Systeme.

Die englische Originalvertonung bleibt unverändert. Deutsche Videountertitel für 66 Sequenzen; einige grafische Beschriftungen bleiben englisch.

## Quellcode, Nachbau und technische Prüfung

- [GOG 1.2.0 – vollständiges Source-ZIP](https://github.com/Koarria/Harvester-German-Translation/releases/download/v1.2.0/Harvester_GOG_Deutsch_Source_v1.2.0.zip) (Python, C#, Go, Delta, Ressourcen, Tests und Buildskripte), [Übersetzungsressourcen 1.2.0](https://github.com/Koarria/Harvester-German-Translation/releases/download/v1.2.0/Harvester_GOG_Deutsch_Resources_v1.2.0.zip).
- [Staging – vollständiges Source-ZIP](https://github.com/Koarria/Harvester-German-Translation/releases/download/v1.2.0/Harvester_Staging_Source_v1.2.0.zip) (Go-/Win32-Code, Patchmanifeste, Konfigurationen, Build, Tests und QA).
- [GOG 1.1.1 – Source](https://github.com/Koarria/Harvester-German-Translation/releases/download/v1.2.0/Harvester_GOG_Deutsch_Source_v1.1.1.zip) und [Ressourcen 1.1.1](https://github.com/Koarria/Harvester-German-Translation/releases/download/v1.2.0/Harvester_GOG_Deutsch_Resources_v1.1.1.zip) für die ältere ScummVM-Basis.
- [ScummVM 1.1.2 – C#-Source-ZIP](https://github.com/Koarria/Harvester-German-Translation/releases/download/v1.2.0/Harvester_ScummVM_Deutsch_Source_v1.1.2.zip) (unverändert).
- [Technische Quellcodeprüfung für Nexus Mods](https://github.com/Koarria/Harvester-German-Translation/blob/v1.2.0/docs/QUELLCODE_PRUEFUNG_NEXUS.md), [GOG-Build und Tests](https://github.com/Koarria/Harvester-German-Translation/actions/runs/49032002333), [GOG-Quellstand des tatsächlichen Builds](https://github.com/Koarria/Harvester-German-Translation/tree/a20b573e339595be39ac06f361c38166371e09a5/GOG-v1.1.1).
- [SHA-256 aller Release-Archive](https://github.com/Koarria/Harvester-German-Translation/releases/download/v1.2.0/SHA256SUMS.txt) und [Freigabe-/Buildnachweis](https://github.com/Koarria/Harvester-German-Translation/releases/download/v1.2.0/Harvester_v1.2.0_Buildnachweis.json).

Die geprüften Spieler-EXEs werden unverändert veröffentlicht, nicht neu kompiliert. Am 12.12.2026 bestätigte der Projektinhaber die vorgesehenen praktischen GOG-/Staging-Tests einschließlich Staging auf GOG 1.1.1. GOG Windows-CI und 202 eingebettete Payload-Dateien, Staging 44/44 automatisierte Tests, Kopierbutton im Spielersystem bestätigt. ScummVM 1.1.2 und seine GOG-Basis stammen unverändert aus dem bisherigen Release. Keine vollständige erneute Spiel-QA, keine neue Antivirus-, Nexus- oder Rechtefreigabe behauptet.

Die versionierten Ordner [GOG-v1.2.0](GOG-v1.2.0), [Staging-v1.2.0](Staging-v1.2.0/README.md) und [ScummVM-v1.1.2](ScummVM-v1.1.2/README.md) dokumentieren die aktuellen Komponenten. Der GOG-Build wurde vor der Veröffentlichung im damaligen Entwicklungsordner GOG-v1.1.1 erstellt; der vollständige Baum wurde byteidentisch als GOG-v1.2.0 übernommen. Die alten Pfade GOG-v1.1.1, ScummVM-v1.1.1 und historischen Quellordner bleiben erhalten. Die dortigen zeitgebundenen Entwicklungsangaben sind historische Buildnachweise; die aktuelle Freigabe steht hier und in [RELEASE_NOTES_v1.2.0.md](RELEASE_NOTES_v1.2.0.md).

[Vorherige Releases](../../releases)

## Hinweis

Inoffizielles, kostenloses, nichtkommerzielles Fanprojekt. Eine eigene unterstützte englische GOG-Version ist erforderlich. Keine vollständigen Originalspielmedien oder Spielstände enthalten. Alle Rechte am Originalspiel verbleiben bei den jeweiligen Rechteinhabern. Die Veröffentlichung behauptet keine Rechtefreigabe. Bei Sicherheitsmeldungen die Sicherheitssoftware nicht deaktivieren, sondern die genaue Erkennung und Prüfsumme zur Prüfung melden.
