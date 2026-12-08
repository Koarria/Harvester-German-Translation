@echo off
setlocal
title Harvester GOG v1.1.1 - Lokaler Nachbau
powershell.exe -NoProfile -ExecutionPolicy Bypass -File "%~dp0Harvester_aus_Quellcode_bauen.ps1"
set "RESULT=%ERRORLEVEL%"
pause
exit /b %RESULT%
