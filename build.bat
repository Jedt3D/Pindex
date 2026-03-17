@echo off
cd /d "%~dp0\src"

for /f "tokens=3 delims= " %%a in ('findstr "Version =" version.go') do set VERSION=%%~a
echo Building pindex v%VERSION%...

echo Running tests...
go test ./...
if errorlevel 1 goto :error

echo Building cross-platform binaries...
if not exist "..\dist" mkdir "..\dist"

set GOOS=darwin
set GOARCH=arm64
go build -o ..\dist\pindex-darwin-arm64 .
if errorlevel 1 goto :error

set GOOS=darwin
set GOARCH=amd64
go build -o ..\dist\pindex-darwin-amd64 .
if errorlevel 1 goto :error

set GOOS=linux
set GOARCH=amd64
go build -o ..\dist\pindex-linux-amd64 .
if errorlevel 1 goto :error

set GOOS=linux
set GOARCH=arm64
go build -o ..\dist\pindex-linux-arm64 .
if errorlevel 1 goto :error

set GOOS=windows
set GOARCH=amd64
go build -o ..\dist\pindex-windows-amd64.exe .
if errorlevel 1 goto :error

set GOOS=windows
set GOARCH=arm64
go build -o ..\dist\pindex-windows-arm64.exe .
if errorlevel 1 goto :error

echo Build complete: pindex v%VERSION%
dir ..\dist
goto :eof

:error
echo Build failed!
exit /b 1
