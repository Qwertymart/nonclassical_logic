package gui

import (
	"image"
	"image/png"
	"math"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/widget"
)

// PlotKind — тип графика на вкладке «Графики».
type PlotKind int

const (
	kindMembership PlotKind = iota
	kindCut
	kindCutsMany
	kindCentroids
)

// plotsTab хранит элементы вкладки «Графики».
type plotsTab struct {
	a *App

	kindSel   *widget.Select
	itemEntry *widget.Entry
	alpha     *SliderEntry
	consec    *SliderEntry
	image     *canvas.Image
	current   image.Image

	// Боксы параметров: показываются выборочно в зависимости от типа графика.
	itemBox, alphaBox, consecBox, paramBox *fyne.Container
}

// buildPlotsTab собирает вкладку «Графики».
func (a *App) buildPlotsTab() fyne.CanvasObject {
	t := &plotsTab{a: a}
	t.kindSel = widget.NewSelect([]string{
		"Функции принадлежности μ(k)",
		"α-срез одной величины",
		"α-срезы многих величин",
		"Центры тяжести",
	}, func(string) { t.updateParams(); t.render() })
	t.kindSel.PlaceHolder = "Выберите тип графика"
	t.kindSel.SetSelectedIndex(0)

	t.itemEntry = widget.NewEntry()
	t.itemEntry.SetText("1")
	t.itemEntry.OnChanged = func(string) { t.render() }

	t.alpha = NewSliderEntry(0.01, 1.00, 0.7, 0.01, func(float64) { t.render() }, func(string) {})
	t.consec = NewSliderEntry(1, 100, 20, 1, func(float64) { t.render() }, func(string) {})

	t.image = canvas.NewImageFromImage(image.NewRGBA(image.Rect(0, 0, 10, 10)))
	t.image.FillMode = canvas.ImageFillContain

	exportBtn := widget.NewButton("Экспорт PNG", t.exportPNG)

	// Боксы параметров, показываемые выборочно.
	itemLabel := widget.NewLabel("")
	t.itemBox = container.NewVBox(itemLabel, t.itemEntry)
	t.alphaBox = container.NewVBox(widget.NewLabel("Уровень α:"), t.alpha.Container())
	t.consecBox = container.NewVBox(widget.NewLabel("Показывать подряд:"), t.consec.Container())
	t.paramBox = container.NewVBox()

	controls := container.NewVBox(
		widget.NewLabel("Тип графика:"), t.kindSel,
		t.paramBox,
		exportBtn,
	)
	t.updateParams()

	side := container.NewVBox(controls)
	side.Resize(fyne.NewSize(340, 400))

	content := container.NewBorder(nil, nil, side, nil, t.image)

	// Задание колбэка перерисовки вкладки «Графики».
	a.plotsRefresh = t.render

	return content
}

// updateParams показывает только те параметры, которые нужны выбранному
// типу графика.
func (t *plotsTab) updateParams() {
	if t.paramBox == nil {
		return
	}
	t.paramBox.Objects = nil
	itemLabel := t.itemBox.Objects[0].(*widget.Label)
	switch t.kindSel.SelectedIndex() {
	case int(kindMembership):
		itemLabel.SetText("Номера величин (пусто — все, через запятую):")
		t.paramBox.Objects = []fyne.CanvasObject{t.itemBox, t.alphaBox}
	case int(kindCut):
		itemLabel.SetText("Номер величины:")
		t.paramBox.Objects = []fyne.CanvasObject{t.itemBox, t.alphaBox}
	case int(kindCutsMany):
		t.paramBox.Objects = []fyne.CanvasObject{t.alphaBox, t.consecBox}
	case int(kindCentroids):
		// Параметров не требуется.
	}
	t.paramBox.Refresh()
}

// labels возвращает метки кластеров, если кластеризация выполнена.
func (t *plotsTab) labels() []int {
	if t.a.State.ClusterRes != nil {
		return t.a.State.ClusterRes.Labels
	}
	return nil
}

// selectedIdx возвращает индекс выбранной величины (0..len-1) или -1,
// если номер не задан/невалиден (тогда рисуются все).
func (t *plotsTab) selectedIdx(len int) int {
	txt := strings.TrimSpace(t.itemEntry.Text)
	if txt == "" {
		return -1
	}
	v, err := ParseIntRU(txt)
	if err != nil || v < 1 || v > len {
		return -1
	}
	return v - 1
}

// selectedSet возвращает множество выбранных индексов величин (0..len-1)
// из списка номеров, разделённых запятой. Пустой/невалидный ввод даёт
// пустое множество (означает «нарисовать все»).
func (t *plotsTab) selectedSet(len int) map[int]bool {
	txt := strings.TrimSpace(t.itemEntry.Text)
	if txt == "" {
		return nil
	}
	sel := make(map[int]bool)
	for _, part := range strings.Split(txt, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		v, err := ParseIntRU(part)
		if err != nil || v < 1 || v > len {
			continue
		}
		sel[v-1] = true
	}
	return sel
}

// render перерисовывает выбранный график.
func (t *plotsTab) render() {
	items := t.a.State.Items
	if len(items) == 0 {
		t.a.SetStatus("Сначала сгенерируйте набор на вкладке «Генерация».", true)
		return
	}
	alpha := t.alpha.Value()
	labels := t.labels()

	var img image.Image
	switch t.kindSel.SelectedIndex() {
	case int(kindMembership):
		img = PlotMembership(items, t.selectedSet(len(items)), alpha, labels, nil)
	case int(kindCut):
		idx := t.selectedIdx(len(items))
		if idx < 0 {
			t.a.SetStatus("Укажите номер величины для α-среза.", true)
			return
		}
		img = PlotCut(items[idx], alpha)
	case int(kindCutsMany):
		img = PlotCutsMany(items, alpha, int(t.consec.Value()), labels)
	case int(kindCentroids):
		img = PlotCentroids(items, labels, nil, math.NaN())
	}
	t.current = img
	t.image.Image = img
	t.image.Refresh()
}

// exportPNG сохраняет текущий график в PNG через диалог.
func (t *plotsTab) exportPNG() {
	if t.current == nil {
		t.a.SetStatus("Нет графика для экспорта.", true)
		return
	}
	d := dialog.NewFileSave(func(w fyne.URIWriteCloser, err error) {
		if err != nil || w == nil {
			return
		}
		defer w.Close()
		if err := png.Encode(w, t.current); err != nil {
			t.a.SetStatus("Ошибка экспорта PNG: "+err.Error(), true)
			return
		}
		t.a.SetStatus("График сохранён: "+w.URI().Path(), false)
	}, t.a.Win)
	d.SetFileName("plot.png")
	d.SetFilter(storage.NewExtensionFileFilter([]string{".png"}))
	d.Show()
}
