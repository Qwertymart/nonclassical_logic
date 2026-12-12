// Package generator формирует набор нечётких величин геометрического типа
// с воспроизводимым результатом: один и тот же Config даёт побайтно
// одинаковый набор.
//
// Параметр распределения p каждой величины выбирается равномерно из
// [PMin, PMax]. Генератор случайных чисел всегда локальный
// (rand.New(rand.NewSource(Seed))), глобальный math/rand не используется.
package generator

import (
	"fmt"
	"math/rand"

	"fuzzygeo/fuzzy"
)

// Config — параметры генерации набора величин.
type Config struct {
	// N — количество величин, 2..1000, по умолчанию 200.
	N int
	// PMin, PMax — границы параметра p, 0 < PMin < PMax < 1.
	// По умолчанию 0.01 и 0.99.
	PMin, PMax float64
	// KMin, KMax — общий носитель величин: KMin >= 0, KMax > KMin.
	// По умолчанию 1 и 50.
	KMin, KMax int
	// Seed — начальное значение генератора, >= 0, по умолчанию 42.
	Seed int64
}

// FieldError — типизированная ошибка валидации поля конфигурации.
// Поле Field позволяет GUI подсветить нужное поле ввода.
type FieldError struct {
	Field string // имя поля, например "N"
	Err   error  // причина ошибки
}

// Error возвращает сообщение об ошибке.
func (e *FieldError) Error() string {
	return fmt.Sprintf("поле %s: %v", e.Field, e.Err)
}

// Unwrap позволяет использовать errors.Is/As с FieldError.
func (e *FieldError) Unwrap() error {
	return e.Err
}

// defaults применяет значения по умолчанию к незаданным полям.
// Seed со значением 0 трактуется как «не задан» и заменяется на 42
// (см. раздел «Допущения» в README).
func (c *Config) defaults() {
	if c.N == 0 {
		c.N = 200
	}
	if c.PMin == 0 {
		c.PMin = 0.01
	}
	if c.PMax == 0 {
		c.PMax = 0.99
	}
	if c.KMin == 0 && c.KMax == 0 {
		c.KMin = 1
		c.KMax = 50
	}
	if c.Seed == 0 {
		c.Seed = 42
	}
}

// Validate проверяет конфигурацию (после применения значений по умолчанию)
// и возвращает типизированную ошибку *FieldError.
func (c Config) Validate() error {
	c.defaults()
	if c.N < 2 || c.N > 1000 {
		return &FieldError{Field: "N", Err: fmt.Errorf("должно быть от 2 до 1000, получено %d", c.N)}
	}
	if !(c.PMin > 0 && c.PMax < 1 && c.PMin < c.PMax) {
		return &FieldError{Field: "p", Err: fmt.Errorf("должно выполняться 0 < pmin < pmax < 1")}
	}
	if c.KMin < 0 || c.KMax <= c.KMin {
		return &FieldError{Field: "k", Err: fmt.Errorf("должно выполняться 0 <= kmin < kmax")}
	}
	if c.Seed < 0 {
		return &FieldError{Field: "seed", Err: fmt.Errorf("seed должен быть >= 0")}
	}
	return nil
}

// Generate формирует набор из N величин. Идентификаторы присваиваются
// 1..N по порядку. Результат детерминирован при фиксированном Config.
func Generate(c Config) ([]fuzzy.Geometric, error) {
	c.defaults()
	if err := c.Validate(); err != nil {
		return nil, err
	}
	rng := rand.New(rand.NewSource(c.Seed))
	out := make([]fuzzy.Geometric, c.N)
	for i := 0; i < c.N; i++ {
		p := c.PMin + rng.Float64()*(c.PMax-c.PMin)
		g, err := fuzzy.NewGeometric(i+1, p, c.KMin, c.KMax)
		if err != nil {
			return nil, err
		}
		out[i] = g
	}
	return out, nil
}
