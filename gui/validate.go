package gui

import (
	"fmt"
	"strconv"
	"strings"
)

// ParseFloatRU разбирает вещественное число, допуская запятую как
// десятичный разделитель и обрезая пробелы по краям. Сообщения ошибок
// различают ошибку формата и ошибку диапазона (см. rangeMessage).
func ParseFloatRU(s string) (float64, error) {
	s = strings.TrimSpace(s)
	s = strings.ReplaceAll(s, ",", ".")
	if s == "" {
		return 0, fmt.Errorf("введите число")
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, fmt.Errorf("введите число")
	}
	return v, nil
}

// ParseIntRU разбирает целое число, обрезая пробелы по краям.
func ParseIntRU(s string) (int, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, fmt.Errorf("введите целое число")
	}
	v, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("введите целое число")
	}
	return v, nil
}

// rangeIntMessage формирует сообщение о диапазоне целого поля.
func rangeIntMessage(lo, hi int) string {
	return fmt.Sprintf("значение должно быть от %d до %d", lo, hi)
}
