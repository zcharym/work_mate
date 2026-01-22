# Quick Start Guide

## Installation Steps

### 1. Install Ollama
First, you need Ollama installed and running:

```bash
# Download from https://ollama.ai
# Then install a vision model:
ollama pull llava
```

### 2. Build the Application

```bash
# Run the build script
cd talus_workmate
./build.bat
```

### 3. Run It

```bash
# Start the application
./build/ollama-ocr.exe
```

The app will start minimized in the system tray (bottom-right corner).

## Usage

### Method 1: Using the Hotkey (Recommended)

1. **Take a screenshot** or copy an image with text to clipboard
2. **Press `Alt + Shift + 5`**
3. **Paste the extracted text** with `Ctrl + V`

### Method 2: Using System Tray

1. **Right-click** the system tray icon (blue circle with OCR)
2. **Click "Extract Text"**
3. **Paste the extracted text**

## Example Workflow

```
1. Screenshot code from a video tutorial
2. Copy to clipboard (Windows Key + Shift + S → Enter → Ctrl+C)
3. Press Alt+Shift+5
4. Switch to your editor
5. Paste (Ctrl+V)
```

## Troubleshooting

**App doesn't start?**
- Check if Ollama is running: `ollama list`
- Check if llava model is installed: `ollama pull llava`

**Hotkey not working?**
- Try running as Administrator
- Check if another app uses Alt+Shift+5
- Look for the system tray icon

**No text extracted?**
- Ensure your clipboard contains an image (not text)
- Try a clearer image with better contrast
- Check Ollama console for errors

## Customization

### Change Hotkey

Edit `cmd/ollama-ocr/main.go` line ~25:
```go
HotkeyNumber: 5, // Change to 1-9 for Alt+Shift+Number
```

Then rebuild:
```bash
./build.bat
```

### Change Ollama Model

Create a `.env` file:
```bash
OLLAMA_OCR_MODEL=llava:13b
```

Restart the app to apply changes.

## Uninstall

1. Close the app from system tray
2. Delete the `build/ollama-ocr.exe` file

That's it! 🚀
