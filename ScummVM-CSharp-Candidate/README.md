# Harvester ScummVM – C#-RC1 Testkandidat

Nicht freigegebene, getrennte Implementierung des ScummVM-Konverters v1.1.1 mit Windows Forms und .NET Framework. Der aktuelle Spieler-Release bleibt unverändert. Kein Versuch, Sicherheitssoftware zu umgehen; eine mögliche Fehlalarm-Erkennung muss unabhängig durch die betroffenen Anbieter untersucht werden.

## Zweck und Grenzen

- Verwendet die englische GOG-Original-EXE ausschließlich als kopierte Erkennungsdatei.
- Liest die drei deutschen ISO-Abbilder, prüft XFILE-Grafiken, Übersetzungsdateien, SHA-256-Installationsnachweis und bei Untertiteln alle 98 ausgewählten FST-Positionen gegen die unveränderten v1.1.1-Manifeste.
- Erzeugt CD1/CD2/CD3 in einem separaten, neuen Zielordner. Kein Überschreiben vorhandener Zielordner, kein Transfer von Spielständen, kein Netzwerkzugriff oder Start fremder Programme.
- Prüft die geschriebenen Dateien nochmals bytebezogen per SHA-256. Windows-Reparse-Points (z. B. Junctions) sind in beteiligten Pfaden nicht zulässig. Die Unterstützung von Sonderpfaden und Netzlaufwerken ist nicht zugesichert.
- 11 px ist voreingestellt. Benötigt eine unterstützte englische GOG-Installation und die deutsche GOG-Fassung v1.1.1.
- Kein Originalspiel oder ursprüngliche Spiel-EXE enthalten. Kein Python als Laufzeitvoraussetzung; benötigt das reguläre .NET Framework auf Windows.

## Nachbau und QA

Der GitHub-Actions-Workflow `.github/workflows/test-scummvm-csharp.yml` kompiliert den C#-Kandidaten mit dem Windows-.NET-Framework-C#-Compiler und den byteidentischen, eingebetteten XML-Ressourcen aus ScummVM-v1.1.1. Der separate Testtreiber wird NICHT ausgeliefert. Die bisherigen 24 Python-Regressionstests laufen weiterhin als Referenz; zusätzliche synthetische ISO-Differenztests prüfen den neuen Kern. Der Workflow erstellt ausschließlich ein Testartefakt, keinen öffentlichen Release. Ein Ingame-Test des Kandidaten und eine unabhängige Sicherheitsprüfung stehen aus.

## Sicherheitshinweis

Die vorliegenden Antivirus-Meldungen sind nicht als Fehlalarm bestätigt. Weder eine neue Implementierung noch ein bestandener Funktionstest belegen eine Antivirus-Freigabe. Die Original-EXE des bisherigen Konverters sollte zur unabhängigen Analyse bei den meldenden Anbietern eingereicht werden. Sicherheitssoftware nicht deaktivieren. Die endgültige Veröffentlichung erfordert eine gesonderte Freigabe.
