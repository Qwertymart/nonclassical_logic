// Пакет cluster выполняет кластерный анализ набора нечётких величин.
// См. документацию пакета в criterion.go.
package cluster

import "fuzzygeo/fuzzy"

// ExampleRun демонстрирует кластеризацию набора величин по критерию L(α).
func ExampleRun() {
	items := []fuzzy.Geometric{
		{ID: 1, P: 0.9, KMin: 1, KMax: 50},
		{ID: 2, P: 0.2, KMin: 1, KMax: 50},
		{ID: 3, P: 0.1, KMin: 1, KMax: 50},
	}
	res, err := Run(items, Config{Criterion: CriterionCentroid, K: 3, Seed: 1})
	if err != nil {
		panic(err)
	}
	_ = res.KUsed
	// Output:
}

// ExampleSelectAbove демонстрирует отбор величин с L(α) ≥ 0.5·Vmax.
func ExampleSelectAbove() {
	items := []fuzzy.Geometric{
		{ID: 1, P: 0.9, KMin: 1, KMax: 50},
		{ID: 2, P: 0.2, KMin: 1, KMax: 50},
		{ID: 3, P: 0.1, KMin: 1, KMax: 50},
		{ID: 4, P: 0.5, KMin: 1, KMax: 50},
	}
	sel, err := SelectAbove(items, SelectConfig{Criterion: CriterionLength, Alpha: 0.7, F: 0.5})
	if err != nil {
		panic(err)
	}
	_ = sel.N
	// Output:
}
