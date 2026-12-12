package fuzzy

// AlphaSteps — число уровней сетки α (срезы берутся при α_i = i/100).
const AlphaSteps = 100

// AlphaGrid возвращает сетку уровней α_i = i/100, i = 1..100.
func AlphaGrid() []float64 {
	grid := make([]float64, AlphaSteps)
	for i := range grid {
		grid[i] = float64(i+1) / float64(AlphaSteps)
	}
	return grid
}

// Result — нечёткая величина, заданная набором α-срезов на сетке уровней.
// Такая форма возникает как результат операции над величинами
// геометрического типа (см. Apply).
type Result struct {
	Alphas []float64  // длины 100: уровни сетки
	Cuts   []Interval // Cuts[i] — срез на уровне Alphas[i]
}

// CutAt возвращает срез, ближайший к заданному уровню α на сетке.
func (r Result) CutAt(alpha float64) Interval {
	if len(r.Cuts) == 0 {
		return Interval{}
	}
	best := 0
	bestDiff := absFloat(alpha - r.Alphas[0])
	for i := 1; i < len(r.Alphas); i++ {
		if d := absFloat(alpha - r.Alphas[i]); d < bestDiff {
			bestDiff = d
			best = i
		}
	}
	return r.Cuts[best]
}

// Support возвращает носитель результата — срез на минимальном уровне
// сетки (α = 0.01).
func (r Result) Support() Interval {
	if len(r.Cuts) == 0 {
		return Interval{}
	}
	return r.Cuts[0]
}

// Centroid возвращает приближённый центр тяжести результата по срезам:
// c ≈ Σ α_i · (A_i + B_i)/2 / Σ α_i.
// Внимание: это приближение, а не точная формула центра тяжести
// геометрической величины (4.3). Применяется только к величинам,
// заданным срезами.
func (r Result) Centroid() float64 {
	var num, den float64
	for i := range r.Alphas {
		if i >= len(r.Cuts) {
			break
		}
		num += r.Alphas[i] * r.Cuts[i].Center()
		den += r.Alphas[i]
	}
	if den == 0 {
		return 0
	}
	return num / den
}

func absFloat(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}
