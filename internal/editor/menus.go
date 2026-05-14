package editor

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	appDialogs "ycsoy.com/efedit/internal/dialogs"
)

func (e *Editor) createMainMenu() *fyne.MainMenu {
	return fyne.NewMainMenu(
		e.createFileMenu(),
		e.createEditMenu(),
		e.createViewMenu(),
		e.createFormatMenu(),
		e.createHelpMenu(),
	)
}

func (e *Editor) createFileMenu() *fyne.Menu {
	newItem := fyne.NewMenuItem("New", func() {
		e.promptSaveIfModified(func() {
			e.entry.SetText("")
			e.currentFile = nil
			e.setModified(false)
			e.resetUndo()
		})
	})
	newItem.Shortcut = &desktop.CustomShortcut{KeyName: fyne.KeyN, Modifier: fyne.KeyModifierShortcutDefault}

	openItem := fyne.NewMenuItem("Open", func() {
		e.promptSaveIfModified(func() {
			dialog.ShowFileOpen(func(reader fyne.URIReadCloser, err error) {
				if err != nil {
					dialog.ShowError(err, e.window)
					return
				}
				if reader == nil {
					return
				}
				e.openFile(reader)
			}, e.window)
		})
	})
	openItem.Shortcut = &desktop.CustomShortcut{KeyName: fyne.KeyO, Modifier: fyne.KeyModifierShortcutDefault}

	saveItem := fyne.NewMenuItem("Save", func() {
		e.performSave(nil)
	})
	saveItem.Shortcut = &desktop.CustomShortcut{KeyName: fyne.KeyS, Modifier: fyne.KeyModifierShortcutDefault}

	saveAsItem := fyne.NewMenuItem("Save As...", func() {
		e.performSaveAs(nil)
	})
	saveAsItem.Shortcut = &desktop.CustomShortcut{KeyName: fyne.KeyS, Modifier: fyne.KeyModifierShortcutDefault | fyne.KeyModifierShift}

	quitItem := fyne.NewMenuItem("Quit", func() {
		e.promptSaveIfModified(e.app.Quit)
	})
	quitItem.Shortcut = &desktop.CustomShortcut{KeyName: fyne.KeyQ, Modifier: fyne.KeyModifierShortcutDefault}

	return fyne.NewMenu("File", newItem, openItem, saveItem, saveAsItem, fyne.NewMenuItemSeparator(), quitItem)
}

func (e *Editor) createEditMenu() *fyne.Menu {
	e.undoItem = fyne.NewMenuItem("Undo", func() {
		oldText := e.entry.Text
		e.entry.Undo()
		if e.entry.Text == oldText {
			e.undoItem.Disabled = true
			if e.window.MainMenu() != nil {
				e.window.MainMenu().Refresh()
			}
		}
	})
	e.undoItem.Shortcut = &fyne.ShortcutUndo{}
	e.undoItem.Disabled = true

	redoItem := fyne.NewMenuItem("Redo", func() {
		e.entry.Redo()
	})
	redoItem.Shortcut = &fyne.ShortcutRedo{}

	cutItem := fyne.NewMenuItem("Cut", func() {
		e.entry.TypedShortcut(&fyne.ShortcutCut{Clipboard: e.app.Clipboard()})
	})
	cutItem.Shortcut = &fyne.ShortcutCut{}

	copyItem := fyne.NewMenuItem("Copy", func() {
		e.app.Clipboard().SetContent(e.entry.SelectedText())
	})
	copyItem.Shortcut = &fyne.ShortcutCopy{}

	pasteItem := fyne.NewMenuItem("Paste", func() {
		e.entry.TypedShortcut(&fyne.ShortcutPaste{Clipboard: e.app.Clipboard()})
	})
	pasteItem.Shortcut = &fyne.ShortcutPaste{}

	return fyne.NewMenu("Edit",
		e.undoItem,
		redoItem,
		fyne.NewMenuItemSeparator(),
		cutItem,
		copyItem,
		pasteItem,
	)
}

func (e *Editor) createViewMenu() *fyne.Menu {
	const ZOOM_SIZE = 2
	zoomInItem := fyne.NewMenuItem("Zoom-in", func() {
		e.changeZoom(ZOOM_SIZE)
	})
	zoomInItem.Shortcut = &desktop.CustomShortcut{KeyName: fyne.Key9, Modifier: fyne.KeyModifierShortcutDefault}

	zoomOutItem := fyne.NewMenuItem("Zoom-out", func() {
		e.changeZoom(-ZOOM_SIZE)
	})
	zoomOutItem.Shortcut = &desktop.CustomShortcut{KeyName: fyne.Key8, Modifier: fyne.KeyModifierShortcutDefault}

	resetZoomItem := fyne.NewMenuItem("Reset Zoom", func() {
		e.resetZoom()
	})
	resetZoomItem.Shortcut = &desktop.CustomShortcut{KeyName: fyne.Key0, Modifier: fyne.KeyModifierShortcutDefault}

	return fyne.NewMenu("View", zoomInItem, zoomOutItem, fyne.NewMenuItemSeparator(), resetZoomItem)
}

func (e *Editor) createFormatMenu() *fyne.Menu {
	e.wordWrapItem = fyne.NewMenuItem("Word Wrap", func() {
		e.toggleWordWrap()
	})
	if e.wordWrap {
		e.wordWrapItem.Icon = theme.CheckButtonCheckedIcon()
	} else {
		e.wordWrapItem.Icon = theme.CheckButtonIcon()
	}

	return fyne.NewMenu("Format",
		e.wordWrapItem,
		fyne.NewMenuItem("Font...", func() {
			current := appDialogs.FontSettings{
				Size:       e.fontSize,
				Bold:       e.isBold,
				Italic:     e.isItalic,
				CustomFont: e.customFont,
			}
			appDialogs.ShowFontDialog(e.window, current, func(s appDialogs.FontSettings) {
				e.fontSize = s.Size
				e.isBold = s.Bold
				e.isItalic = s.Italic
				e.customFont = s.CustomFont
				e.updateTextStyle()
			})
		}),
	)
}

func (e *Editor) createHelpMenu() *fyne.Menu {
	return fyne.NewMenu("Help",
		fyne.NewMenuItem("About", func() {
			appDialogs.ShowAboutDialog(e.window, AppIcon)
		}),
	)
}
