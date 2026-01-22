# Ollama OCR

A powerful OCR (Optical Character Recognition) tool that extracts text from clipboard images using Ollama's vision models. Perfect for quickly converting screenshots of text, code, or documents into editable text.

## Features

- 🖼️ **Clipboard Integration**: Automatically extracts text from images in your clipboard
- ⌨️ **Global Hotkey**: Press `Alt + Shift + 5` to trigger OCR instantly
- 🤖 **Local AI Processing**: Uses Ollama's vision models for offline, private OCR
- 📊 **Smart Detection**: Automatically detects and preserves code formatting
- 🪟 **System Tray**: Runs in the background with a convenient system tray icon
- 🎯 **Accurate OCR**: Powered by advanced vision models like LLaVA
- 🔒 **Privacy-Focused**: All processing happens locally on your machine

## Prerequisites

Before using Ollama OCR, you need:

1. **Ollama** installed and running:
   - Download from [https://ollama.ai](https://ollama.ai)
   - Install a vision model (e.g., `llava`):
     ```bash
     ollama pull llava
     ```

2. **Go** 1.19 or later (only if building from source):
   - Download from [https://golang.org/dl/](https://golang.org/dl/)

## Installation

### Option 1: Build from Source

1. Clone the repository:
   ```bash
   git clone <repository-url>
   cd ollama-ocr
   ```

2. Build the application:
   ```bash
   # On Windows:
   build.bat

   # On Linux/macOS:
   task build
   ```

3. The executable will be created at `build/ollama-ocr.exe` (Windows) or `build/ollama-ocr` (Linux/macOS)

4. Add the executable to your PATH or create a shortcut for easy access

### Option 2: Download Pre-built Binary

Download the latest release for your platform from the [releases page](https://github.com/yourusername/ollama-ocr/releases).

## Configuration

The application uses the following environment variables:

- `OLLAMA_BASE_URL`: Ollama API endpoint (default: `http://localhost:11434`)
- `OLLAMA_OCR_MODEL`: Vision model to use (default: `llava`)

Example:
```bash
set OLLAMA_OCR_MODEL=llava:latest
ollama-ocr
```

## Usage

1. **Start the application** by running `ollama-ocr.exe`
   - It will start minimized in the system tray

2. **Capture an image** containing text:
   - Take a screenshot of text/code
   - Copy an image to clipboard (Ctrl+C)

3. **Trigger OCR** by pressing `Alt + Shift + 5`

4. **Paste the extracted text** anywhere (Ctrl+V)

The extracted text automatically replaces the clipboard content!

### System Tray Options

- Right-click the tray icon to access:
  - **Extract Text**: Manually trigger OCR
  - **Exit**: Quit the application

## How It Works

1. The tool monitors your clipboard for image data
2. When you press the hotkey, it checks if an image is in the clipboard
3. The image is sent to your local Ollama instance
4. A vision model (like LLaVA) analyzes the image and extracts text
5. The extracted text replaces the clipboard content
6. You can immediately paste the text anywhere

## Performance Tips

- **First run**: The first OCR might be slow as Ollama loads the model
- **Keep Ollama running**: For faster response times, keep Ollama running in the background
- **Model selection**:
  - `llava` (default): Good balance of speed and accuracy
  - `llava:13b`: Better accuracy, slower
  - `llava:34b`: Best accuracy, much slower

## Troubleshooting

### "Cannot connect to Ollama"

Make sure Ollama is running:
```bash
# Check if Ollama is running
curl http://localhost:11434/api/tags
```

### "No image found in clipboard"

- Ensure you've copied an image (not text) to the clipboard
- Try taking a screenshot: Windows Key + Shift + S, then Ctrl+C

### Hotkey not working

- Check if another application is using the same hotkey
- Try running as administrator (Windows)
- The hotkey is registered globally, so it works from any application

### Poor OCR results

- Try a higher resolution image
- Ensure text is clear and not blurry
- Consider using a larger vision model: `OLLAMA_OCR_MODEL=llava:13b`

## Development

### Project Structure

```
ollama-ocr/
├── cmd/ollama-ocr/          # Main application entry point
├── internal/
│   ├── clipboard/           # Clipboard handling (Windows)
│   ├── keyboard/            # Global hotkey registration
│   ├── ocr/                 # Ollama API integration
│   └── tray/                # System tray functionality
├── build.bat                # Windows build script
├── Taskfile.yml             # Task build tasks
└── README.md
```

### Building

```bash
# Install dependencies
go mod download

# Run tests
go test ./...

# Build for current platform
task build

# Build for Windows (cross-compile)
task build-windows
```

### Adding Custom Models

You can use any vision-capable model available in Ollama:

```bash
# Pull a different model
ollama pull llava:13b

# Use it with Ollama OCR
OLLAMA_OCR_MODEL=llava:13b ollama-ocr
```

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Run tests: `go test ./...`
5. Submit a pull request

## License

MIT License - see LICENSE file for details

## Acknowledgments

- [Ollama](https://ollama.ai) - For making local AI accessible
- [LLaVA](https://llava-vl.github.io) - Vision-language model
- [Go](https://golang.org/) - Programming language

## Support

If you encounter issues:
1. Check the troubleshooting section
2. Search existing issues on GitHub
3. Create a new issue with details about your problem

Happy OCR-ing! 🎉
