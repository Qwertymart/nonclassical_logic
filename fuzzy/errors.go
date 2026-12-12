// Package fuzzy реализует нечёткие величины геометрического типа:
// функцию принадлежности, α-срезы, интервальную арифметику,
// операции над величинами и сравнение.
//
// Величина задаётся параметрами (p, k_min, k_max) и рассматривается
// на дискретном носителе k ∈ {k_min, …, k_max}.
package fuzzy

import (
	"errors"
	"fmt"
)

// Пакетные ошибки (sentinel-ошибки), возвращаемые при нарушении
// ограничений на параметры. GUI превращает их в понятные сообщения.
var (
	// ErrInvalidP — параметр распределения p должен лежать в (0,1).
	ErrInvalidP = errors.New("параметр p должен лежать в (0,1)")

	// ErrInvalidSupport — носитель должен удовлетворять 0 <= kmin < kmax.
	ErrInvalidSupport = errors.New("должно выполняться 0 <= kmin < kmax")

	// ErrInvalidAlpha — уровень α должен лежать в (0,1].
	ErrInvalidAlpha = errors.New("уровень alpha должен лежать в (0,1]")

	// ErrDivisionByZeroInterval — деление на интервал, содержащий ноль.
	ErrDivisionByZeroInterval = errors.New("деление на интервал, содержащий ноль")
)

// DivisionError описывает невозможность деления на конкретном уровне α:
// делитель (интервал) на этом уровне содержит ноль. Реализует error,
// а также Unwrap — для использования с errors.Is.
type DivisionError struct {
	Alpha   float64  // уровень α, на котором возникла ошибка
	Divisor Interval // интервал-делитель, содержащий ноль
}

// Error возвращает русскоязычное сообщение с уровнем α и границами делителя.
func (e *DivisionError) Error() string {
	return fmt.Sprintf(
		"деление невозможно на уровне α = %.3f: интервал делителя [%.6f; %.6f] содержит ноль",
		e.Alpha, e.Divisor.Lo, e.Divisor.Hi)
}

// Unwrap возвращает sentinel-ошибку ErrDivisionByZeroInterval,
// что позволяет использовать errors.Is(err, ErrDivisionByZeroInterval).
func (e *DivisionError) Unwrap() error {
	return ErrDivisionByZeroInterval
}
