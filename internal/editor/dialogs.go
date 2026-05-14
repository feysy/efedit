package editor

import (
	_ "embed"

	"fyne.io/fyne/v2"
	appDialogs "ycsoy.com/efedit/internal/dialogs"
)

//go:embed icon.svg
var iconSVG []byte

//go:embed icon.png
var iconPNG []byte

// AppIcon is the embedded application icon, kept here so the SVG file
// can remain alongside the editor package assets.
var AppIcon = fyne.NewStaticResource("icon.svg", iconSVG)

var AppIconPNG = fyne.NewStaticResource("icon.png", iconPNG)

// promptSaveIfModified checks for unsaved changes and, if present,
// asks the user what to do before proceeding with onSuccess.
func (e *Editor) promptSaveIfModified(onSuccess func()) {
	if !e.isModified {
		onSuccess()
		return
	}
	appDialogs.ShowUnsavedChangesDialog(
		e.window,
		func() { e.performSave(onSuccess) }, // Save
		onSuccess,                           // Don't Save
	)
}
