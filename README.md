# 1p-cli 🏴‍☠️

Watch One Piece anime episodes right from your terminal! 🎥🍥

Now powered by **Go** for a lightning-fast, zero-dependency, single-binary experience. The episode data is embedded right inside the executable, so you don't even need to keep `episodes.json` in the same directory!

## Features ✨
- 🖥️ **Interactive TUI**: Easy scrolling and menu navigation using `Arrow Keys` or `W/S`.
- 🔍 **Instant Search**: Press `/` in any menu to filter options in real-time.
- 🎬 **Smart Actions**: Play links directly in VLC, open them in your web browser, view the URL, or copy it to your clipboard.
- 📦 **Embedded Database**: No extra files to manage—everything is compiled into a single executable.

---

## Installation & Running 🚀

### For Windows (Standalone Binary)
Simply run the pre-built binary:
```powershell
.\1p-cli.exe
```

### Build from Source 🛠️
If you want to build or run the tool yourself, make sure you have [Go](https://go.dev/) installed:

1. Clone the repository:
   ```bash
   git clone https://github.com/0xvish/1p-cli
   cd 1p-cli
   ```
2. Build the optimized standalone binary:
   - **Windows**:
     ```powershell
     go build -ldflags="-s -w" -o 1p-cli.exe .
     ```
   - **macOS / Linux**:
     ```bash
     go build -ldflags="-s -w" -o 1p-cli .
     ```
3. Run the binary!
