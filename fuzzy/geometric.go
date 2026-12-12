package fuzzy

import (
	"math"
)

// Geometric — нечёткая величина геометрического типа (неизменяемая).
// Задаётся параметром распределения P и носителем [KMin, KMax].
// Все методы не изменяют величину; изменение достигается созданием
// нового значения.
type Geometric struct {
	ID   int     // идентификатор величины
	P    float64 // параметр распределения, 0 < P < 1
	KMin int     // левая граница носителя, >= 0
	KMax int     // правая граница носителя, > KMin
}

// NewGeometric создаёт величину с проверкой параметров. При неверных
// параметрах возвращается ошибка, а величина — нулевое значение.
func NewGeometric(id int, p float64, kMin, kMax int) (Geometric, error) {
	g := Geometric{ID: id, P: p, KMin: kMin, KMax: kMax}
	if err := g.Validate(); err != nil {
		return Geometric{}, err
	}
	return g, nil
}

// Validate проверяет ограничения на параметры величины.
func (g Geometric) Validate() error {
	if !(g.P > 0 && g.P < 1) {
		return ErrInvalidP
	}
	if !(g.KMin >= 0 && g.KMax > g.KMin) {
		return ErrInvalidSupport
	}
	return nil
}

// membershipDiscrete возвращает μ(k) на целочисленном узле носителя.
func (g Geometric) membershipDiscrete(k float64) float64 {
	if k < float64(g.KMin) || k > float64(g.KMax) {
		return 0
	}
	return math.Pow(1-g.P, k-float64(g.KMin))
}

// Membership возвращает μ(k) для вещественного k: на узлах носителя —
// точное значение, между целыми узлами — линейная интерполяция,
// вне носителя — ноль.
func (g Geometric) Membership(k float64) float64 {
	if k < float64(g.KMin) || k > float64(g.KMax) {
		return 0
	}
	lo := math.Floor(k)
	hi := math.Ceil(k)
	if lo == hi {
		return g.membershipDiscrete(lo)
	}
	// Линейная интерполяция между соседними узлами.
	ylo := g.membershipDiscrete(lo)
	yhi := g.membershipDiscrete(hi)
	t := k - lo
	return ylo + t*(yhi-ylo)
}

// Cut возвращает α-срез A_α = {k : μ(k) ≥ α} как интервал [A(α), B(α)].
// A(α) = k_min всегда. Для числовой устойчивости используется math.Log1p.
func (g Geometric) Cut(alpha float64) (Interval, error) {
	if err := g.Validate(); err != nil {
		return Interval{}, err
	}
	if alpha <= 0 || alpha > 1 {
		return Interval{}, ErrInvalidAlpha
	}
	lo := float64(g.KMin)
	var hi float64
	switch {
	case alpha >= 1:
		// Вырожденная точка: срез на всём носителе уже не требуется.
		hi = lo
	case alpha <= g.membershipDiscrete(float64(g.KMax)):
		// Срез на всём носителе.
		hi = float64(g.KMax)
	default:
		// B(α) = k_min + ln(α) / ln(1 - p).
		hi = float64(g.KMin) + math.Log(alpha)/math.Log1p(-g.P)
		if hi < lo {
			hi = lo
		}
		if hi > float64(g.KMax) {
			hi = float64(g.KMax)
		}
	}
	return Interval{Lo: lo, Hi: hi}, nil
}

// Length возвращает длину α-среза L(α) = B(α) - A(α).
func (g Geometric) Length(alpha float64) (float64, error) {
	c, err := g.Cut(alpha)
	if err != nil {
		return 0, err
	}
	return c.Len(), nil
}

// Centroid возвращает центр тяжести величины:
// c = Σ k·μ(k) / Σ μ(k) по k = k_min … k_max (прямое суммирование).
func (g Geometric) Centroid() float64 {
	var num, den float64
	for k := float64(g.KMin); k <= float64(g.KMax); k++ {
		m := g.membershipDiscrete(k)
		num += k * m
		den += m
	}
	if den == 0 {
		return 0
	}
	return num / den
}
