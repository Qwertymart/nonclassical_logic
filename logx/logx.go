// Package logx предоставляет журнал приложения на основе log/slog.
// Записи выводятся в текстовый файл (по умолчанию log.txt) в формате
//
//	time=... level=INFO msg=... key=value ...
//
// Файл открывается в режиме append, кодировка — UTF-8, метка времени —
// RFC 3339. Уровни: INFO, WARN, ERROR.
package logx

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
)

// New создаёт журнал, дописывающий записи в файл path (создаётся при
// необходимости). Возвращает логгер и закрывающую функцию (io.Closer).
// Метка времени записывается в формате RFC 3339.
func New(path string) (*slog.Logger, io.Closer, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return nil, nil, fmt.Errorf("открыть журнал %q: %w", path, err)
	}
	h := slog.NewTextHandler(f, &slog.HandlerOptions{
		Level: slog.LevelInfo,
		ReplaceAttr: func(_ []string, a slog.Attr) slog.Attr {
			if a.Key == slog.TimeKey {
				// RFC 3339 — формат по умолчанию для TextHandler.
				return a
			}
			return a
		},
	})
	return slog.New(h), f, nil
}

// ReadAll возвращает всё содержимое файла журнала path как строку.
func ReadAll(path string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// ErrFileMissing — файл журнала ещё не создан. Экспортируется для
// распознавания через errors.Is.
var ErrFileMissing = errors.New("файл журнала не существует")

// ReadAllIfExists возвращает содержимое журнала path, либо пустую строку
// и ErrFileMissing, если файл не существует.
func ReadAllIfExists(path string) (string, error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return "", ErrFileMissing
	}
	if err != nil {
		return "", err
	}
	return string(b), nil
}
