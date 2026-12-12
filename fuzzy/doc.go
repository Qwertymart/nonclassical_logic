// Пакет fuzzy предоставляет модели нечётких величин геометрического типа
// и операции над ними. См. документацию пакета в errors.go.
package fuzzy

// ExampleGeometric демонстрирует базовое использование величины:
// создание, α-срез и центр тяжести.
func ExampleGeometric() {
	g, _ := NewGeometric(1, 0.2, 1, 50)
	cut, _ := g.Cut(0.7)
	_ = cut
	_ = g.Centroid()
	// Output:
}
