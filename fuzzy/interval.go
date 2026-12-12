package fuzzy

import (
	"math"
)

// Interval — замкнутый отрезок [Lo, Hi] вещественной прямой.
// Используется как α-срез и как элемент интервальной арифметики.
type Interval struct {
	Lo float64 // левая граница
	Hi float64 // правая граница
}

// Add — сумма интервалов: [a,b] + [c,d] = [a+c, b+d].
func (a Interval) Add(b Interval) Interval {
	return Interval{Lo: a.Lo + b.Lo, Hi: a.Hi + b.Hi}
}

// Sub — разность интервалов: [a,b] - [c,d] = [a-d, b-c].
func (a Interval) Sub(b Interval) Interval {
	return Interval{Lo: a.Lo - b.Hi, Hi: a.Hi - b.Lo}
}

// Mul — произведение интервалов: берутся все четыре попарных произведения
// границ и из них выбираются минимум и максимум.
func (a Interval) Mul(b Interval) Interval {
	prods := []float64{
		a.Lo * b.Lo,
		a.Lo * b.Hi,
		a.Hi * b.Lo,
		a.Hi * b.Hi,
	}
	mn, mx := prods[0], prods[0]
	for _, p := range prods[1:] {
		if p < mn {
			mn = p
		}
		if p > mx {
			mx = p
		}
	}
	return Interval{Lo: mn, Hi: mx}
}

// Div — деление интервалов: X / Y = X · [1/d, 1/c], только если 0 ∉ Y.
// Иначе возвращает DivisionError с указанием делителя.
func (a Interval) Div(b Interval) (Interval, error) {
	if b.Lo <= 0 && b.Hi >= 0 {
		return Interval{}, &DivisionError{Divisor: b}
	}
	inv := Interval{Lo: 1 / b.Hi, Hi: 1 / b.Lo}
	return a.Mul(inv), nil
}

// Len возвращает длину интервала Hi - Lo.
func (a Interval) Len() float64 {
	return a.Hi - a.Lo
}

// Contains проверяет, входит ли точка x в интервал [Lo, Hi].
func (a Interval) Contains(x float64) bool {
	return x >= a.Lo && x <= a.Hi
}

// Center возвращает середину интервала (вспомогательная функция).
func (a Interval) Center() float64 {
	return (a.Lo + a.Hi) / 2
}

// Clamp ограничивает число v отрезком [lo, hi].
func clamp(v, lo, hi float64) float64 {
	return math.Max(lo, math.Min(hi, v))
}
