@echo off
setlocal
cd /d "%~dp0" || exit /b 1
set GOOS=windows
set GOARCH=amd64
set CGO_ENABLED=0
set GOTOOLCHAIN=local
set GOPROXY=off
set GOSUMDB=off
go build -trimpath -buildvcs=false -ldflags="-s -w -H=windowsgui" -o "..\Harvester_Staging_Setup.exe" .
if errorlevel 1 exit /b 1
echo Build erfolgreich.
