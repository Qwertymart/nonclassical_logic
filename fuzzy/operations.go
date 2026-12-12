package fuzzy

// Op — вид операции над нечёткими величинами.
type Op int

const (
	// OpAdd — сложение.
	OpAdd Op = iota
	// OpSub — вычитание.
	OpSub
	// OpMul — умножение.
	OpMul
	// OpDiv — деление.
	OpDiv
)

// String возвращает символьное обозначение операции: "+", "-", "*", "/".
func (o Op) String() string {
	switch o {
	case OpAdd:
		return "+"
	case OpSub:
		return "-"
	case OpMul:
		return "*"
	case OpDiv:
		return "/"
	default:
		return "?"
	}
}

// FromGeometric строит Result из геометрической величины: срезы
// вычисляются на всех уровнях сетки α_i = i/100, i = 1..100.
func FromGeometric(g Geometric) (Result, error) {
	grid := AlphaGrid()
	r := Result{Alphas: grid, Cuts: make([]Interval, len(grid))}
	for i, a := range grid {
		c, err := g.Cut(a)
		if err != nil {
			return Result{}, err
		}
		r.Cuts[i] = c
	}
	return r, nil
}

// Apply выполняет операцию op над двумя геометрическими величинами.
// Результат — набор из 100 α-срезов, полученный применением
// интервальной арифметики к срезам X и Y на каждом уровне сетки.
// При делении ошибка возникает на первом уровне, где делитель содержит
// ноль, и содержит этот уровень.
func Apply(op Op, x, y Geometric) (Result, error) {
	grid := AlphaGrid()
	res := Result{Alphas: grid, Cuts: make([]Interval, len(grid))}
	for i, a := range grid {
		cx, err := x.Cut(a)
		if err != nil {
			return Result{}, err
		}
		cy, err := y.Cut(a)
		if err != nil {
			return Result{}, err
		}
		var c Interval
		switch op {
		case OpAdd:
			c = cx.Add(cy)
		case OpSub:
			c = cx.Sub(cy)
		case OpMul:
			c = cx.Mul(cy)
		case OpDiv:
			c, err = cx.Div(cy)
			if err != nil {
				if de, ok := err.(*DivisionError); ok {
					de.Alpha = a
					return Result{}, de
				}
				return Result{}, err
			}
		default:
			return Result{}, &DivisionError{Alpha: a, Divisor: cy}
		}
		res.Cuts[i] = c
	}
	return res, nil
}
