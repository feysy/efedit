package editor

import (
	"io"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
)

func (e *Editor) openFile(reader fyne.URIReadCloser) {
	defer reader.Close()
	data, err := io.ReadAll(reader)
	if err != nil {
		dialog.ShowError(err, e.window)
		return
	}
	e.entry.SetText(string(data))
	e.currentFile = reader.URI()
	e.setModified(false)
	e.resetUndo()
}

func (e *Editor) saveFile(writer fyne.URIWriteCloser) {
	defer writer.Close()
	_, err := writer.Write([]byte(e.entry.Text))
	if err != nil {
		dialog.ShowError(err, e.window)
		return
	}
	e.currentFile = writer.URI()
	e.setModified(false)
}

func (e *Editor) performSave(onSuccess func()) {
	if e.currentFile != nil {
		writer, err := storage.Writer(e.currentFile)
		if err != nil {
			dialog.ShowError(err, e.window)
			return
		}
		e.saveFile(writer)
		if onSuccess != nil {
			onSuccess()
		}
		return
	}
	e.performSaveAs(onSuccess)
}

func (e *Editor) performSaveAs(onSuccess func()) {
	dialog.ShowFileSave(func(writer fyne.URIWriteCloser, err error) {
		if err != nil {
			dialog.ShowError(err, e.window)
			return
		}
		if writer == nil {
			return
		}
		e.saveFile(writer)
		if onSuccess != nil {
			onSuccess()
		}
	}, e.window)
}
