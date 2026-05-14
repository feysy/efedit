package dialogs

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
)

// ShowAboutDialog displays the application "About" dialog.
// icon is passed in rather than embedded here, since the asset lives
// alongside the editor package.
func ShowAboutDialog(window fyne.Window, icon fyne.Resource) {
	img := canvas.NewImageFromResource(icon)
	img.FillMode = canvas.ImageFillContain
	const DEFAULT_ICON_SIZE = 128
	img.SetMinSize(fyne.NewSize(DEFAULT_ICON_SIZE, DEFAULT_ICON_SIZE))

	titleText := canvas.NewText("Efedit", theme.Color(theme.ColorNameForeground))
	titleText.TextSize = 28
	titleText.TextStyle = fyne.TextStyle{Bold: true}
	titleText.Alignment = fyne.TextAlignCenter

	subtitleText := canvas.NewText("The Efedit Project", theme.Color(theme.ColorNameForeground))
	subtitleText.TextSize = 14
	subtitleText.Alignment = fyne.TextAlignCenter

	versionText := canvas.NewText("1.0.0", theme.Color(theme.ColorNameWarning))
	versionText.TextSize = 12
	versionText.TextStyle = fyne.TextStyle{Bold: true}
	versionText.Alignment = fyne.TextAlignCenter

	versionBox := container.NewCenter(
		container.NewStack(
			canvas.NewRectangle(theme.Color(theme.ColorNameHover)),
			container.NewPadded(versionText),
		),
	)

	content := container.NewVBox(
		layout.NewSpacer(),
		container.NewCenter(img),
		layout.NewSpacer(),
		titleText,
		subtitleText,
		layout.NewSpacer(),
		versionBox,
		layout.NewSpacer(),
	)

	d := dialog.NewCustom("About", "Close", content, window)
	d.Resize(fyne.NewSize(300, 350))
	d.Show()
}
