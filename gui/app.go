package gui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"fuzzygeo/logx"
)

// Run запускает графический интерфейс приложения.
func Run() {
	a := app.New()
	w := a.NewWindow("Нечёткие величины геометрического типа — кластерный анализ")
	state := &AppState{
		LogPath: "log.txt",
	}
	gui := &App{
		App:    a,
		Win:    w,
		State:  state,
		Status: widget.NewLabel("Готово. Начните с вкладки «Генерация»."),
	}

	// Журнал.
	logger, closer, err := logx.New(state.LogPath)
	if err != nil {
		// Журнал — не критичен для запуска, но сообщим в статусе.
		gui.Status.SetText("Не удалось открыть журнал: " + err.Error())
	} else {
		state.Log = logger
		state.LogFile = closer
		logger.Info("запуск приложения")
	}

	// Шапка.
	header := widget.NewLabelWithStyle(
		"Нечёткие величины геометрического типа: представление, операции и кластерный анализ",
		fyne.TextAlignCenter, fyne.TextStyle{Bold: true})

	// Вкладки.
	gen := gui.buildGenerateTab()
	plots := gui.buildPlotsTab()
	ops := gui.buildOpsTab()
	clust := gui.buildClusterTab()
	lg := gui.buildLogTab()

	gui.Tabs = container.NewAppTabs(
		container.NewTabItem("Генерация", gen),
		container.NewTabItem("Графики", plots),
		container.NewTabItem("Операции", ops),
		container.NewTabItem("Кластеризация", clust),
		container.NewTabItem("Лог", lg),
	)

	// Шапка сверху, строка статуса снизу, вкладки заполняют середину.
	content := container.NewBorder(
		header,
		gui.Status,
		nil,
		nil,
		gui.Tabs,
	)

	w.SetContent(content)
	w.Resize(fyne.NewSize(1100, 760))
	w.ShowAndRun()
}

// SwitchTab переключает активную вкладку по индексу (0..5).
func (a *App) SwitchTab(i int) {
	if a.Tabs != nil && i >= 0 && i < len(a.Tabs.Items) {
		a.Tabs.SelectIndex(i)
	}
}
