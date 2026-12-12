package fuzzy

import (
	"errors"
	"math"
	"testing"
)

const tol = 1e-3

func mkX() Geometric {
	g, err := NewGeometric(1, 0.2, 1, 50)
	if err != nil {
		panic(err)
	}
	return g
}

func mkY() Geometric {
	g, err := NewGeometric(2, 0.5, 1, 50)
	if err != nil {
		panic(err)
	}
	return g
}

// Контрольные значения из раздела 4.8.
func TestReferenceCuts(t *testing.T) {
	x := mkX()
	y := mkY()
	cases := []struct {
		g     Geometric
		alpha float64
		b, l  float64
	}{
		{x, 1.00, 1.000, 0},
		{x, 0.90, 1.472, 0.4722},
		{x, 0.70, 2.598, 1.5984},
		{x, 0.50, 4.106, 3.1063},
		{x, 0.10, 11.319, 10.3189},
		{y, 1.00, 1.000, 0},
		{y, 0.90, 1.152, 0.1520},
		{y, 0.70, 1.515, 0.5146},
		{y, 0.50, 2.000, 1.0000},
		{y, 0.10, 4.322, 3.3219},
	}
	for _, c := range cases {
		cut, err := c.g.Cut(c.alpha)
		if err != nil {
			t.Fatalf("Cut(%v): %v", c.alpha, err)
		}
		if math.Abs(cut.Hi-c.b) > tol {
			t.Errorf("B(α=%v)=%v, want %v", c.alpha, cut.Hi, c.b)
		}
		l, err := c.g.Length(c.alpha)
		if err != nil {
			t.Fatalf("Length(%v): %v", c.alpha, err)
		}
		if math.Abs(l-c.l) > tol {
			t.Errorf("L(α=%v)=%v, want %v", c.alpha, l, c.l)
		}
	}
}

func TestReferenceCentroids(t *testing.T) {
	x := mkX()
	y := mkY()
	if math.Abs(x.Centroid()-4.9993) > tol {
		t.Errorf("centroid X = %v, want ≈4.9993", x.Centroid())
	}
	if math.Abs(y.Centroid()-2.0000) > tol {
		t.Errorf("centroid Y = %v, want ≈2.0000", y.Centroid())
	}
	if CompareByCentroid(x, y) != Greater {
		t.Errorf("expected X > Y by centroid")
	}
}

func TestReferenceOperations(t *testing.T) {
	x := mkX()
	y := mkY()
	cases := []struct {
		op     Op
		lo, hi float64
	}{
		{OpAdd, 2.000, 4.113},
		{OpSub, -0.515, 1.598},
		{OpMul, 1.000, 3.936},
		{OpDiv, 0.660, 2.598},
	}
	for _, c := range cases {
		r, err := Apply(c.op, x, y)
		if err != nil {
			t.Fatalf("Apply(%v): %v", c.op, err)
		}
		cut := r.CutAt(0.7)
		if math.Abs(cut.Lo-c.lo) > tol || math.Abs(cut.Hi-c.hi) > tol {
			t.Errorf("op %v at α=0.7: [%v; %v], want [%v; %v]",
				c.op, cut.Lo, cut.Hi, c.lo, c.hi)
		}
	}
}

func TestReferenceSupport(t *testing.T) {
	x := mkX()
	y := mkY()
	r, err := Apply(OpAdd, x, y)
	if err != nil {
		t.Fatal(err)
	}
	s := r.Support()
	if math.Abs(s.Lo-2.000) > tol || math.Abs(s.Hi-29.282) > tol {
		t.Errorf("support X+Y = [%v; %v], want [2.000; 29.282]", s.Lo, s.Hi)
	}
}

func TestMembershipEdges(t *testing.T) {
	x := mkX()
	if math.Abs(x.Membership(float64(x.KMin))-1) > 1e-12 {
		t.Errorf("μ(k_min) should be 1")
	}
	if x.Membership(float64(x.KMin)-0.5) != 0 {
		t.Errorf("μ outside support should be 0")
	}
	if x.Membership(float64(x.KMax)+1) != 0 {
		t.Errorf("μ outside support should be 0")
	}
}

func TestValidation(t *testing.T) {
	if _, err := NewGeometric(1, 0.0, 1, 50); err != ErrInvalidP {
		t.Errorf("p=0: got %v, want ErrInvalidP", err)
	}
	if _, err := NewGeometric(1, 1.0, 1, 50); err != ErrInvalidP {
		t.Errorf("p=1: got %v, want ErrInvalidP", err)
	}
	if _, err := NewGeometric(1, 0.2, -1, 50); err != ErrInvalidSupport {
		t.Errorf("kmin<0: got %v, want ErrInvalidSupport", err)
	}
	if _, err := NewGeometric(1, 0.2, 5, 5); err != ErrInvalidSupport {
		t.Errorf("kmin==kmax: got %v, want ErrInvalidSupport", err)
	}
}

func TestCutAlphaValidation(t *testing.T) {
	x := mkX()
	for _, a := range []float64{0, -0.5, 1.5, 2} {
		if _, err := x.Cut(a); err != ErrInvalidAlpha {
			t.Errorf("Cut(α=%v): got %v, want ErrInvalidAlpha", a, err)
		}
	}
}

func TestCutAtFullSupport(t *testing.T) {
	// При α ≤ μ(k_max) срез должен покрывать весь носитель.
	// μ(k_max) = 0.8^49 ≈ 1.78e-5, поэтому берём α = 1e-6.
	x, _ := NewGeometric(1, 0.2, 1, 50)
	cut, err := x.Cut(1e-6)
	if err != nil {
		t.Fatal(err)
	}
	if cut.Lo != 1 || cut.Hi != 50 {
		t.Errorf("expected full support [1;50], got [%v;%v]", cut.Lo, cut.Hi)
	}
}

func TestDivisionByZeroInterval(t *testing.T) {
	// y с KMin = 0: срез содержит 0 на всех уровнях → деление невозможно.
	y, _ := NewGeometric(2, 0.5, 0, 50)
	x := mkX()
	_, err := Apply(OpDiv, x, y)
	if err == nil {
		t.Fatal("expected error for division by interval containing 0")
	}
	if !errors.Is(err, ErrDivisionByZeroInterval) {
		t.Errorf("errors.Is failed for %v", err)
	}
	var de *DivisionError
	if !errors.As(err, &de) {
		t.Fatalf("expected *DivisionError, got %T", err)
	}
	if de.Alpha <= 0 {
		t.Errorf("division error should carry α > 0, got %v", de.Alpha)
	}
	if de.Divisor.Contains(0) == false {
		t.Errorf("divisor should contain 0, got %v", de.Divisor)
	}
	if de.Error() == "" {
		t.Error("empty error message")
	}
}

func TestAddCommutative(t *testing.T) {
	x := mkX()
	y := mkY()
	r1, err := Apply(OpAdd, x, y)
	if err != nil {
		t.Fatal(err)
	}
	r2, err := Apply(OpAdd, y, x)
	if err != nil {
		t.Fatal(err)
	}
	for i := range r1.Cuts {
		if math.Abs(r1.Cuts[i].Lo-r2.Cuts[i].Lo) > 1e-12 ||
			math.Abs(r1.Cuts[i].Hi-r2.Cuts[i].Hi) > 1e-12 {
			t.Errorf("Add not commutative at level %v", r1.Alphas[i])
		}
	}
}

func TestSubSelfContainsZero(t *testing.T) {
	x := mkX()
	r, err := Apply(OpSub, x, x)
	if err != nil {
		t.Fatal(err)
	}
	for i, c := range r.Cuts {
		if !c.Contains(0) {
			t.Errorf("Sub(x,x) at level %v = [%v;%v] should contain 0", r.Alphas[i], c.Lo, c.Hi)
		}
	}
}

func TestCompareDominance(t *testing.T) {
	x := mkX()
	y := mkY()
	d, err := CompareDominance(x, y, 0.7)
	if err != nil {
		t.Fatal(err)
	}
	if d != XDominates {
		t.Errorf("at α=0.7 X should dominate Y, got %v", d)
	}
	// X vs X → Same.
	d, err = CompareDominance(x, x, 0.7)
	if err != nil {
		t.Fatal(err)
	}
	if d != Same {
		t.Errorf("X vs X should be Same, got %v", d)
	}
	// Новая величина с малым срезом → Y доминирует.
	z, _ := NewGeometric(3, 0.9, 2, 10)
	d, err = CompareDominance(y, z, 0.7)
	if err != nil {
		t.Fatal(err)
	}
	if d != YDominates {
		t.Errorf("expected YDominates, got %v", d)
	}
}

func TestAlphaGrid(t *testing.T) {
	grid := AlphaGrid()
	if len(grid) != AlphaSteps {
		t.Fatalf("grid length = %d, want %d", len(grid), AlphaSteps)
	}
	if grid[0] != 0.01 || grid[len(grid)-1] != 1.0 {
		t.Errorf("grid endpoints = [%v, %v], want [0.01, 1.0]", grid[0], grid[len(grid)-1])
	}
}

func TestResultCentroid(t *testing.T) {
	x := mkX()
	r, err := FromGeometric(x)
	if err != nil {
		t.Fatal(err)
	}
	// Приближение по срезам (4.7) — это именно приближение, оно не обязано
	// совпадать с точным центром тяжести. Проверяем лишь, что значение
	// находится в пределах носителя и положительно.
	c := r.Centroid()
	if c < float64(x.KMin) || c > float64(x.KMax) {
		t.Errorf("result centroid approximation %v вне носителя [%d;%d]",
			c, x.KMin, x.KMax)
	}
	// Операция X - X имеет нулевой центр тяжести.
	rs, _ := Apply(OpSub, x, x)
	if math.Abs(rs.Centroid()) > 1e-9 {
		t.Errorf("centroid of X-X should be 0, got %v", rs.Centroid())
	}
}

func TestIntervalMethods(t *testing.T) {
	a := Interval{Lo: 1, Hi: 5}
	b := Interval{Lo: 2, Hi: 3}
	if a.Add(b) != (Interval{Lo: 3, Hi: 8}) {
		t.Error("Add")
	}
	if a.Sub(b) != (Interval{Lo: -2, Hi: 3}) {
		t.Errorf("Sub = %v", a.Sub(b))
	}
	if a.Mul(b) != (Interval{Lo: 2, Hi: 15}) {
		t.Errorf("Mul = %v", a.Mul(b))
	}
	q, err := a.Div(b)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(q.Lo-1.0/3.0) > 1e-12 || math.Abs(q.Hi-5.0/2.0) > 1e-12 {
		t.Errorf("Div = %v", q)
	}
	if a.Len() != 4 {
		t.Errorf("Len = %v", a.Len())
	}
	if !a.Contains(3) || a.Contains(6) {
		t.Error("Contains")
	}
}

func TestOpString(t *testing.T) {
	if OpAdd.String() != "+" || OpSub.String() != "-" || OpMul.String() != "*" || OpDiv.String() != "/" {
		t.Error("Op.String")
	}
}
