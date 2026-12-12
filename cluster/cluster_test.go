package cluster

import (
	"errors"
	"math"
	"testing"

	"fuzzygeo/fuzzy"
	"fuzzygeo/generator"
)

// mkRightItem создаёт величину, у которой CriterionRight на α=1 равен kmin.
func mkRightItem(id, kmin int) fuzzy.Geometric {
	g, err := fuzzy.NewGeometric(id, 0.5, kmin, kmin+1)
	if err != nil {
		panic(err)
	}
	return g
}

func TestSeparatedGroups(t *testing.T) {
	// Три заведомо разделённые группы: центры тяжести около 1, 5 и 10.
	// Для геометрической величины с носителем [1,50] центроид ≈ 1/p.
	items := []fuzzy.Geometric{
		geometric(t, 1, 0.9), geometric(t, 2, 0.9), geometric(t, 3, 0.9), // ~1.1
		geometric(t, 4, 0.2), geometric(t, 5, 0.2), geometric(t, 6, 0.2), // ~5.0
		geometric(t, 7, 0.1), geometric(t, 8, 0.1), geometric(t, 9, 0.1), // ~10
	}
	res, err := Run(items, Config{Criterion: CriterionCentroid, K: 3, Seed: 1})
	if err != nil {
		t.Fatal(err)
	}
	if res.KUsed != 3 {
		t.Fatalf("KUsed = %d, want 3", res.KUsed)
	}
	// Центры упорядочены по возрастанию.
	if len(res.Centers) != 3 {
		t.Fatalf("centers = %v", res.Centers)
	}
	if !(res.Centers[0] < res.Centers[1] && res.Centers[1] < res.Centers[2]) {
		t.Errorf("centers not sorted: %v", res.Centers)
	}
	// Группа ~1 должна попасть в кластер 0, ~5 → 1, ~10 → 2.
	expected := []int{0, 0, 0, 1, 1, 1, 2, 2, 2}
	for i, want := range expected {
		if res.Labels[i] != want {
			t.Errorf("item %d label = %d, want %d", i, res.Labels[i], want)
		}
	}
}

func TestAllValuesSame(t *testing.T) {
	items := []fuzzy.Geometric{
		mkRightItem(1, 2), mkRightItem(2, 2), mkRightItem(3, 2),
	}
	res, err := Run(items, Config{Criterion: CriterionRight, Alpha: 1.0, K: 3, Seed: 1})
	if err != nil {
		t.Fatal(err)
	}
	if res.KUsed != 1 {
		t.Errorf("KUsed = %d, want 1", res.KUsed)
	}
	if len(res.Warnings) == 0 {
		t.Error("expected warning about reduced k")
	}
}

func TestNLessThanK(t *testing.T) {
	// Два различных значения, K=5 → k уменьшено до 2 с предупреждением.
	items := []fuzzy.Geometric{mkRightItem(1, 1), mkRightItem(2, 3)}
	res, err := Run(items, Config{Criterion: CriterionRight, Alpha: 1.0, K: 5, Seed: 1})
	if err != nil {
		t.Fatal(err)
	}
	if res.KUsed != 2 {
		t.Errorf("KUsed = %d, want 2", res.KUsed)
	}
	found := false
	for _, w := range res.Warnings {
		if len(w) > 0 {
			found = true
		}
	}
	if !found {
		t.Error("expected reduction warning")
	}
}

func TestTooFewItems(t *testing.T) {
	items := []fuzzy.Geometric{mkRightItem(1, 1)}
	_, err := Run(items, Config{Criterion: CriterionCentroid, K: 2, Seed: 1})
	if !errors.Is(err, ErrTooFewItems) {
		t.Errorf("expected ErrTooFewItems, got %v", err)
	}
}

func TestReproducibility(t *testing.T) {
	items, err := generator.Generate(generator.Config{N: 100, Seed: 7})
	if err != nil {
		t.Fatal(err)
	}
	cfg := Config{Criterion: CriterionLength, Alpha: 0.5, K: 4, Seed: 42}
	a, err := Run(items, cfg)
	if err != nil {
		t.Fatal(err)
	}
	b, err := Run(items, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if a.Inertia != b.Inertia || a.KUsed != b.KUsed {
		t.Errorf("results differ: %+v vs %+v", a, b)
	}
	for i := range a.Labels {
		if a.Labels[i] != b.Labels[i] {
			t.Errorf("label %d differs: %d vs %d", i, a.Labels[i], b.Labels[i])
		}
	}
}

func TestManualInertia(t *testing.T) {
	// Значения признака (CriterionRight при α=1 = kmin): 1,1,5,5,10,10.
	// Правильное разбиение: {1,1},{5,5},{10,10}, центры 1,5,10.
	// Инерция J = 0 (каждая точка в центре).
	items := []fuzzy.Geometric{
		mkRightItem(1, 1), mkRightItem(2, 1),
		mkRightItem(3, 5), mkRightItem(4, 5),
		mkRightItem(5, 10), mkRightItem(6, 10),
	}
	res, err := Run(items, Config{Criterion: CriterionRight, Alpha: 1.0, K: 3, Seed: 1})
	if err != nil {
		t.Fatal(err)
	}
	if res.KUsed != 3 {
		t.Fatalf("KUsed = %d, want 3", res.KUsed)
	}
	if math.Abs(res.Inertia) > 1e-9 {
		t.Errorf("inertia = %v, want 0", res.Inertia)
	}
	wantCenters := []float64{1, 5, 10}
	for i, c := range wantCenters {
		if math.Abs(res.Centers[i]-c) > 1e-9 {
			t.Errorf("center %d = %v, want %v", i, res.Centers[i], c)
		}
	}
	wantBounds := []float64{3, 7.5}
	for i, b := range wantBounds {
		if math.Abs(res.Boundaries[i]-b) > 1e-9 {
			t.Errorf("boundary %d = %v, want %v", i, res.Boundaries[i], b)
		}
	}
	// Сводка: размеры 2,2,2.
	for i, s := range res.Summaries {
		if s.Size != 2 {
			t.Errorf("summary %d size = %d, want 2", i, s.Size)
		}
		if math.Abs(s.Mean-wantCenters[i]) > 1e-9 {
			t.Errorf("summary %d mean = %v, want %v", i, s.Mean, wantCenters[i])
		}
	}
}

func TestCriterionString(t *testing.T) {
	if CriterionLength.String() != "L(α)" {
		t.Error("CriterionLength.String")
	}
	if CriterionCentroid.String() != "центр тяжести" {
		t.Error("CriterionCentroid.String")
	}
	if CriterionRight.String() != "B(α)" {
		t.Error("CriterionRight.String")
	}
}

func geometric(t *testing.T, id int, p float64) fuzzy.Geometric {
	t.Helper()
	g, err := fuzzy.NewGeometric(id, p, 1, 50)
	if err != nil {
		t.Fatal(err)
	}
	return g
}
