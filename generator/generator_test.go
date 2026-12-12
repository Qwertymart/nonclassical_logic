package generator

import (
	"errors"
	"testing"

	"fuzzygeo/fuzzy"
)

func TestGenerateCountAndIDs(t *testing.T) {
	items, err := Generate(Config{N: 200})
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 200 {
		t.Fatalf("len = %d, want 200", len(items))
	}
	for i, g := range items {
		if g.ID != i+1 {
			t.Errorf("id = %d at index %d, want %d", g.ID, i, i+1)
		}
	}
}

func TestReproducibility(t *testing.T) {
	cfg := Config{N: 200, Seed: 42}
	a, err := Generate(cfg)
	if err != nil {
		t.Fatal(err)
	}
	b, err := Generate(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if len(a) != len(b) {
		t.Fatalf("lengths differ: %d vs %d", len(a), len(b))
	}
	for i := range a {
		if a[i] != b[i] {
			t.Errorf("item %d differs: %+v vs %+v", i, a[i], b[i])
		}
	}
}

func TestDifferentSeedDiffers(t *testing.T) {
	a, _ := Generate(Config{N: 100, Seed: 1})
	b, _ := Generate(Config{N: 100, Seed: 2})
	same := true
	for i := range a {
		if a[i] != b[i] {
			same = false
			break
		}
	}
	if same {
		t.Error("different seeds should produce different sets")
	}
}

func TestDefaultsApplied(t *testing.T) {
	// N=0 и Seed=0 должны привести к значениям по умолчанию.
	items, err := Generate(Config{})
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 200 {
		t.Errorf("default N should be 200, got %d", len(items))
	}
	// Параметры должны попадать в допустимые диапазоны.
	for _, g := range items {
		if err := g.Validate(); err != nil {
			t.Errorf("generated item invalid: %v", err)
		}
		if g.P <= 0 || g.P >= 1 {
			t.Errorf("p out of range: %v", g.P)
		}
	}
}

func TestValidationErrors(t *testing.T) {
	cases := []struct {
		cfg   Config
		field string
	}{
		{Config{N: 1}, "N"},
		{Config{N: 1001}, "N"},
		{Config{N: 50, PMin: 0.5, PMax: 0.5}, "p"},
		{Config{N: 50, PMin: 0.5, PMax: 0.4}, "p"},
		{Config{N: 50, PMin: 0.5, PMax: 1.5}, "p"},
		{Config{N: 50, KMin: 5, KMax: 5}, "k"},
		{Config{N: 50, KMin: -1, KMax: 10}, "k"},
		{Config{N: 50, Seed: -3}, "seed"},
	}
	for _, c := range cases {
		_, err := Generate(c.cfg)
		if err == nil {
			t.Errorf("expected error for %+v", c.cfg)
			continue
		}
		var fe *FieldError
		if !errors.As(err, &fe) {
			t.Errorf("expected *FieldError, got %T", err)
			continue
		}
		if fe.Field != c.field {
			t.Errorf("field = %q, want %q", fe.Field, c.field)
		}
	}
}

func TestGenerateReturnsValidGeometric(t *testing.T) {
	items, err := Generate(Config{N: 10, PMin: 0.2, PMax: 0.8, KMin: 2, KMax: 30})
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range items {
		// Величина с KMin=2 не даёт деления на ноль — проверяем базовую
		// операцию применимости.
		if _, err := fuzzy.FromGeometric(g); err != nil {
			t.Errorf("FromGeometric failed for %+v: %v", g, err)
		}
	}
}
