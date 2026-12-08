# ScummVM-Konverter v1.1.2 – C#-Version

**GOG / DOSBox bleibt v1.1.1.** [GOG-Hauptversion und Übersetzungsressourcen herunterladen](https://github.com/Koarria/Harvester-German-Translation/releases/tag/v1.1.1). Dieses Release aktualisiert ausschließlich den ScummVM-Konverter.

## Änderungen

- C# / Windows Forms statt Python / PyInstaller; reguläre Windows-.NET-Framework-Laufzeit.
- Unveränderte G038b-Übersetzungsressourcen und XML-Manifeste. Die drei Untertitelmodi und die 11-px-Voreinstellung bleiben erhalten.
- ISO-, XFILE-, SHA-256- und Installationsnachweis-Prüfungen beibehalten; zusätzlich wird jede extrahierte Datei nach dem Schreiben per SHA-256 geprüft.
- Keine Änderung an der englischen GOG-Installation, deutschen GOG-Kopie oder vorhandenen Spielständen. Keine Ausführung der kopierten Original-HARVEST.EXE.
- Strengere Windows-Pfadprüfung: keine Junctions/Reparse-Points; Netzlaufwerke und Sonderpfade nicht separat getestet.

## Freigabe und Buildnachweis

Die veröffentlichte EXE ist exakt der in GOG/ScummVM praktisch geprüfte C#-RC1. Sie wird **nicht neu kompiliert**; nur der externe Dateiname und das ZIP wurden für v1.1.2 angepasst. Deshalb zeigt die EXE intern noch „C#-RC1 (v1.1.1)“.

- [Exakter C#-Buildcommit](https://github.com/Koarria/Harvester-German-Translation/tree/b8dcf0ac30220135528ed301668166e6f821a716/ScummVM-CSharp-Candidate)
- [Erfolgreicher Windows-Build und Tests](https://github.com/Koarria/Harvester-German-Translation/actions/runs/48049783006): 24 bisherige Python-Regressionstests, 37 zusätzliche C#-Prüffälle, EXE-Selbsttest; synthetische ISO-Differenztests für alle drei Modi.
- EXE-SHA-256: `680e354c11f8f84ac7c796d3781689ef3cd95efa38f46186de233e24f9456e73`.
- Praktischer Test des Projektinhabers am 08.12.2026: Ordnerauswahl, Konvertierung, Spielstart, Speichern/Laden, Videos und Grafiken erfolgreich. Kein vollständiger Spieldurchlauf oder separater Test aller Untertitelmodi behauptet.

## Offene Antivirus-Bewertung

[VirusTotal-Bericht](https://www.virustotal.com/gui/file/680e354c11f8f84ac7c796d3781689ef3cd95efa38f46186de233e24f9456e73) der veröffentlichten EXE: laut Prüfung des Projektinhabers am 08.12.2026 **2 von 69** Erkennungen (Microsoft `Trojan:Win32/Wacatac.B!ml`, SecureAge `Malicious`). Eine Fehlalarm- oder Antivirus-Freigabe ist nicht bestätigt. Veröffentlichung auf ausdrückliche Freigabe des Projektinhabers vor Abschluss der Anbieterprüfung. Sicherheitssoftware nicht deaktivieren; bei einer Erkennung nicht ausführen und die Datei zur unabhängigen Prüfung beim Anbieter einreichen.

## Installation und Quellen

Die aktuelle deutsche GOG-Fassung v1.1.1 und eine eigene englische GOG-Installation werden benötigt. ZIP entpacken, Konverter starten, drei Ordner und Untertitelmodus wählen, neue Spielkopie erstellen und in ScummVM hinzufügen. Windows mit .NET Framework erforderlich. Python nur für den Quellcode-Nachbau und die Regressionstests. Das Source-ZIP enthält alle zum Nachbau und zu den synthetischen Tests benötigten Projektquellen und XML-Daten. Keine Originalspielmedien oder Spielstände.

[Historischer Python-Konverter v1.1.1 und GOG v1.1.1](https://github.com/Koarria/Harvester-German-Translation/releases/tag/v1.1.1) bleiben unverändert verfügbar.
