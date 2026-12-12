package gui

import (
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"fuzzygeo/fuzzy"
)

// opsTab хранит элементы вкладки «Операции».
type opsTab struct {
	a *App

	xEntry  *widget.Entry
	yEntry  *widget.Entry
	opSel   *widget.Select
	alpha   *SliderEntry
	calcBtn *widget.Button
	output  *widget.Label
	image   *canvas.Image
}

// buildOpsTab собирает вкладку «Операции».
func (a *App) buildOpsTab() fyne.CanvasObject {
	t := &opsTab{a: a}
	t.xEntry = widget.NewEntry()
	t.xEntry.SetText("1")
	t.yEntry = widget.NewEntry()
	t.yEntry.SetText("2")
	t.opSel = widget.NewSelect([]string{"+ (сложение)", "- (вычитание)", "× (умножение)", "÷ (деление)"}, nil)
	t.opSel.PlaceHolder = "Выберите операцию"
	t.opSel.SetSelectedIndex(0)
	t.alpha = NewSliderEntry(0.01, 1.00, 0.7, 0.01, nil, func(msg string) { a.SetStatus(msg, true) })
	t.calcBtn = widget.NewButton("Вычислить", t.compute)
	t.output = widget.NewLabel("")
	t.output.Wrapping = fyne.TextWrapWord
	t.image = canvas.NewImageFromImage(emptyRGBA())
	t.image.FillMode = canvas.ImageFillContain

	form := container.NewGridWithColumns(4,
		t.labeled("Номер величины X", t.xEntry),
		t.labeled("Номер величины Y", t.yEntry),
		t.labeled("Операция", t.opSel),
		t.labeled("Уровень α", t.alpha.Container()),
	)
	top := container.NewVBox(form, t.calcBtn)

	left := container.NewVScroll(t.output)
	left.SetMinSize(fyne.NewSize(460, 300))

	content := container.NewBorder(top, nil, left, nil, t.image)
	return content
}

func (t *opsTab) labeled(text string, obj fyne.CanvasObject) fyne.CanvasObject {
	return container.NewVBox(widget.NewLabel(text), obj)
}

// compute обрабатывает нажатие «Вычислить».
func (t *opsTab) compute() {
	a := t.a
	items := a.State.Items
	if len(items) == 0 {
		a.SetStatus("Сначала сгенерируйте набор.", true)
		return
	}
	xIdx, err := parseIntField(t.xEntry, "X", 1, len(items))
	if err != nil {
		a.SetStatus(err.Error(), true)
		return
	}
	yIdx, err := parseIntField(t.yEntry, "Y", 1, len(items))
	if err != nil {
		a.SetStatus(err.Error(), true)
		return
	}
	x := items[xIdx-1]
	y := items[yIdx-1]
	op := fuzzy.Op(t.opSel.SelectedIndex())
	alpha := t.alpha.Value()

	start := time.Now()
	res, err := fuzzy.Apply(op, x, y)
	if err != nil {
		// Деление на интервал, содержащий ноль: понятное сообщение, WARN.
		t.output.SetText("Операция не выполнена: " + err.Error())
		t.image.Image = emptyRGBA()
		t.image.Refresh()
		a.State.OpResult = nil
		a.SetStatus("Деление невозможно: интервал делителя содержит ноль.", true)
		if a.State.Log != nil {
			a.State.Log.Warn("операция невозможна",
				"x", x.ID, "y", y.ID, "op", op.String(),
				"alpha", alpha, "error", err.Error())
		}
		return
	}

	a.State.OpOp = op
	a.State.OpX = x
	a.State.OpY = y
	a.State.OpResult = &res

	// Вывод результата.
	var s string
	s += "X " + op.String() + " Y при α = " + trimFloat(alpha) + "\n\n"
	// Срезы X, Y, результат.
	for _, row := range []struct {
		name string
		cut  fuzzy.Interval
	}{
		{"X", mustCut(x, alpha)},
		{"Y", mustCut(y, alpha)},
		{"результат", res.CutAt(alpha)},
	} {
		s += row.name + ": A=" + trimFloat(row.cut.Lo) + ", B=" + trimFloat(row.cut.Hi) +
			", L=" + trimFloat(row.cut.Len()) + "\n"
	}
	sup := res.Support()
	s += "Носитель результата (α=0.01): [" + trimFloat(sup.Lo) + "; " + trimFloat(sup.Hi) + "]\n"
	s += "Центр тяжести X: " + trimFloat(x.Centroid()) + "\n"
	s += "Центр тяжести Y: " + trimFloat(y.Centroid()) + "\n"
	s += "Центр тяжести результата (приближение): " + trimFloat(res.Centroid()) + "\n"

	// Сравнение.
	switch fuzzy.CompareByCentroid(x, y) {
	case fuzzy.Less:
		s += "Сравнение по центру тяжести: X < Y\n"
	case fuzzy.Greater:
		s += "Сравнение по центру тяжести: X > Y\n"
	default:
		s += "Сравнение по центру тяжести: X = Y\n"
	}
	d, derr := fuzzy.CompareDominance(x, y, alpha)
	if derr == nil {
		switch d {
		case fuzzy.XDominates:
			s += "α-доминирование: X доминирует Y\n"
		case fuzzy.YDominates:
			s += "α-доминирование: Y доминирует X\n"
		case fuzzy.Same:
			s += "α-доминирование: величины равны\n"
		default:
			s += "α-доминирование: величины несравнимы\n"
		}
	}
	t.output.SetText(s)

	t.image.Image = PlotOperation(x, y, &res, op)
	t.image.Refresh()
	a.SetStatus("Операция выполнена.", false)
	if a.State.Log != nil {
		a.State.Log.Info("операция",
			"x", x.ID, "y", y.ID, "op", op.String(),
			"alpha", alpha, "result", res.Centroid(),
			"time_ms", time.Since(start).Milliseconds())
	}
}

// mustCut возвращает срез или нулевой интервал при ошибке (не должно
// происходить при корректных α).
func mustCut(g fuzzy.Geometric, alpha float64) fuzzy.Interval {
	c, _ := g.Cut(alpha)
	return c
}
