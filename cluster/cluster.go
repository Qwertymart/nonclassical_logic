package cluster

import (
	"errors"
	"fmt"
	"math"
	"math/rand"
	"sort"

	"fuzzygeo/fuzzy"
)

// ErrTooFewItems — для кластеризации нужно минимум 2 величины.
var ErrTooFewItems = errors.New("для кластеризации нужно минимум 2 величины")

// Config — параметры кластеризации.
type Config struct {
	Criterion Criterion // признак кластеризации
	Alpha     float64   // уровень α, используется критериями L(α) и B(α)
	K         int       // запрошенное число кластеров, 2..10
	Seed      int64     // seed для инициализации KMeans
	NInit     int       // число перезапусков KMeans, по умолчанию 10
}

// Summary — сводная статистика по одному кластеру.
type Summary struct {
	Size     int     // число величин в кластере
	Min, Max float64 // минимум и максимум значения признака
	Mean     float64 // среднее значение признака
}

// Result — результат кластеризации.
type Result struct {
	Criterion  Criterion
	Alpha      float64
	KRequested int       // запрошенное число кластеров
	KUsed      int       // фактически использованное число кластеров
	Warnings   []string  // предупреждения, например об уменьшении k
	IDs        []int     // id величин в порядке входного среза
	Values     []float64 // значение признака для каждой величины
	Labels     []int     // метка кластера 0..KUsed-1 (после перенумерации)
	Centers    []float64 // центры кластеров, по возрастанию
	Boundaries []float64 // границы между соседними кластерами на оси признака
	Summaries  []Summary // сводка по кластерам
	Inertia    float64
}

// Run выполняет кластерный анализ набора величин items по заданному
// критерию. Результат детерминирован при одинаковых входных данных
// и Seed. Возвращает ErrTooFewItems, если величин меньше двух.
func Run(items []fuzzy.Geometric, c Config) (Result, error) {
	if c.NInit == 0 {
		c.NInit = 10
	}
	if c.K < 2 {
		return Result{}, fmt.Errorf("число кластеров должно быть не меньше 2")
	}
	n := len(items)
	if n < 2 {
		return Result{}, ErrTooFewItems
	}
	// 1. Вычислить значения признака.
	values := make([]float64, n)
	ids := make([]int, n)
	for i, g := range items {
		v, err := c.Criterion.Value(g, c.Alpha)
		if err != nil {
			return Result{}, fmt.Errorf("критерий %v: %w", c.Criterion, err)
		}
		values[i] = v
		ids[i] = g.ID
	}
	res := Result{
		Criterion:  c.Criterion,
		Alpha:      c.Alpha,
		KRequested: c.K,
		IDs:        ids,
		Values:     values,
	}

	// 2. Число кластеров: k = min(K, n, distinct).
	distinct := countDistinct(values)
	k := min(c.K, n, distinct)
	if k < c.K {
		res.Warnings = append(res.Warnings,
			fmt.Sprintf("число кластеров уменьшено с %d до %d: недостаточно различных значений признака",
				c.K, k))
	}
	res.KUsed = k

	// Один кластер — вырожденный случай.
	if k == 1 {
		res.Centers = []float64{mean(values)}
		res.Boundaries = nil
		res.Labels = make([]int, n)
		res.Inertia = inertiaSingle(values, res.Centers[0])
		res.Summaries = buildSummaries(values, res.Labels, k)
		return res, nil
	}

	// 3. KMeans с NInit перезапусками.
	rng := rand.New(rand.NewSource(c.Seed))
	km := kmeans(values, k, c.NInit, rng)

	// 5. Перенумеровать кластеры по возрастанию среднего значения признака.
	labels, centers := renumber(km.labels, km.centers)
	res.Labels = labels
	res.Centers = centers
	res.Inertia = km.inertia

	// 6. Границы — середины между соседними центрами.
	res.Boundaries = make([]float64, len(centers)-1)
	for i := 0; i < len(centers)-1; i++ {
		res.Boundaries[i] = (centers[i] + centers[i+1]) / 2
	}

	// Сводки.
	res.Summaries = buildSummaries(values, labels, k)
	return res, nil
}

// countDistinct возвращает число различных значений в values
// (сравнение с точностью 1e-12).
func countDistinct(values []float64) int {
	if len(values) == 0 {
		return 0
	}
	sorted := append([]float64(nil), values...)
	sort.Float64s(sorted)
	count := 1
	for i := 1; i < len(sorted); i++ {
		if math.Abs(sorted[i]-sorted[i-1]) > 1e-12 {
			count++
		}
	}
	return count
}

// renumber перенумеровывает кластеры по возрастанию центра: кластер 0 —
// с наименьшим средним значением признака. Возвращает новые метки
// и отсортированные центры.
func renumber(labels []int, centers []float64) ([]int, []float64) {
	k := len(centers)
	order := make([]int, k)
	for i := range order {
		order[i] = i
	}
	sort.Slice(order, func(i, j int) bool {
		return centers[order[i]] < centers[order[j]]
	})
	oldToNew := make([]int, k)
	for newIdx, oldIdx := range order {
		oldToNew[oldIdx] = newIdx
	}
	newLabels := make([]int, len(labels))
	for i, l := range labels {
		newLabels[i] = oldToNew[l]
	}
	newCenters := make([]float64, k)
	for newIdx, oldIdx := range order {
		newCenters[newIdx] = centers[oldIdx]
	}
	return newLabels, newCenters
}

// buildSummaries строит сводки по кластерам (размер, min, max, среднее).
func buildSummaries(values []float64, labels []int, k int) []Summary {
	sums := make([]Summary, k)
	counts := make([]int, k)
	mins := make([]float64, k)
	maxs := make([]float64, k)
	for i := range sums {
		mins[i] = math.Inf(1)
		maxs[i] = math.Inf(-1)
	}
	for i, v := range values {
		l := labels[i]
		sums[l].Mean += v
		counts[l]++
		if v < mins[l] {
			mins[l] = v
		}
		if v > maxs[l] {
			maxs[l] = v
		}
	}
	for l := 0; l < k; l++ {
		sums[l].Size = counts[l]
		sums[l].Mean /= float64(counts[l])
		sums[l].Min = mins[l]
		sums[l].Max = maxs[l]
	}
	return sums
}

// inertiaSingle возвращает сумму квадратов отклонений от среднего.
func inertiaSingle(values []float64, m float64) float64 {
	var j float64
	for _, v := range values {
		d := v - m
		j += d * d
	}
	return j
}

func mean(values []float64) float64 {
	var s float64
	for _, v := range values {
		s += v
	}
	return s / float64(len(values))
}

func min(a, b, c int) int {
	if b < a {
		a = b
	}
	if c < a {
		a = c
	}
	return a
}
