package dialogs

import (
	"fmt"
	"image/color"
	"os"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
	"github.com/flopp/go-findfont"
	"golang.org/x/image/font/sfnt"
)

// FontSettings holds the complete set of font-related preferences.
type FontSettings struct {
	Size       float32
	Bold       bool
	Italic     bool
	CustomFont fyne.Resource // nil means use the default theme font
}

// --- Font cache ---
// The scan starts eagerly at package init time so it runs in the background
// while the user is editing. By the time they open Format > Font the results
// are almost always ready. If the dialog is opened before the scan finishes,
// the list is populated asynchronously once the goroutine completes.

var (
	cachedFontMap   map[string]string
	cachedFontNames []string
	fontCacheOnce   sync.Once
	fontCacheDone   = make(chan struct{}) // closed when the scan is complete
)

func init() {
	// Kick off the font scan immediately in the background.
	go func() {
		fontCacheOnce.Do(func() {
			cachedFontMap, cachedFontNames = scanSystemFonts()
		})
		close(fontCacheDone)
	}()
}


// getSystemFontsAsync returns the cached font list via a callback. If the
// results are already available, onReady is called immediately. Otherwise
// it is called from a goroutine once the scan completes.
func getSystemFontsAsync(onReady func(map[string]string, []string)) {
	select {
	case <-fontCacheDone:
		// Already cached — call synchronously.
		onReady(cachedFontMap, cachedFontNames)
	default:
		// Still scanning — wait in a goroutine to avoid blocking the UI.
		go func() {
			<-fontCacheDone
			onReady(cachedFontMap, cachedFontNames)
		}()
	}
}

// maxFontFileSize is the upper limit (50 MB) for font files we are willing
// to read. Anything larger is skipped to guard against corrupt or
// malicious files consuming excessive memory.
const maxFontFileSize = 50 * 1024 * 1024

// isFontFileTooLarge returns true if the file at path exceeds maxFontFileSize.
func isFontFileTooLarge(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return true // treat unreadable files as too large
	}
	return info.Size() > maxFontFileSize
}

// scanSystemFonts does the actual disk I/O to discover installed fonts.
func scanSystemFonts() (fontMap map[string]string, fontNames []string) {
	fontMap = make(map[string]string)
	fontNames = []string{"Default"}

	for _, path := range findfont.List() {
		if isFontFileTooLarge(path) {
			continue
		}
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		f, err := sfnt.Parse(data)
		if err != nil {
			continue
		}
		name, err := f.Name(nil, sfnt.NameIDFamily)
		if err != nil {
			continue
		}
		if _, exists := fontMap[name]; !exists {
			fontMap[name] = path
			fontNames = append(fontNames, name)
		}
	}
	return
}

// --- Font dialog ---

// ShowFontDialog opens the Font Settings dialog. When the user clicks Apply,
// onApply is called with the chosen settings so the caller can decide how to
// commit them (e.g. update editor state and trigger a redraw).
func ShowFontDialog(window fyne.Window, current FontSettings, onApply func(FontSettings)) {
	// Temporary state – only passed to onApply when the user clicks Apply.
	temp := current

	previewText, preview := newFontPreview(temp)
	sizeLabel, slider, boldCheck, italicCheck := newFontStyleControls(&temp, previewText)

	// The font list and its data will be populated once the scan is ready.
	var fontMap map[string]string
	var fontNames []string

	fontList := widget.NewList(
		func() int { return len(fontNames) },
		func() fyne.CanvasObject { return widget.NewLabel("Template") },
		func(id widget.ListItemID, obj fyne.CanvasObject) {
			obj.(*widget.Label).SetText(fontNames[id])
		},
	)
	fontList.OnSelected = func(id widget.ListItemID) {
		name := fontNames[id]
		if name == "Default" {
			temp.CustomFont = nil
		} else {
			path := fontMap[name]
			if isFontFileTooLarge(path) {
				return
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return
			}
			temp.CustomFont = fyne.NewStaticResource(name, data)
		}
		previewText.FontSource = temp.CustomFont
		previewText.Refresh()
	}

	loadingLabel := widget.NewLabel("Loading fonts...")

	var d *dialog.CustomDialog

	applyBtn := widget.NewButton("Apply", func() {
		d.Hide()
		onApply(temp)
	})
	applyBtn.Importance = widget.HighImportance
	cancelBtn := widget.NewButton("Cancel", func() { d.Hide() })

	fontListScroll := container.NewScroll(fontList)
	fontListScroll.SetMinSize(fyne.NewSize(250, 200))
	fontListScroll.Hide()

	content := container.NewVBox(
		widget.NewLabel("Preview:"),
		preview,
		layout.NewSpacer(),
		widget.NewLabel("Font Family:"),
		loadingLabel,
		fontListScroll,
		layout.NewSpacer(),
		widget.NewLabel("Settings:"),
		container.NewHBox(boldCheck, italicCheck),
		slider,
		sizeLabel,
		layout.NewSpacer(),
		container.NewHBox(layout.NewSpacer(), applyBtn, cancelBtn),
	)

	d = dialog.NewCustomWithoutButtons("Font Settings", content, window)
	d.Resize(fyne.NewSize(450, 600))
	d.Show()

	// Populate the font list once the scan is ready (may be immediate).
	getSystemFontsAsync(func(fm map[string]string, fn []string) {
		fontMap = fm
		fontNames = fn
		loadingLabel.Hide()
		fontListScroll.Show()
		fontList.Refresh()
		preselectFont(fontList, fontNames, current.CustomFont)
	})
}

// --- UI builder helpers ---

// newFontPreview builds the white "Abc" preview area.
// Returns the canvas.Text node so callers can keep it updated.
func newFontPreview(s FontSettings) (*canvas.Text, fyne.CanvasObject) {
	txt := canvas.NewText("Abc", color.Black)
	txt.TextSize = s.Size
	txt.TextStyle = fyne.TextStyle{Bold: s.Bold, Italic: s.Italic}
	txt.FontSource = s.CustomFont
	txt.Alignment = fyne.TextAlignCenter

	bg := canvas.NewRectangle(color.White)
	bg.SetMinSize(fyne.NewSize(100, 80))

	return txt, container.NewStack(bg, container.NewCenter(txt))
}

// newFontStyleControls builds the Bold/Italic checkboxes and the size slider.
// It updates temp in-place and refreshes preview on every change.
func newFontStyleControls(temp *FontSettings, preview *canvas.Text) (
	sizeLabel *widget.Label,
	slider *widget.Slider,
	boldCheck *widget.Check,
	italicCheck *widget.Check,
) {
	sizeLabel = widget.NewLabel(fmt.Sprintf("Font Size: %.0f", temp.Size))

	const minFontSize = 4
	const maxFontSize = 100
	slider = widget.NewSlider(minFontSize, maxFontSize)
	slider.SetValue(float64(temp.Size))
	slider.OnChanged = func(v float64) {
		temp.Size = float32(v)
		sizeLabel.SetText(fmt.Sprintf("Font Size: %.0f", temp.Size))
		preview.TextSize = temp.Size
		preview.Refresh()
	}

	boldCheck = widget.NewCheck("Bold", func(b bool) {
		temp.Bold = b
		preview.TextStyle.Bold = b
		preview.Refresh()
	})
	boldCheck.SetChecked(temp.Bold)

	italicCheck = widget.NewCheck("Italic", func(b bool) {
		temp.Italic = b
		preview.TextStyle.Italic = b
		preview.Refresh()
	})
	italicCheck.SetChecked(temp.Italic)

	return
}

// preselectFont scrolls the list to the currently active font entry.
func preselectFont(list *widget.List, fontNames []string, current fyne.Resource) {
	for i, name := range fontNames {
		if (current == nil && name == "Default") || (current != nil && name == current.Name()) {
			list.Select(i)
			break
		}
	}
}
