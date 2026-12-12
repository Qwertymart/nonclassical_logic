package fuzzy

// Order — результат сравнения величин по центру тяжести.
type Order int

const (
	// Less — первая величина меньше второй.
	Less Order = -1
	// Equal — величины равны (в пределах допуска).
	Equal Order = 0
	// Greater — первая величина больше второй.
	Greater Order = 1
)

// CompareByCentroid сравнивает две величины по центру тяжести.
// При |c₁ - c₂| < 1e-9 величины считаются равными.
func CompareByCentroid(x, y Geometric) Order {
	dx := x.Centroid() - y.Centroid()
	const tol = 1e-9
	switch {
	case dx < -tol:
		return Less
	case dx > tol:
		return Greater
	default:
		return Equal
	}
}

// Dominance — результат α-доминирования величин на заданном уровне α.
type Dominance int

const (
	// Incomparable — на уровне α границы несравнимы.
	Incomparable Dominance = iota
	// XDominates — X доминирует Y на уровне α.
	XDominates
	// YDominates — Y доминирует X на уровне α.
	YDominates
	// Same — на уровне α срезы совпадают.
	Same
)

// CompareDominance сравнивает величины по α-доминированию на уровне α:
// X доминирует Y, если A_X ≥ A_Y и B_X ≥ B_Y. При совпадении срезов
// возвращается Same, при невозможности сравнить — Incomparable.
func CompareDominance(x, y Geometric, alpha float64) (Dominance, error) {
	cx, err := x.Cut(alpha)
	if err != nil {
		return Incomparable, err
	}
	cy, err := y.Cut(alpha)
	if err != nil {
		return Incomparable, err
	}
	const tol = 1e-9
	xGeY := cx.Lo >= cy.Lo-tol && cx.Hi >= cy.Hi-tol
	yGeX := cy.Lo >= cx.Lo-tol && cy.Hi >= cx.Hi-tol
	switch {
	case xGeY && yGeX:
		return Same, nil
	case xGeY:
		return XDominates, nil
	case yGeX:
		return YDominates, nil
	default:
		return Incomparable, nil
	}
}
