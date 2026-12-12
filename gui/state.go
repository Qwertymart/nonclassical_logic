// Package gui реализует графический интерфейс приложения на Fyne v2.
// GUI «тонкий»: он лишь читает состояние, вызывает библиотеки
// fuzzy, generator, cluster и отображает результаты. Все вычисления
// выполняются в библиотеках.
package gui

import (
	"io"
	"log/slog"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"fuzzygeo/cluster"
	"fuzzygeo/fuzzy"
)

// AppState — общее состояние приложения, разделяемое между вкладками.
type AppState struct {
	// Items — текущий набор нечётких величин.
	Items []fuzzy.Geometric

	// ClusterRes — последний результат кластеризации (nil, если нет).
	ClusterRes *cluster.Result

	// SelectRes — последний результат top-N отбора (nil, если нет).
	SelectRes *cluster.SelectResult

	// Операция: параметры и результат последнего вычисления.
	OpOp     fuzzy.Op
	OpX, OpY fuzzy.Geometric
	OpResult *fuzzy.Result

	// Журнал.
	Log     *slog.Logger
	LogPath string
	LogFile io.Closer
}

// App — корневая структура GUI. Содержит окно, состояние, строку статуса
// и ссылки на вкладки для межвкладочного управления.
type App struct {
	App    fyne.App
	Win    fyne.Window
	State  *AppState
	Tabs   *container.AppTabs
	Status *widget.Label

	// plotsRefresh перерисовывает вкладку «Графики» после изменения
	// набора или результатов кластеризации.
	plotsRefresh func()
	// clusterRefresh пересчитывает кластеризацию при движении ползунка α,
	// если кластеризация уже выполнялась.
	clusterRefresh func()
}

// SetStatus выводит сообщение в строку статуса. При isError сообщение
// окрашивается красным.
func (a *App) SetStatus(msg string, isError bool) {
	a.Status.Importance = widget.LowImportance
	if isError {
		a.Status.Importance = widget.DangerImportance
	}
	a.Status.SetText(msg)
}
