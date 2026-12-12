package cluster

import (
	"math"
	"math/rand"
)

// maxIter — максимальное число итераций алгоритма Ллойда.
const maxIter = 300

// kmeansResult — результат работы KMeans на одном наборе значений.
type kmeansResult struct {
	labels  []int     // метка кластера для каждой точки
	centers []float64 // центры кластеров
	inertia float64   // целевая функция J
}

// kmeans выполняет KMeans по одномерным значениям values.
// Инициализация — k-means++ (детерминированная при заданном rng),
// выполняется nInit перезапусков, из которых выбирается разбиение
// с минимальной инерцией.
func kmeans(values []float64, k, nInit int, rng *rand.Rand) kmeansResult {
	var best kmeansResult
	best.inertia = math.Inf(1)
	for init := 0; init < nInit; init++ {
		centers := kmeansPlusPlus(values, k, rng)
		res := lloyd(values, k, centers)
		if res.inertia < best.inertia {
			best = res
		}
	}
	return best
}

// kmeansPlusPlus выбирает начальные центры кластеров по схеме k-means++.
func kmeansPlusPlus(values []float64, k int, rng *rand.Rand) []float64 {
	centers := make([]float64, 0, k)
	// Первый центр — равномерно случайная точка.
	centers = append(centers, values[rng.Intn(len(values))])

	dist := make([]float64, len(values))
	for len(centers) < k {
		// Квадрат расстояния до ближайшего уже выбранного центра.
		var sum float64
		for i, v := range values {
			d := nearestDist2(v, centers)
			dist[i] = d
			sum += d
		}
		// Выбор следующего центра с вероятностью ∝ dist².
		if sum <= 0 {
			// Все точки уже совпадают с центрами — берём случайную.
			centers = append(centers, values[rng.Intn(len(values))])
			continue
		}
		r := rng.Float64() * sum
		idx := 0
		acc := 0.0
		for i, d := range dist {
			acc += d
			if acc >= r {
				idx = i
				break
			}
		}
		centers = append(centers, values[idx])
	}
	return centers
}

// nearestDist2 возвращает квадрат расстояния от v до ближайшего центра.
func nearestDist2(v float64, centers []float64) float64 {
	best := math.Inf(1)
	for _, c := range centers {
		if d := (v - c) * (v - c); d < best {
			best = d
		}
	}
	return best
}

// lloyd выполняет итерации алгоритма Ллойда до стабилизации меток
// или достижения maxIter. Пустые кластеры не допускаются: в пустой
// кластер переносится самая далёкая от своего центра точка.
func lloyd(values []float64, k int, initCenters []float64) kmeansResult {
	n := len(values)
	labels := make([]int, n)
	centers := append([]float64(nil), initCenters...)
	for it := 0; it < maxIter; it++ {
		// Шаг назначения: каждая точка — ближайшему центру.
		changed := false
		for i, v := range values {
			bestC := 0
			bestD := math.Inf(1)
			for ci, c := range centers {
				d := (v - c) * (v - c)
				if d < bestD {
					bestD = d
					bestC = ci
				}
			}
			if labels[i] != bestC {
				labels[i] = bestC
				changed = true
			}
		}
		// Пересчёт центров.
		newCenters := make([]float64, k)
		counts := make([]int, k)
		for i, v := range values {
			newCenters[labels[i]] += v
			counts[labels[i]]++
		}
		for ci := 0; ci < k; ci++ {
			if counts[ci] > 0 {
				newCenters[ci] /= float64(counts[ci])
			} else {
				// Пустой кластер: переносим самую далёкую от своего центра точку.
				farIdx := 0
				farD := math.Inf(1)
				for i, v := range values {
					d := (v - centers[labels[i]]) * (v - centers[labels[i]])
					if d > farD {
						farD = d
						farIdx = i
					}
				}
				newCenters[ci] = values[farIdx]
				counts[farIdx]-- // коррекция: точка переходит в кластер ci
				labels[farIdx] = ci
				counts[ci] = 1
			}
		}
		centers = newCenters
		if !changed {
			break
		}
	}
	return kmeansResult{labels: labels, centers: centers, inertia: inertiaOf(values, labels, centers)}
}

// inertiaOf вычисляет целевую функцию J = Σ_j Σ_{x∈C_j} (x - μ_j)².
func inertiaOf(values []float64, labels []int, centers []float64) float64 {
	var j float64
	for i, v := range values {
		d := v - centers[labels[i]]
		j += d * d
	}
	return j
}
