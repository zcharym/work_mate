@echo off
setlocal enabledelayedexpansion

echo Building Ollama OCR Tool...
echo.

REM Check if Go is installed
go version >nul 2>&1
if %errorlevel% neq 0 (
    echo Error: Go is not installed or not in PATH
    echo Please install Go from https://golang.org/dl/
    exit /b 1
)

REM Create build directory
if not exist build mkdir build

REM Create assets directory in build folder (assets should be placed manually in build/assets)
if not exist build\assets mkdir build\assets

REM Set build flags
set LDFLAGS=-ldflags "-H=windowsgui -w -s"
set CLI_LDFLAGS=-ldflags "-w -s"

REM Build the system tray application
echo Building ollama-ocr.exe...
go build %LDFLAGS% -o build\ollama-ocr.exe cmd\ollama-ocr\main.go

if %errorlevel% neq 0 (
    echo Error: Build failed for ollama-ocr.exe
    exit /b 1
)

REM Build the CLI tool
echo Building workmate.exe...
go build %CLI_LDFLAGS% -o build\workmate.exe cmd\workmate-cli\main.go

if %errorlevel% neq 0 (
    echo Error: Build failed for workmate.exe
    exit /b 1
)

echo.
echo Build completed successfully!
echo.
echo The executables are available at:
echo   - build\ollama-ocr.exe (System tray application)
echo   - build\workmate.exe (CLI tool)
echo.
echo To install the applications for easy access:
echo   - Copy build\ollama-ocr.exe to a directory in your PATH
echo   - Copy build\workmate.exe to a directory in your PATH
PAUSE
