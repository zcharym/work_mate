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

REM Copy assets to build directory
if exist assets (
    echo Copying assets...
    if not exist build\assets mkdir build\assets
    copy /Y assets\*.* build\assets\ >nul 2>&1
)

REM Set build flags
set LDFLAGS=-ldflags "-H=windowsgui -w -s"

REM Build the application
echo Building ollama-ocr.exe...
go build %LDFLAGS% -o build\ollama-ocr.exe cmd\ollama-ocr\main.go

if %errorlevel% neq 0 (
    echo Error: Build failed
    exit /b 1
)

echo.
echo Build completed successfully!
echo.
echo The executable is available at: build\ollama-ocr.exe
echo.
echo To install the application for easy access:
echo   - Copy build\ollama-ocr.exe to a directory in your PATH
PAUSE
