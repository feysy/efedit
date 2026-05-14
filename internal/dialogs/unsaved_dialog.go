package dialogs

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

// ShowUnsavedChangesDialog prompts the user to save, discard, or cancel
// when unsaved changes are present. onSave and onDiscard are called
// on the respective button clicks; Cancel simply closes the dialog.
func ShowUnsavedChangesDialog(window fyne.Window, onSave, onDiscard func()) {
	var d *dialog.CustomDialog

	label := widget.NewLabel("Do you want to save your changes?")
	label.Alignment = fyne.TextAlignCenter

	saveBtn := widget.NewButton("Save", func() {
		d.Hide()
		onSave()
	})
	saveBtn.Importance = widget.HighImportance

	dontSaveBtn := widget.NewButton("Don't Save", func() {
		d.Hide()
		onDiscard()
	})
	dontSaveBtn.Importance = widget.DangerImportance

	cancelBtn := widget.NewButton("Cancel", func() { d.Hide() })

	buttons := container.NewHBox(layout.NewSpacer(), saveBtn, dontSaveBtn, cancelBtn, layout.NewSpacer())
	content := container.NewVBox(label, buttons)

	d = dialog.NewCustomWithoutButtons("Unsaved Changes", content, window)
	d.Show()
}
