package main

import (
	"fyne.io/fyne/v2/app"
	"ycsoy.com/efedit/internal/editor"
)

func main() {
	fyneApp := app.New()
	fyneApp.SetIcon(editor.AppIconPNG)
	efEditor := editor.NewEditor(fyneApp)
	efEditor.BuildUI()
	efEditor.ShowAndRun()
}
