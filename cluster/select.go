package cluster

import (
	"errors"
	"fmt"
	"math"
	"sort"

	"fuzzygeo/fuzzy"
)

// ErrNothingSelected — отбор вернул пустое множество величин.
var ErrNothingSelected = errors.New("отбор вернул пустое множество")

// SelectConfig — параметры отбора величин по доле от максимального
// значения критерия.
type SelectConfig struct {
	Criterion Criterion // критерий, по значению которого идёт отбор
	Alpha     float64   // уровень α, используется критериями L(α) и B(α)
	F         float64   // доля от максимума, 0 < F <= 1: порог = F·Vmax
}

// SelectResult — результат отбора по доле от максимума.
type SelectResult struct {
	Criterion Criterion
	Alpha     float64
	F         float64           // заданная доля от максимума
	Max       float64           // максимальное значение критерия по набору
	Min       float64           // фактический порог = F·Max
	N         int               // число отобранных величин
	Items     []fuzzy.Geometric // отобранные величины, по убыванию значения критерия
	Values    []float64         // значение критерия каждой величины, в том же порядке
}

// SelectAbove отбирает величины, у которых значение выбранного критерия
// на уровне α не меньше доли F от максимального значения по набору:
// значение ≥ F·Vmax. Доля нормирует порог под данные (нормализация
// к максимуму): один и тот же F даёт сопоставимый результат для разных
// наборов. Например, при CriterionLength и F=0.5 остаются величины
// с L(α) не меньше половины от самой длинной. Отобранные величины
// упорядочены по убыванию значения критерия. Возвращает ErrTooFewItems,
// если величин меньше двух, и ErrNothingSelected, если ни одна величина
// не прошла порог.
func SelectAbove(items []fuzzy.Geometric, c SelectConfig) (SelectResult, error) {
	if len(items) < 2 {
		return SelectResult{}, ErrTooFewItems
	}
	if err := checkCriterion(c.Criterion); err != nil {
		return SelectResult{}, err
	}
	if c.F <= 0 || c.F > 1 {
		return SelectResult{}, fmt.Errorf("доля F должна лежать в (0, 1]")
	}

	// Значения критерия, максимум и сортировка индексов по убыванию.
	values := make([]float64, len(items))
	max := math.Inf(-1)
	for i, g := range items {
		v, err := c.Criterion.Value(g, c.Alpha)
		if err != nil {
			return SelectResult{}, fmt.Errorf("критерий %v: %w", c.Criterion, err)
		}
		values[i] = v
		if v > max {
			max = v
		}
	}
	order := make([]int, len(items))
	for i := range order {
		order[i] = i
	}
	sort.Slice(order, func(i, j int) bool {
		if values[order[i]] == values[order[j]] {
			return items[order[i]].ID < items[order[j]].ID
		}
		return values[order[i]] > values[order[j]]
	})

	threshold := c.F * max
	res := SelectResult{Criterion: c.Criterion, Alpha: c.Alpha, F: c.F, Max: max, Min: threshold}
	for _, idx := range order {
		if values[idx] >= threshold {
			res.Items = append(res.Items, items[idx])
			res.Values = append(res.Values, values[idx])
		}
	}
	res.N = len(res.Items)
	if res.N == 0 {
		return SelectResult{}, ErrNothingSelected
	}
	return res, nil
}

// checkCriterion проверяет корректность критерия.
func checkCriterion(c Criterion) error {
	switch c {
	case CriterionLength, CriterionCentroid, CriterionRight:
		return nil
	default:
		return fmt.Errorf("неизвестный критерий %d", c)
	}
}
