package editor

import (
	"fmt"
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

type Editor struct {
	app    fyne.App
	window fyne.Window
	entry  *widget.Entry

	currentFile fyne.URI
	isModified  bool

	undoItem     *fyne.MenuItem
	wordWrapItem *fyne.MenuItem

	fontSize   float32
	wordWrap   bool
	isBold     bool
	isItalic   bool
	customFont fyne.Resource
}

func NewEditor(a fyne.App) *Editor {
	return &Editor{app: a, fontSize: theme.TextSize()}
}

type editorTheme struct {
	fyne.Theme
	editor *Editor
}

func (m *editorTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	if name == theme.ColorNameInputBorder || name == theme.ColorNameFocus || name == theme.ColorNameInputBackground {
		return color.Transparent
	}
	return m.Theme.Color(name, variant)
}

func (m *editorTheme) Size(name fyne.ThemeSizeName) float32 {
	if name == theme.SizeNameText {
		return m.editor.fontSize
	}
	return m.Theme.Size(name)
}

func (m *editorTheme) Font(style fyne.TextStyle) fyne.Resource {
	if m.editor.customFont != nil {
		return m.editor.customFont
	}
	return m.Theme.Font(style)
}

func (e *Editor) updateTitle() {
	title := "Efedit"
	if e.currentFile != nil {
		title = fmt.Sprintf("Efedit - %s", e.currentFile.Name())
	}
	if e.isModified {
		title += "*"
	}
	e.window.SetTitle(title)
}

func (e *Editor) setModified(modified bool) {
	if e.isModified == modified {
		return
	}
	e.isModified = modified
	e.updateTitle()
}

func (e *Editor) resetUndo() {
	if e.undoItem != nil {
		e.undoItem.Disabled = true
		if e.window.MainMenu() != nil {
			e.window.MainMenu().Refresh()
		}
	}
}

func (e *Editor) resetZoom() {
	e.fontSize = theme.TextSize()
	e.updateTextStyle()
}

func (e *Editor) changeZoom(delta float32) {
	newSize := e.fontSize + delta
	if newSize >= 4 && newSize <= 100 {
		e.fontSize = newSize
		e.updateTextStyle()
	}
}

func (e *Editor) toggleWordWrap() {
	e.wordWrap = !e.wordWrap
	if e.wordWrap {
		e.entry.Wrapping = fyne.TextWrapWord
	} else {
		e.entry.Wrapping = fyne.TextWrapOff
	}
	if e.wordWrapItem != nil {
		if e.wordWrap {
			e.wordWrapItem.Icon = theme.CheckButtonCheckedIcon()
		} else {
			e.wordWrapItem.Icon = theme.CheckButtonIcon()
		}
		if e.window.MainMenu() != nil {
			e.window.MainMenu().Refresh()
		}
	}
	e.entry.Refresh()
}

func (e *Editor) updateTextStyle() {
	e.entry.TextStyle = fyne.TextStyle{
		Bold:   e.isBold,
		Italic: e.isItalic,
	}

	// Trigger a global theme refresh. This is the ony way to trigger font
	// to update if only font has changed
	e.app.Settings().SetTheme(e.app.Settings().Theme())
}

func (e *Editor) BuildUI() {
	e.window = e.app.NewWindow("Efedit")
	e.window.SetIcon(AppIconPNG)
	const DEFAULT_SIZE = 500
	e.window.Resize(fyne.Size{Height: DEFAULT_SIZE, Width: DEFAULT_SIZE})

	e.entry = widget.NewMultiLineEntry()
	e.entry.OnChanged = func(s string) {
		e.setModified(true)
		if e.undoItem != nil && e.undoItem.Disabled {
			e.undoItem.Disabled = false
			if e.window.MainMenu() != nil {
				e.window.MainMenu().Refresh()
			}
		}
	}

	e.window.SetCloseIntercept(func() {
		e.promptSaveIfModified(e.window.Close)
	})

	mainMenu := e.createMainMenu()
	e.window.SetMainMenu(mainMenu)

	overrideTheme := &editorTheme{Theme: theme.DefaultTheme(), editor: e}
	themedEntry := container.NewThemeOverride(e.entry, overrideTheme)
	content := container.NewBorder(nil, nil, nil, nil, themedEntry)
	e.window.SetContent(content)
}

func (e *Editor) ShowAndRun() {
	e.window.ShowAndRun()
}
