# Harvester – Deutsche Fanübersetzung v1.1.0 (GOG/DOSBox)

Dies ist das Update der GOG-/DOSBox-Hauptversion. Die englische Originalvertonung bleibt erhalten.

## Neuerungen
- Umfangreiche sprachliche Überarbeitung der Spieltexte und Antwortoptionen, einschließlich Konsistenz und Dialoglayout.
- Neu bzw. verbessert übersetzte Grafiken, darunter relevante Notizen, Anleitungen und UI-Beschriftungen.
- Überarbeitete deutsche Videountertitel für 66 Sequenzen, in 10 und 11 Pixeln.
- Die beiden bislang englischsprachigen Antwortoptionen im Gespräch mit Steves Vater wurden ins Deutsche übersetzt (G029).

## Behobener Originalspielfehler (GOG/DOSBox)
- Bei Mr. Pottsdam werden nach Auswahl der Antwort zum Hochzeitsstreichholzbriefchen die vier zuvor fehlenden Dialogtexte nun korrekt angezeigt (P02).

## Installation und Kompatibilität
- Eine eigene unterstützte englische GOG-Installation unter Windows ist erforderlich. Das Update erzeugt eine **neue** deutsche Spielkopie; es überschreibt keine ältere Installation.
- Kein Python für Spieler erforderlich. Drei Startoptionen: ohne Videountertitel, 10 px oder 11 px.
- Die veröffentlichte Setup-EXE wird von GitHub Actions unter Windows aus dem freigegebenen Quellstand gebaut. Der lokal getestete G033b1-Kandidat ist die funktionale Referenz, nicht zwingend byteidentisch mit dem öffentlichen Build. Der Buildnachweis dokumentiert den tatsächlichen EXE-Hash.
- Neuinstallation, Spielstart, Dialogtexteingabe, Speichern/Laden und CD-Wechsel wurden vom Projektinhaber bestätigt. Alle 132 gerenderten Videovarianten entsprachen den Referenzprüfsummen.
- Der bisherige öffentliche ScummVM-Konverter v1.0.1 bleibt unverändert. Er ist mit dem bisherigen GOG-Installer v1.0.0 zu verwenden. Eine aktualisierte ScummVM-Version ist nicht Teil dieses Releases.

## Quellcode und Ressourcen
Der GOG-Quellstand einschließlich des bestehenden Windows-Bauprozesses, der Python-, C#- und Go-Quellen, Delta-, XML-, SRT-, Masken- und Planressourcen ist im Verzeichnis `GOG-v1.1.0` und als vollständiges Quellarchiv verfügbar. Keine vollständige Originalspielinstallation oder Original-CDs werden verteilt.

Die historischen technischen Kennzeichen der unveränderten Übersetzungsressourcen bleiben zur Wahrung der Prüfsummen erhalten. Das Fanprojekt ist inoffiziell und nichtkommerziell; alle Rechte am Originalspiel verbleiben bei den jeweiligen Rechteinhabern. Die Veröffentlichung ist keine urheberrechtliche Genehmigung.
