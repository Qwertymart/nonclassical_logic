package gui

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/widget"

	"fuzzygeo/cluster"
	"fuzzygeo/fuzzy"
)

// clusterTab хранит элементы вкладки «Кластеризация».
type clusterTab struct {
	a *App

	critSel   *widget.Select
	alpha     *SliderEntry
	kEntry    *widget.Entry
	seedEntry *widget.Entry
	runBtn    *widget.Button
	info      *widget.Label
	band      *canvas.Image
	memb      *canvas.Image
	sumTable  *widget.Table
	belTable  *widget.Table
	selTable  *widget.Table
	report    *widget.Button

	// Отбор по порогу выбранного критерия.
	selEntry *widget.Entry
	selBtn   *widget.Button
	selInfo  *widget.Label
}

// buildClusterTab собирает вкладку «Кластеризация».
func (a *App) buildClusterTab() fyne.CanvasObject {
	t := &clusterTab{a: a}
	t.critSel = widget.NewSelect([]string{
		cluster.CriterionLength.String(),
		cluster.CriterionCentroid.String(),
		cluster.CriterionRight.String(),
	}, func(string) {})
	t.critSel.PlaceHolder = "Выберите критерий"
	t.critSel.SetSelectedIndex(0)
	t.alpha = NewSliderEntry(0.01, 1.00, 0.7, 0.01, func(float64) { t.onAlphaChanged() }, func(msg string) {})
	t.kEntry = widget.NewEntry()
	t.kEntry.SetText("3")
	t.seedEntry = widget.NewEntry()
	t.seedEntry.SetText("1")
	t.runBtn = widget.NewButton("Кластеризовать", func() { t.run(false) })
	t.info = widget.NewLabel("")
	t.info.Wrapping = fyne.TextWrapWord
	t.band = canvas.NewImageFromImage(emptyRGBA())
	t.band.FillMode = canvas.ImageFillContain
	t.memb = canvas.NewImageFromImage(emptyRGBA())
	t.memb.FillMode = canvas.ImageFillContain

	t.sumTable = newTable(5, t.setSumCell, 60, 90, 140, 140, 140)
	t.belTable = newTable(3, t.setBelCell, 100, 280, 100)
	t.selTable = newTable(2, t.setSelCell, 100, 280)

	t.selEntry = widget.NewEntry()
	t.selEntry.SetText("0.5")
	t.selBtn = widget.NewButton("Отобрать", func() { t.runSelect() })
	t.selInfo = widget.NewLabel("")
	t.selInfo.Wrapping = fyne.TextWrapWord

	t.report = widget.NewButton("Экспорт отчёта TXT", t.exportReport)

	params := container.NewGridWithColumns(4,
		t.labeled("Критерий", t.critSel),
		t.labeled("Уровень α", t.alpha.Container()),
		t.labeled("Число кластеров k", t.kEntry),
		t.labeled("Seed KMeans", t.seedEntry),
	)
	selRow := container.NewGridWithColumns(4,
		t.labeled("Критерий ≥ доля от max", t.selEntry),
		t.labeled("", t.selBtn),
		t.labeled("", t.selInfo),
		t.labeled("", widget.NewLabel("")),
	)
	top := container.NewVBox(params, selRow, container.NewHBox(t.runBtn, t.report), t.info)

	// Две колонки: полоса кластеров и функции принадлежности.
	plots := container.NewHSplit(t.band, t.memb)
	plots.SetOffset(0.5)

	tabs := container.NewAppTabs(
		container.NewTabItem("Сводка по кластерам", container.NewScroll(t.sumTable)),
		container.NewTabItem("Принадлежность", container.NewScroll(t.belTable)),
		container.NewTabItem("Отбор", container.NewScroll(t.selTable)),
	)
	// Таблицам отводим больше места, чем графикам.
	right := container.NewVSplit(plots, tabs)
	right.SetOffset(0.5)

	content := container.NewBorder(top, nil, nil, nil, right)

	// Колбэк автоматического пересчёта при движении ползунка α.
	a.clusterRefresh = t.onAlphaChanged
	return content
}

func (t *clusterTab) labeled(text string, obj fyne.CanvasObject) fyne.CanvasObject {
	return container.NewVBox(widget.NewLabel(text), obj)
}

// newTable создаёт таблицу с заголовком и заданными ширинами колонок.
func newTable(cols int, set func(id widget.TableCellID, l *widget.Label), widths ...float32) *widget.Table {
	tb := widget.NewTable(
		func() (int, int) { return 0, cols },
		func() fyne.CanvasObject { return widget.NewLabel(" ") },
		func(id widget.TableCellID, obj fyne.CanvasObject) {
			set(id, obj.(*widget.Label))
		},
	)
	for i, w := range widths {
		if i >= cols {
			break
		}
		tb.SetColumnWidth(i, w)
	}
	return tb
}

// criterion возвращает выбранный критерий.
func (t *clusterTab) criterion() cluster.Criterion {
	return cluster.Criterion(t.critSel.SelectedIndex())
}

// renderBand обновляет левый график вкладки: для критерия «центр тяжести»
// выводится график центров тяжести, для остальных — 1D-полоса кластеров.
// threshold — порог отбора F·Vmax; если NaN, линия порога не рисуется.
func (t *clusterTab) renderBand(res *cluster.Result, items []fuzzy.Geometric, rejected map[int]bool, threshold float64) {
	if res.Criterion == cluster.CriterionCentroid {
		t.band.Image = PlotCentroids(items, res.Labels, rejected, threshold)
	} else {
		t.band.Image = PlotClusterBand(res, rejected, threshold)
	}
	t.band.Refresh()
}

// onAlphaChanged автоматически пересчитывает кластеризацию при движении
// ползунка α, если кластеризация уже выполнялась.
func (t *clusterTab) onAlphaChanged() {
	if t.a.State.Items == nil || t.a.State.ClusterRes == nil {
		return
	}
	t.run(false)
}

// run выполняет кластеризацию (или пересчёт при auto==true).
func (t *clusterTab) run(auto bool) {
	a := t.a
	items := a.State.Items
	if len(items) < 2 {
		t.runBtn.Disable()
		a.SetStatus("Для кластеризации нужно минимум 2 величины.", true)
		return
	}
	t.runBtn.Enable()

	k, err := parseIntField(t.kEntry, "k", 2, 10)
	if err != nil {
		a.SetStatus(err.Error(), true)
		return
	}
	seed, err := parseIntField(t.seedEntry, "seed", 0, 1<<31)
	if err != nil {
		a.SetStatus(err.Error(), true)
		return
	}
	cfg := cluster.Config{
		Criterion: t.criterion(),
		Alpha:     t.alpha.Value(),
		K:         k,
		Seed:      int64(seed),
	}
	start := time.Now()
	res, err := cluster.Run(items, cfg)
	if err != nil {
		a.SetStatus(err.Error(), true)
		return
	}
	a.State.ClusterRes = &res

	if a.plotsRefresh != nil {
		a.plotsRefresh()
	}

	// Информация о результате.
	info := "Метод: KMeans (Ллойд), критерий: " + res.Criterion.String() +
		", α=" + trimFloat(res.Alpha) +
		", кластеров: " + strconv.Itoa(res.KUsed) + " (запрошено " + strconv.Itoa(res.KRequested) + ")" +
		", инерция: " + trimFloat(res.Inertia)
	for _, w := range res.Warnings {
		info += "\n⚠ " + w
	}
	t.info.SetText(info)

	t.renderBand(&res, items, nil, math.NaN())
	t.memb.Image = PlotMembership(items, nil, cfg.Alpha, res.Labels, nil)
	t.memb.Refresh()

	t.sumTable.Length = func() (int, int) { return res.KUsed + 1, 5 }
	t.sumTable.Refresh()
	t.belTable.Length = func() (int, int) { return len(items) + 1, 3 }
	t.belTable.Refresh()

	a.SetStatus("Кластеризация выполнена.", false)
	if a.State.Log != nil {
		a.State.Log.Info("кластеризация",
			"criterion", res.Criterion.String(), "alpha", res.Alpha,
			"k_requested", res.KRequested, "k_used", res.KUsed,
			"inertia", res.Inertia,
			"auto", auto, "time_ms", time.Since(start).Milliseconds())
	}
}

// runSelect выполняет отбор величин по доле от максимального значения
// выбранного критерия: остаются величины со значением критерия ≥ F·Vmax.
func (t *clusterTab) runSelect() {
	a := t.a
	items := a.State.Items
	if len(items) < 2 {
		a.SetStatus("Для отбора нужно минимум 2 величины.", true)
		return
	}

	f, err := ParseFloatRU(t.selEntry.Text)
	if err != nil || f <= 0 || f > 1 {
		a.SetStatus("Укажите долю f в интервале (0, 1].", true)
		return
	}
	cfg := cluster.SelectConfig{
		Criterion: t.criterion(),
		Alpha:     t.alpha.Value(),
		F:         f,
	}

	start := time.Now()
	res, err := cluster.SelectAbove(items, cfg)
	if err != nil {
		a.SetStatus(err.Error(), true)
		return
	}
	a.State.SelectRes = &res

	t.selInfo.SetText(res.Criterion.String() + " ≥ " + trimFloat(res.F) +
		"·max(" + trimFloat(res.Max) + ") = " + trimFloat(res.Min) +
		": отобрано " + strconv.Itoa(res.N) + " из " + strconv.Itoa(len(items)) +
		" при α=" + trimFloat(res.Alpha))
	t.selTable.Length = func() (int, int) { return len(res.Items) + 1, 2 }
	t.selTable.Refresh()

	// Отсечённые (не прошедшие отбор) закрашиваются серым на кластерных
	// графиках, прошедшие остаются в цветах кластеров.
	selected := make(map[int]bool, len(res.Items))
	for _, g := range res.Items {
		selected[g.ID] = true
	}
	rejected := make(map[int]bool)
	for _, g := range items {
		if !selected[g.ID] {
			rejected[g.ID] = true
		}
	}
	if a.State.ClusterRes != nil {
		t.renderBand(a.State.ClusterRes, items, rejected, res.Min)
		t.memb.Image = PlotMembership(items, nil, a.State.ClusterRes.Alpha, a.State.ClusterRes.Labels, rejected)
		t.memb.Refresh()
	}

	a.SetStatus("Отбор выполнен.", false)
	if a.State.Log != nil {
		a.State.Log.Info("отбор_по_доле_макс",
			"criterion", res.Criterion.String(), "alpha", res.Alpha,
			"f", res.F, "max", res.Max, "min", res.Min, "n", res.N,
			"total", len(items), "time_ms", time.Since(start).Milliseconds())
	}
}

// setSelCell заполняет ячейку таблицы отбора по порогу.
func (t *clusterTab) setSelCell(id widget.TableCellID, l *widget.Label) {
	res := t.a.State.SelectRes
	if id.Row == 0 {
		headers := []string{"id", "значение"}
		if id.Col < len(headers) {
			l.SetText(headers[id.Col])
			l.TextStyle = fyne.TextStyle{Bold: true}
		}
		return
	}
	if res == nil || id.Row-1 >= len(res.Items) {
		l.SetText("")
		return
	}
	i := id.Row - 1
	switch id.Col {
	case 0:
		l.SetText(strconv.Itoa(res.Items[i].ID))
	case 1:
		l.SetText(trimFloat(res.Values[i]))
	}
	l.TextStyle = fyne.TextStyle{}
}

// setSumCell заполняет ячейку таблицы сводки по кластерам.
func (t *clusterTab) setSumCell(id widget.TableCellID, l *widget.Label) {
	res := t.a.State.ClusterRes
	if id.Row == 0 {
		headers := []string{"№", "Размер", "min", "max", "среднее"}
		if id.Col < len(headers) {
			l.SetText(headers[id.Col])
			l.TextStyle = fyne.TextStyle{Bold: true}
		}
		return
	}
	if res == nil || id.Row-1 >= len(res.Summaries) {
		l.SetText("")
		return
	}
	s := res.Summaries[id.Row-1]
	switch id.Col {
	case 0:
		l.SetText(strconv.Itoa(id.Row - 1))
	case 1:
		l.SetText(strconv.Itoa(s.Size))
	case 2:
		l.SetText(trimFloat(s.Min))
	case 3:
		l.SetText(trimFloat(s.Max))
	case 4:
		l.SetText(trimFloat(s.Mean))
	}
	l.TextStyle = fyne.TextStyle{}
}

// setBelCell заполняет ячейку таблицы принадлежности.
func (t *clusterTab) setBelCell(id widget.TableCellID, l *widget.Label) {
	res := t.a.State.ClusterRes
	if id.Row == 0 {
		headers := []string{"id", "значение признака", "кластер"}
		if id.Col < len(headers) {
			l.SetText(headers[id.Col])
			l.TextStyle = fyne.TextStyle{Bold: true}
		}
		return
	}
	if res == nil || id.Row-1 >= len(res.Values) {
		l.SetText("")
		return
	}
	i := id.Row - 1
	switch id.Col {
	case 0:
		l.SetText(strconv.Itoa(res.IDs[i]))
	case 1:
		l.SetText(trimFloat(res.Values[i]))
	case 2:
		l.SetText(strconv.Itoa(res.Labels[i]))
	}
	l.TextStyle = fyne.TextStyle{}
}

// exportReport сохраняет отчёт кластеризации в TXT.
func (t *clusterTab) exportReport() {
	res := t.a.State.ClusterRes
	if res == nil {
		t.a.SetStatus("Сначала выполните кластеризацию.", true)
		return
	}
	var b strings.Builder
	b.WriteString("ОТЧЁТ ПО КЛАСТЕРИЗАЦИИ\n")
	b.WriteString("=====================\n")
	b.WriteString("Критерий: " + res.Criterion.String() + "\n")
	b.WriteString("Уровень α: " + trimFloat(res.Alpha) + "\n")
	b.WriteString("Запрошено кластеров: " + strconv.Itoa(res.KRequested) + "\n")
	b.WriteString("Использовано кластеров: " + strconv.Itoa(res.KUsed) + "\n")
	b.WriteString("Инерция: " + trimFloat(res.Inertia) + "\n")
	if len(res.Warnings) > 0 {
		b.WriteString("Предупреждения:\n")
		for _, w := range res.Warnings {
			b.WriteString("  - " + w + "\n")
		}
	}
	b.WriteString("\nСВОДКА ПО КЛАСТЕРАМ\n")
	b.WriteString("№\tРазмер\tmin\tmax\tсреднее\n")
	for i, s := range res.Summaries {
		fmt.Fprintf(&b, "%d\t%d\t%.4f\t%.4f\t%.4f\n", i, s.Size, s.Min, s.Max, s.Mean)
	}
	b.WriteString("\nПРИНАДЛЕЖНОСТЬ\n")
	b.WriteString("id\tзначение\tкластер\n")
	for i := range res.Values {
		fmt.Fprintf(&b, "%d\t%.4f\t%d\n", res.IDs[i], res.Values[i], res.Labels[i])
	}

	d := dialog.NewFileSave(func(w fyne.URIWriteCloser, err error) {
		if err != nil || w == nil {
			return
		}
		defer w.Close()
		if _, err := w.Write([]byte(b.String())); err != nil {
			t.a.SetStatus("Ошибка экспорта: "+err.Error(), true)
			return
		}
		t.a.SetStatus("Отчёт сохранён: "+w.URI().Path(), false)
	}, t.a.Win)
	d.SetFileName("cluster_report.txt")
	d.SetFilter(storage.NewExtensionFileFilter([]string{".txt"}))
	d.Show()
}
