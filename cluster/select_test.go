package cluster

import (
	"errors"
	"math"
	"testing"

	"fuzzygeo/fuzzy"
)

// Длина среза L(α) = B(α) - A(α) зависит от параметра p: при α=0.5
// L = ln(0.5)/ln(1-p). Меньший p даёт большую длину. Для geometric
// (носитель [1,50]):
//
//	p=0.1 → L≈6.58 (самая длинная)
//	p=0.5 → L=1.0
//	p=0.9 → L≈0.30 (самая короткая)
//
// Отбор идёт по значению критерия ≥ F·Vmax, где Vmax — максимум по набору.

// assertSortedByValue проверяет, что значения критерия идут по убыванию.
func assertSortedByValue(t *testing.T, r SelectResult) {
	t.Helper()
	for i := 1; i < len(r.Values); i++ {
		if r.Values[i-1] < r.Values[i] {
			t.Fatalf("не по убыванию на %d: %v", i, r.Values)
		}
	}
}

func TestSelectAboveLengthFraction(t *testing.T) {
	// L(0.5): id1(p=0.9)≈0.30, id2(p=0.5)=1.0, id3(p=0.1)≈6.58.
	// Vmax≈6.58, F=0.15 → порог≈0.99. Проходят id2 (1.0) и id3 (6.58).
	items := []fuzzy.Geometric{
		geometric(t, 1, 0.9),
		geometric(t, 2, 0.5),
		geometric(t, 3, 0.1),
	}
	r, err := SelectAbove(items, SelectConfig{Criterion: CriterionLength, Alpha: 0.5, F: 0.15})
	if err != nil {
		t.Fatal(err)
	}
	if r.N != 2 {
		t.Fatalf("N = %d, want 2", r.N)
	}
	wantIDs := []int{3, 2} // по убыванию L: 6.58, 1.0
	for i, id := range wantIDs {
		if r.Items[i].ID != id {
			t.Errorf("item %d id = %d, want %d", i, r.Items[i].ID, id)
		}
	}
	assertSortedByValue(t, r)
}

func TestSelectAboveComputesMaxAndMin(t *testing.T) {
	// Vmax = L(0.5) при p=0.1; порог = F·Vmax.
	items := []fuzzy.Geometric{
		geometric(t, 1, 0.9),
		geometric(t, 2, 0.5),
		geometric(t, 3, 0.1),
	}
	r, err := SelectAbove(items, SelectConfig{Criterion: CriterionLength, Alpha: 0.5, F: 0.5})
	if err != nil {
		t.Fatal(err)
	}
	expectedMax := math.Log(0.5) / math.Log(0.9)
	if math.Abs(r.Max-expectedMax) > 1e-9 {
		t.Errorf("Max = %v, want ~%v", r.Max, expectedMax)
	}
	expectedMin := 0.5 * expectedMax
	if math.Abs(r.Min-expectedMin) > 1e-9 {
		t.Errorf("Min = %v, want ~%v", r.Min, expectedMin)
	}
	// С порогом 0.5·Vmax ≈ 3.29 проходит только p=0.1.
	if r.N != 1 || r.Items[0].ID != 3 {
		t.Errorf("ожидался один отбор id3, получено N=%d, ids=%v", r.N, itemIDs(r))
	}
}

func TestSelectAboveRightCriterion(t *testing.T) {
	// CriterionRight на α=1 равен kmin. kmin: 1, 3, 5.
	// Vmax=5, F=0.5 → порог=2.5. Проходят id2(3) и id3(5).
	items := []fuzzy.Geometric{
		mkRightItem(1, 1),
		mkRightItem(2, 3),
		mkRightItem(3, 5),
	}
	r, err := SelectAbove(items, SelectConfig{Criterion: CriterionRight, Alpha: 1.0, F: 0.5})
	if err != nil {
		t.Fatal(err)
	}
	if r.N != 2 {
		t.Fatalf("N = %d, want 2", r.N)
	}
	wantIDs := []int{3, 2}
	for i, id := range wantIDs {
		if r.Items[i].ID != id {
			t.Errorf("item %d id = %d, want %d", i, r.Items[i].ID, id)
		}
	}
	wantVals := []float64{5, 3}
	for i, v := range wantVals {
		if r.Values[i] != v {
			t.Errorf("value %d = %v, want %v", i, r.Values[i], v)
		}
	}
}

func TestSelectAboveAllSelected(t *testing.T) {
	// Очень маленькая доля F → порог ниже всех значений → все величины.
	items := []fuzzy.Geometric{
		geometric(t, 1, 0.9),
		geometric(t, 2, 0.5),
		geometric(t, 3, 0.1),
	}
	r, err := SelectAbove(items, SelectConfig{Criterion: CriterionLength, Alpha: 0.5, F: 0.01})
	if err != nil {
		t.Fatal(err)
	}
	if r.N != 3 {
		t.Fatalf("N = %d, want 3", r.N)
	}
	if len(r.Items) != 3 {
		t.Fatalf("len(Items) = %d, want 3", len(r.Items))
	}
}

func TestSelectAboveTieBreaksByID(t *testing.T) {
	// CriterionRight на α=1 = kmin. Две равные (kmin=3) и одна больше (5).
	// Порог F=0.5·5=2.5 → проходят все три. Порядок: 5, затем равные 3 по id.
	items := []fuzzy.Geometric{
		mkRightItem(2, 3),
		mkRightItem(1, 3),
		mkRightItem(3, 5),
	}
	r, err := SelectAbove(items, SelectConfig{Criterion: CriterionRight, Alpha: 1.0, F: 0.5})
	if err != nil {
		t.Fatal(err)
	}
	wantIDs := []int{3, 1, 2}
	for i, id := range wantIDs {
		if r.Items[i].ID != id {
			t.Errorf("item %d id = %d, want %d", i, r.Items[i].ID, id)
		}
	}
}

func TestSelectAboveTooFewItems(t *testing.T) {
	items := []fuzzy.Geometric{geometric(t, 1, 0.5)}
	_, err := SelectAbove(items, SelectConfig{Criterion: CriterionLength, Alpha: 0.5, F: 0.5})
	if !errors.Is(err, ErrTooFewItems) {
		t.Errorf("expected ErrTooFewItems, got %v", err)
	}
}

func TestSelectAboveInvalidFraction(t *testing.T) {
	items := []fuzzy.Geometric{
		geometric(t, 1, 0.9),
		geometric(t, 2, 0.1),
	}
	// F=0 — вне допустимого диапазона.
	_, err := SelectAbove(items, SelectConfig{Criterion: CriterionLength, Alpha: 0.5, F: 0})
	if err == nil {
		t.Fatal("expected error for F=0")
	}
	// F>1 — вне допустимого диапазона.
	_, err = SelectAbove(items, SelectConfig{Criterion: CriterionLength, Alpha: 0.5, F: 1.5})
	if err == nil {
		t.Fatal("expected error for F>1")
	}
}

func TestSelectAboveUnknownCriterion(t *testing.T) {
	items := []fuzzy.Geometric{
		geometric(t, 1, 0.5),
		geometric(t, 2, 0.1),
	}
	_, err := SelectAbove(items, SelectConfig{Criterion: Criterion(99), Alpha: 0.5, F: 0.5})
	if err == nil {
		t.Fatal("expected error for unknown criterion")
	}
}

func TestSelectAboveInvalidAlpha(t *testing.T) {
	items := []fuzzy.Geometric{
		geometric(t, 1, 0.9),
		geometric(t, 2, 0.1),
	}
	_, err := SelectAbove(items, SelectConfig{Criterion: CriterionLength, Alpha: 1.5, F: 0.5})
	if err == nil {
		t.Fatal("expected error for alpha out of range")
	}
}

func itemIDs(r SelectResult) []int {
	ids := make([]int, len(r.Items))
	for i, g := range r.Items {
		ids[i] = g.ID
	}
	return ids
}
