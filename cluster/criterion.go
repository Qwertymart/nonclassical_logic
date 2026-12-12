// Package cluster выполняет кластерный анализ набора нечётких величин
// геометрического типа. Каждая величина сводится к одной скалярной точке
// на числовой прямой по выбранному критерию (признаку), после чего
// применяется собственный одномерный KMeans (алгоритм Ллойда
// с инициализацией k-means++).
//
// Пакет не зависит от GUI и использует только стандартную библиотеку.
package cluster

import (
	"fmt"

	"fuzzygeo/fuzzy"
)

// Criterion — признак (критерий) кластеризации. Кластеризация всегда идёт
// ровно по одному скалярному признаку: каждая величина превращается
// в точку на числовой прямой.
type Criterion int

const (
	// CriterionLength — длина среза L(α) = B(α) - A(α) при заданном α.
	CriterionLength Criterion = iota
	// CriterionCentroid — центр тяжести c величины.
	CriterionCentroid
	// CriterionRight — правая граница среза B(α) при заданном α.
	CriterionRight
)

// String возвращает человекочитаемое имя критерия.
func (c Criterion) String() string {
	switch c {
	case CriterionLength:
		return "L(α)"
	case CriterionCentroid:
		return "центр тяжести"
	case CriterionRight:
		return "B(α)"
	default:
		return "?"
	}
}

// Value вычисляет значение выбранного признака для величины g.
// Критерии L(α) и B(α) используют заданный уровень α.
func (c Criterion) Value(g fuzzy.Geometric, alpha float64) (float64, error) {
	switch c {
	case CriterionLength:
		return g.Length(alpha)
	case CriterionCentroid:
		return g.Centroid(), nil
	case CriterionRight:
		cut, err := g.Cut(alpha)
		if err != nil {
			return 0, err
		}
		return cut.Hi, nil
	default:
		return 0, fmt.Errorf("неизвестный критерий %d", c)
	}
}
