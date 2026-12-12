package gui

import (
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// SliderEntry объединяет поле ввода, ползунок и кнопку сброса «⟲»,
// синхронизированные между собой. Ползунок не выходит за диапазон
// [Min, Max]; поле проверяется отдельно. При неверном значении поле
// подсвечивается, вычисление не запускается.
type SliderEntry struct {
	Entry   *widget.Entry
	Slider  *widget.Slider
	Reset   *widget.Button
	Min     float64
	Max     float64
	Default float64
	Step    float64

	value float64
	// onValid вызывается при вводе корректного значения.
	onValid func(v float64)
	// onInvalid вызывается при вводе некорректного значения.
	onInvalid func(msg string)
	guard     bool // защита от рекурсивной синхронизации
}

// NewSliderEntry создаёт виджет с заданным диапазоном, шагом и значением
// по умолчанию.
func NewSliderEntry(min, max, def, step float64, onValid func(float64), onInvalid func(string)) *SliderEntry {
	se := &SliderEntry{
		Min:       min,
		Max:       max,
		Default:   def,
		Step:      step,
		value:     def,
		onValid:   onValid,
		onInvalid: onInvalid,
	}
	se.Entry = widget.NewEntry()
	se.Entry.SetText(formatNum(def))
	se.Slider = widget.NewSlider(min, max)
	se.Slider.Step = step
	se.Slider.SetValue(def)
	se.Reset = widget.NewButton("⟲", func() {
		se.Set(def)
	})

	se.Entry.OnChanged = func(s string) {
		if se.guard {
			return
		}
		se.applyText(s)
	}
	se.Slider.OnChanged = func(v float64) {
		if se.guard {
			return
		}
		se.guard = true
		se.value = v
		se.Entry.SetText(formatNum(v))
		se.Entry.SetValidationError(nil)
		se.guard = false
		if se.onValid != nil {
			se.onValid(v)
		}
	}
	return se
}

// applyText разбирает введённый текст, синхронизирует ползунок и
// вызывает колбэки.
func (se *SliderEntry) applyText(s string) {
	v, err := ParseFloatRU(s)
	if err != nil {
		se.markInvalid("введите число")
		return
	}
	if v < se.Min || v > se.Max {
		se.markInvalid(rangeMessage(se.Min, se.Max))
		return
	}
	se.guard = true
	se.Entry.SetValidationError(nil)
	se.Slider.SetValue(v)
	se.guard = false
	se.value = v
	if se.onValid != nil {
		se.onValid(v)
	}
}

func (se *SliderEntry) markInvalid(msg string) {
	se.Entry.SetValidationError(strError(msg))
	if se.onInvalid != nil {
		se.onInvalid(msg)
	}
}

// Set программно устанавливает значение виджета.
func (se *SliderEntry) Set(v float64) {
	if v < se.Min {
		v = se.Min
	}
	if v > se.Max {
		v = se.Max
	}
	se.guard = true
	se.Entry.SetText(formatNum(v))
	se.Slider.SetValue(v)
	se.Entry.SetValidationError(nil)
	se.guard = false
	se.value = v
	if se.onValid != nil {
		se.onValid(v)
	}
}

// Value возвращает текущее корректное значение виджета.
func (se *SliderEntry) Value() float64 {
	return se.value
}

// Container собирает элементы виджета в вертикальную раскладку:
// в первой строке поле ввода и кнопка сброса, под ними — ползунок,
// растянутый на всю ширину (VBox fill). Важно: нельзя использовать
// fyne.NewContainer — это StackLayout, элементы накладываются друг на
// друга и ползунок не двигается.
func (se *SliderEntry) Container() *fyne.Container {
	return container.NewVBox(
		container.NewHBox(se.Entry, se.Reset),
		se.Slider,
	)
}

// strError оборачивает сообщение в ошибку для SetValidationError.
type strError string

func (s strError) Error() string { return string(s) }

// formatNum форматирует число, используя точку как разделитель.
func formatNum(v float64) string {
	return strconv.FormatFloat(v, 'f', -1, 64)
}

// rangeMessage формирует сообщение о допустимом диапазоне.
func rangeMessage(lo, hi float64) string {
	return "значение должно быть от " + formatNum(lo) + " до " + formatNum(hi)
}
