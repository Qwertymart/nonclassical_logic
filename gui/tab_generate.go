package gui

import (
	"strconv"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"fuzzygeo/generator"
)

// genTab хранит элементы вкладки «Генерация».
type genTab struct {
	a *App

	nEntry    *widget.Entry
	pminEntry *widget.Entry
	pmaxEntry *widget.Entry
	kminEntry *widget.Entry
	kmaxEntry *widget.Entry
	seedEntry *widget.Entry
	alpha     *SliderEntry

	table  *widget.Table
	stats  *widget.Label
	genBtn *widget.Button
}

// buildGenerateTab собирает вкладку «Генерация».
func (a *App) buildGenerateTab() fyne.CanvasObject {
	t := &genTab{a: a}

	// Ползунок порога α с пересчётом таблицы превью.
	t.alpha = NewSliderEntry(0.01, 1.00, 0.7, 0.01,
		func(v float64) { t.refreshPreview() },
		func(msg string) { a.SetStatus(msg, true) },
	)

	t.nEntry = widget.NewEntry()
	t.nEntry.SetText("200")
	t.pminEntry = widget.NewEntry()
	t.pminEntry.SetText("0.01")
	t.pmaxEntry = widget.NewEntry()
	t.pmaxEntry.SetText("0.99")
	t.kminEntry = widget.NewEntry()
	t.kminEntry.SetText("1")
	t.kmaxEntry = widget.NewEntry()
	t.kmaxEntry.SetText("50")
	t.seedEntry = widget.NewEntry()
	t.seedEntry.SetText("1")

	t.genBtn = widget.NewButton("Сгенерировать", t.onGenerate)

	t.table = widget.NewTable(
		func() (int, int) { return t.rows(), 6 },
		func() fyne.CanvasObject {
			return widget.NewLabel(" ")
		},
		func(id widget.TableCellID, obj fyne.CanvasObject) {
			t.setCell(id, obj.(*widget.Label))
		},
	)
	t.table.SetColumnWidth(0, 60)
	t.table.SetColumnWidth(1, 80)
	t.table.SetColumnWidth(2, 60)
	t.table.SetColumnWidth(3, 60)
	t.table.SetColumnWidth(4, 90)
	t.table.SetColumnWidth(5, 110)

	t.stats = widget.NewLabel("Набор не сгенерирован.")

	form := container.NewGridWithColumns(4,
		t.labeled("Количество N", t.nEntry),
		t.labeled("p min", t.pminEntry),
		t.labeled("p max", t.pmaxEntry),
		t.labeled("k min", t.kminEntry),
		t.labeled("k max", t.kmaxEntry),
		t.labeled("seed", t.seedEntry),
		t.labeled("порог α (превью)", t.alpha.Container()),
	)
	form.Resize(fyne.NewSize(700, 60))

	left := container.NewVBox(form, t.genBtn, t.stats)

	return container.NewBorder(nil, nil, left, nil, t.table)
}

func (t *genTab) labeled(text string, obj fyne.CanvasObject) fyne.CanvasObject {
	return container.NewVBox(widget.NewLabel(text), obj)
}

func (t *genTab) rows() int {
	if t.a.State.Items == nil {
		return 1 // заголовок
	}
	return len(t.a.State.Items) + 1
}

func (t *genTab) setCell(id widget.TableCellID, l *widget.Label) {
	if id.Row == 0 {
		headers := []string{"id", "p", "A", "B", "L(α)", "центр тяжести"}
		if id.Col < len(headers) {
			l.SetText(headers[id.Col])
			l.TextStyle = fyne.TextStyle{Bold: true}
		}
		return
	}
	items := t.a.State.Items
	if items == nil || id.Row-1 >= len(items) {
		l.SetText("")
		return
	}
	g := items[id.Row-1]
	alpha := t.alpha.Value()
	switch id.Col {
	case 0:
		l.SetText(strconv.Itoa(g.ID))
	case 1:
		l.SetText(trimFloat(g.P))
	case 2:
		l.SetText(strconv.Itoa(g.KMin))
	case 3:
		l.SetText(strconv.Itoa(g.KMax))
	case 4:
		if v, err := g.Length(alpha); err == nil {
			l.SetText(trimFloat(v))
		}
	case 5:
		l.SetText(trimFloat(g.Centroid()))
	}
	l.TextStyle = fyne.TextStyle{}
}

// refreshPreview обновляет таблицу и строку статистики при изменении α.
func (t *genTab) refreshPreview() {
	if t.a.State.Items == nil {
		return
	}
	t.table.Refresh()
	alpha := t.alpha.Value()
	var lsum, csum, mn, mx float64
	first := true
	for _, g := range t.a.State.Items {
		l, _ := g.Length(alpha)
		c := g.Centroid()
		lsum += l
		csum += c
		if first {
			mn, mx = l, l
			first = false
		} else {
			if l < mn {
				mn = l
			}
			if l > mx {
				mx = l
			}
		}
	}
	n := len(t.a.State.Items)
	t.stats.SetText("L(α): среднее " + trimFloat(lsum/float64(n)) +
		", min " + trimFloat(mn) + ", max " + trimFloat(mx) +
		"   |   центр: среднее " + trimFloat(csum/float64(n)))
}

// onGenerate обрабатывает нажатие «Сгенерировать».
func (t *genTab) onGenerate() {
	a := t.a
	cfg, err := t.readConfig()
	if err != nil {
		a.SetStatus(err.Error(), true)
		if a.State.Log != nil {
			a.State.Log.Warn("ошибка валидации генерации", "error", err.Error())
		}
		return
	}
	start := time.Now()
	items, err := generator.Generate(cfg)
	if err != nil {
		a.SetStatus(err.Error(), true)
		if a.State.Log != nil {
			a.State.Log.Warn("ошибка генерации", "error", err.Error())
		}
		return
	}
	a.State.Items = items
	// Сброс результатов кластеризации и операций.
	a.State.ClusterRes = nil
	a.State.OpResult = nil
	if a.plotsRefresh != nil {
		a.plotsRefresh()
	}
	a.SetStatus("Сгенерировано величин: "+strconv.Itoa(len(items)), false)
	if a.State.Log != nil {
		a.State.Log.Info("генерация набора",
			"n", len(items), "seed", cfg.Seed,
			"pmin", cfg.PMin, "pmax", cfg.PMax,
			"kmin", cfg.KMin, "kmax", cfg.KMax,
			"time_ms", time.Since(start).Milliseconds(),
		)
	}
	t.table.Refresh()
	t.refreshPreview()
}

// readConfig разбирает поля ввода в generator.Config.
func (t *genTab) readConfig() (generator.Config, error) {
	var cfg generator.Config
	var err error
	// Валидация с подсветкой полей.
	if cfg.N, err = parseIntField(t.nEntry, "N", 2, 1000); err != nil {
		return cfg, err
	}
	if cfg.PMin, err = parseFloatField(t.pminEntry, "pmin", 0.0001, 0.9999); err != nil {
		return cfg, err
	}
	if cfg.PMax, err = parseFloatField(t.pmaxEntry, "pmax", 0.0001, 0.9999); err != nil {
		return cfg, err
	}
	if cfg.PMin >= cfg.PMax {
		t.pmaxEntry.SetValidationError(strError("pmin должно быть меньше pmax"))
		return cfg, strError("pmin должно быть меньше pmax")
	}
	if cfg.KMin, err = parseIntField(t.kminEntry, "kmin", 0, 100000); err != nil {
		return cfg, err
	}
	if cfg.KMax, err = parseIntField(t.kmaxEntry, "kmax", 1, 100000); err != nil {
		return cfg, err
	}
	if cfg.KMax <= cfg.KMin {
		t.kmaxEntry.SetValidationError(strError("kmax должно быть больше kmin"))
		return cfg, strError("kmax должно быть больше kmin")
	}
	seed, err := parseIntField(t.seedEntry, "seed", 0, 1<<31)
	if err != nil {
		return cfg, err
	}
	cfg.Seed = int64(seed)
	return cfg, nil
}

func parseIntField(e *widget.Entry, name string, lo, hi int) (int, error) {
	v, err := ParseIntRU(e.Text)
	if err != nil {
		e.SetValidationError(strError("введите целое число"))
		return 0, strError("поле " + name + ": введите целое число")
	}
	if v < lo || v > hi {
		e.SetValidationError(strError(rangeIntMessage(lo, hi)))
		return 0, strError("поле " + name + ": " + rangeIntMessage(lo, hi))
	}
	e.SetValidationError(nil)
	return v, nil
}

func parseFloatField(e *widget.Entry, name string, lo, hi float64) (float64, error) {
	v, err := ParseFloatRU(e.Text)
	if err != nil {
		e.SetValidationError(strError("введите число"))
		return 0, strError("поле " + name + ": введите число")
	}
	if v < lo || v > hi {
		e.SetValidationError(strError(rangeMessage(lo, hi)))
		return 0, strError("поле " + name + ": " + rangeMessage(lo, hi))
	}
	e.SetValidationError(nil)
	return v, nil
}

func trimFloat(v float64) string {
	return strconv.FormatFloat(v, 'f', 4, 64)
}
