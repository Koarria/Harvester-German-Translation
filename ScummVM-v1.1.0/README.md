# Harvester ScummVM Deutsch – Konverter v1.1.0

Eigenständiger Windows-Konverter für eine eigene englische Harvester-GOG-Installation und die separat installierte deutsche **GOG v1.1.0**. Die beiden XML-Manifeste stammen byteidentisch aus dem freigegebenen G033b1-Quellstand und dem öffentlichen GOG-v1.1.0-Commit `c936978229e7d62551f3adc14ad2a3342769b8fe`. Die Konvertierungslogik wurde unverändert aus G033b1 übernommen; nur Versionsanzeigen und Dokumentation wurden angepasst. Die ursprüngliche englische HARVEST.EXE dient ausschließlich der ScummVM-Spielerkennung. Keine Spielstände oder GOG-Dateien werden überschrieben. Keine Originalspielmedien sind enthalten.

## Nachbau und Prüfung

Windows, Python 3.13 x64, PyInstaller 6.22.3 (siehe `source/requirements-build.txt`). In diesem Verzeichnis `build.ps1` mit PowerShell ausführen. Es installiert die Build-Abhängigkeit, führt die vorhandenen Regressionstests aus und kompiliert den Konverter mit den bisherigen PyInstaller-Argumenten. `verify_package.py` prüft die enthaltenen zwei XML-Dateien, die benötigten Module, die Paketstruktur und die Prüfsummen. Kein Originalspiel ist für den Build erforderlich. Die EXE muss bei einer Neukompilierung nicht byteidentisch sein. Der konkrete CI-Buildnachweis und die SHA-256-Werte stehen beim gemeinsamen Release. Die Python-Quellen, beide XML-Dateien und die Build-Skripte sind vollständig enthalten. Ein Neubau ist kein Nachweis einer ESET-Freigabe.

## Bekannte Einschränkung

Die zwei in der ScummVM-Engine fest programmierten Vater-Antworten bleiben englisch. Keine Änderung der ScummVM-Engine. GOG v1.0.0 und der dazugehörige Konverter v1.0.1 bleiben im historischen Release. Kein vollständiger Spieldurchlauf wird behauptet. Inoffizielles nichtkommerzielles Fanprojekt.


`source/installer.py` dient ausschließlich als Referenz für einen vorhandenen Regressionstest zum GOG-Prüfnachweis. Diese Datei wird nicht in den ScummVM-Konverter eingebettet.
