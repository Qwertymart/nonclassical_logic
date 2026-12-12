// Пакет generator формирует наборы нечётких величин геометрического типа
// с воспроизводимым результатом. См. документацию пакета в generator.go.
package generator

// ExampleGenerate демонстрирует генерацию набора с фиксированным seed.
func ExampleGenerate() {
	items, _ := Generate(Config{N: 10, Seed: 42})
	_ = items
	// Output:
}
