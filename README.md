# Efedit

**Efedit** is a clean, lightweight desktop text editor built with **Go** and the [Fyne](https://fyne.io/) GUI toolkit.

> ℹ️ **Note**: This project was created as a hands-on learning project to explore Go programming, application structuring, and GUI development with Fyne.

---

## 🚀 Features

- 📄 **File Operations**: Open existing text files, save changes, "Save As", and intelligent close protection for unsaved edits.
- ✏️ **Text Editing**: Clean multi-line editor interface with undo support.
- 🎨 **Typography & Styling**:
  - Custom font picker using available system fonts (`go-findfont`).
  - Font size adjustment and zoom controls (Zoom In, Zoom Out, Reset Zoom).
  - Bold and Italic text style toggles.
- 📐 **View Options**: Toggle Word Wrap on demand.
- 🖥️ **Cross-Platform**: Operates on macOS, Linux, and Windows via Fyne.

---

## 🛠️ Requirements

- **Go**: `1.23` or later
- **Graphics Drivers / C Compiler**: Fyne requires CGO and graphics support (GCC/Clang on macOS/Linux, MinGW on Windows).

---

## 📦 Building & Running

### Run directly from source:

```bash
go run ./cmd/efedit
```

### Build executable binary:

```bash
go build -o efedit ./cmd/efedit
```

Then run the compiled binary:

```bash
./efedit
```

---

## 📂 Project Structure

```text
efedit/
├── cmd/
│   └── efedit/
│       └── main.go         # Application entry point & window launcher
├── internal/
│   ├── dialogs/
│   │   ├── about_dialog.go   # About information modal
│   │   ├── font_dialog.go    # System font selector & styling dialog
│   │   └── unsaved_dialog.go # Confirmation dialog for unsaved changes
│   └── editor/
│       ├── dialogs.go       # Dialog integration wrappers
│       ├── editor.go        # Main Editor state, theme override, and layout logic
│       ├── fileops.go       # File open and save logic
│       ├── icon.png / svg   # Application logo assets
│       └── menus.go         # Application main menu bar definitions
├── go.mod
└── go.sum
```

---

## 💡 Learning Highlights

- **Package Layout**: Structuring Go applications cleanly using `cmd/` for entry points and `internal/` for private application packages.
- **State & Event Handling**: Managing file modification state, unsaved prompts, menu bar actions, and keyboard shortcuts.
- **Fyne Customization**: Implementing custom `fyne.Theme` overrides for borderless editor widgets and dynamic runtime font switching.
