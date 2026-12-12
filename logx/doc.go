// Пакет logx предоставляет журнал приложения на основе log/slog.
// См. документацию пакета в logx.go.
package logx

// ExampleNew демонстрирует создание журнала и запись события.
func ExampleNew() {
	logger, closer, err := New("log.txt")
	if err != nil {
		return
	}
	defer closer.Close()
	logger.Info("пример записи", "key", "value")
	// Output:
}
