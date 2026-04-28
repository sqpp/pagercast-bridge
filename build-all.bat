@echo off
setlocal EnableExtensions
cd /d "%~dp0"

rem Pure-Go static-ish builds (no GTK). Clear GO* so each build is explicit.
set "CGO_ENABLED=0"

if not exist bin mkdir bin

echo.
echo === Windows 386 ===
set "GOOS=windows"
set "GOARCH=386"
go build -trimpath -ldflags "-s -w" -o "bin\pagerbridge-windows-386.exe" ./cmd/pagerbridge || exit /b 1

echo.
echo === Windows amd64 ===
set "GOOS=windows"
set "GOARCH=amd64"
go build -trimpath -ldflags "-s -w" -o "bin\pagerbridge-windows-amd64.exe" ./cmd/pagerbridge || exit /b 1

echo.
echo === Linux amd64 ===
set "GOOS=linux"
set "GOARCH=amd64"
go build -trimpath -ldflags "-s -w" -o "bin\pagerbridge-linux-amd64" ./cmd/pagerbridge || exit /b 1

echo.
echo === Linux arm64 (aarch64 Pi OS) ===
set "GOOS=linux"
set "GOARCH=arm64"
go build -trimpath -ldflags "-s -w" -o "bin\pagerbridge-linux-arm64" ./cmd/pagerbridge || exit /b 1

echo.
echo === Linux arm GOARM=7 (32-bit Pi OS / armv7l) ===
set "GOOS=linux"
set "GOARCH=arm"
set "GOARM=7"
go build -trimpath -ldflags "-s -w" -o "bin\pagerbridge-linux-armv7" ./cmd/pagerbridge || exit /b 1

set "GOOS="
set "GOARCH="
set "GOARM="
set "CGO_ENABLED="

echo.
echo Done. Outputs:
dir /b bin\pagerbridge-* 2>nul
exit /b 0
