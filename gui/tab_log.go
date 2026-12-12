package gui

import (
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"fuzzygeo/logx"
)

// logTab хранит элементы вкладки «Лог».
type logTab struct {
	a      *App
	text   *widget.RichText
	scroll *container.Scroll
}

// buildLogTab собирает вкладку «Лог».
func (a *App) buildLogTab() fyne.CanvasObject {
	t := &logTab{a: a}
	t.text = widget.NewRichText()
	t.text.Wrapping = fyne.TextWrapOff
	t.scroll = container.NewVScroll(t.text)
	t.scroll.SetMinSize(fyne.NewSize(1000, 500))

	refresh := widget.NewButton("Обновить", t.refresh)
	export := widget.NewButton("Экспорт журнала TXT", t.export)
	t.refresh()

	return container.NewBorder(
		container.NewHBox(refresh, export),
		nil, nil, nil,
		t.scroll,
	)
}

// refresh перечитывает журнал и отображает его с подсветкой уровней.
func (t *logTab) refresh() {
	content, err := logx.ReadAllIfExists(t.a.State.LogPath)
	if err != nil {
		t.text.ParseMarkdown("_Журнал ещё не создан: " + err.Error() + "_")
		t.text.Refresh()
		return
	}
	lines := strings.Split(content, "\n")
	t.text.Segments = t.text.Segments[:0]
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		var style widget.RichTextStyle
		switch {
		case strings.Contains(line, "level=ERROR"):
			style.ColorName = theme.ColorNameError
		case strings.Contains(line, "level=WARN"):
			style.ColorName = theme.ColorNameWarning
		}
		style.Inline = false
		t.text.Segments = append(t.text.Segments,
			&widget.TextSegment{Text: line, Style: style})
	}
	t.text.Refresh()
}

// export сохраняет журнал в TXT.
func (t *logTab) export() {
	content, err := logx.ReadAllIfExists(t.a.State.LogPath)
	if err != nil {
		t.a.SetStatus("Нечего экспортировать: журнал пуст.", true)
		return
	}
	d := dialog.NewFileSave(func(w fyne.URIWriteCloser, err error) {
		if err != nil || w == nil {
			return
		}
		defer w.Close()
		if _, err := w.Write([]byte(content)); err != nil {
			t.a.SetStatus("Ошибка экспорта: "+err.Error(), true)
			return
		}
		t.a.SetStatus("Журнал сохранён: "+w.URI().Path(), false)
	}, t.a.Win)
	d.SetFileName("log.txt")
	d.SetFilter(storage.NewExtensionFileFilter([]string{".txt"}))
	d.Show()
}
