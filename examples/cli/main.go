// Программа fuzzygeo/examples/cli — интерактивная консольная версия
// приложения. Демонстрирует библиотеки fuzzy, generator и cluster без
// графического интерфейса: можно вводить базовые значения вручную.
//
// Меню: генерация набора величин, арифметические операции над величинами,
// кластеризация набора. Пустой ввод означает значение по умолчанию.
package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"fuzzygeo/cluster"
	"fuzzygeo/fuzzy"
	"fuzzygeo/generator"
)

// items — текущий набор величин, сгенерированный пользователем.
var items []fuzzy.Geometric

// scanner — единый источник строк со стандартного ввода.
var scanner = bufio.NewScanner(os.Stdin)

func main() {
	fmt.Println("FuzzyGeo — консольная версия")
	fmt.Println("Пустой ввод = значение по умолчанию.")

	for {
		menu()
		choice := strings.TrimSpace(ask("Выберите действие: 1 — генерация, 2 — операции, 3 — кластеризация, 4 — просмотр величины, 0 — выход"))
		switch choice {
		case "1":
			generateSet()
		case "2":
			operate()
		case "3":
			clusterize()
		case "4":
			viewItem()
		case "0":
			fmt.Println("До свидания!")
			return
		default:
			fmt.Println("Неизвестный пункт, попробуйте ещё раз.")
		}
	}
}

func menu() {
	if len(items) == 0 {
		fmt.Println("Текущий набор: пуст")
	} else {
		fmt.Printf("Текущий набор: %d величин\n", len(items))
	}
}

// ask выводит подсказку и возвращает введённую строку (без перевода строки).
func ask(prompt string) string {
	fmt.Print(prompt + ": ")
	if !scanner.Scan() {
		return ""
	}
	return scanner.Text()
}

// parseInt читает целое число; пустой ввод даёт def.
func parseInt(prompt string, def int) (int, error) {
	s := strings.TrimSpace(ask(prompt))
	if s == "" {
		return def, nil
	}
	return strconv.Atoi(s)
}

// parseFloat читает число с плавающей точкой (запятая допускается);
// пустой ввод даёт def.
func parseFloat(prompt string, def float64) (float64, error) {
	s := strings.TrimSpace(ask(prompt))
	if s == "" {
		return def, nil
	}
	s = strings.ReplaceAll(s, ",", ".")
	return strconv.ParseFloat(s, 64)
}

// generateSet запрашивает параметры и генерирует набор величин.
func generateSet() {
	fmt.Println("\n— Генерация набора —")
	n, _ := parseInt("Количество величин N (по умолчанию 200)", 200)
	pmin, _ := parseFloat("p min (по умолчанию 0.01)", 0.01)
	pmax, _ := parseFloat("p max (по умолчанию 0.99)", 0.99)
	kmin, _ := parseInt("k min (по умолчанию 1)", 1)
	kmax, _ := parseInt("k max (по умолчанию 50)", 50)
	seed, _ := parseInt("seed (по умолчанию 1)", 1)

	cfg := generator.Config{
		N: n, PMin: pmin, PMax: pmax,
		KMin: kmin, KMax: kmax, Seed: int64(seed),
	}
	generated, err := generator.Generate(cfg)
	if err != nil {
		fmt.Println("Ошибка генерации:", err)
		return
	}
	items = generated
	fmt.Printf("Сгенерировано величин: %d\n", len(items))
}

// operate запрашивает две величины и операцию, затем выводит результат.
func operate() {
	fmt.Println("\n— Операции над величинами —")
	if len(items) == 0 {
		fmt.Println("Сначала сгенерируйте набор (пункт 1).")
		return
	}
	xID, _ := parseInt("Номер первой величины X (1.."+strconv.Itoa(len(items))+")", 1)
	yID, _ := parseInt("Номер второй величины Y (1.."+strconv.Itoa(len(items))+")", 2)
	if xID < 1 || xID > len(items) || yID < 1 || yID > len(items) {
		fmt.Println("Номер вне допустимого диапазона.")
		return
	}
	x, y := items[xID-1], items[yID-1]
	fmt.Printf("X (id=%d): c = %.4f\n", x.ID, x.Centroid())
	fmt.Printf("Y (id=%d): c = %.4f\n", y.ID, y.Centroid())

	opS := strings.TrimSpace(ask("Операция + - * / (по умолчанию +)"))
	if opS == "" {
		opS = "+"
	}
	var op fuzzy.Op
	switch opS {
	case "+":
		op = fuzzy.OpAdd
	case "-":
		op = fuzzy.OpSub
	case "*":
		op = fuzzy.OpMul
	case "/":
		op = fuzzy.OpDiv
	default:
		fmt.Println("Неизвестная операция.")
		return
	}

	r, err := fuzzy.Apply(op, x, y)
	if err != nil {
		fmt.Println("Ошибка операции:", err)
		return
	}
	alpha, _ := parseFloat("Уровень α для вывода среза (по умолчанию 0.7)", 0.7)
	cut := r.CutAt(alpha)
	fmt.Printf("X %s Y: при α=%.2f срез [%.4f; %.4f], носитель [%.4f; %.4f], центр %.4f\n",
		op, alpha, cut.Lo, cut.Hi, r.Support().Lo, r.Support().Hi, r.Centroid())
}

// viewItem выводит подробную информацию об одной величине: параметры,
// функцию принадлежности на нескольких точках, α-срез, длину и центр.
func viewItem() {
	fmt.Println("\n— Просмотр величины —")
	if len(items) == 0 {
		fmt.Println("Сначала сгенерируйте набор (пункт 1).")
		return
	}
	n, _ := parseInt("Номер величины (1.."+strconv.Itoa(len(items))+")", 1)
	if n < 1 || n > len(items) {
		fmt.Println("Номер вне допустимого диапазона.")
		return
	}
	g := items[n-1]
	alpha, _ := parseFloat("Уровень α (по умолчанию 0.7)", 0.7)

	fmt.Printf("Величина #%d: p = %.4f, носитель [%d; %d]\n", g.ID, g.P, g.KMin, g.KMax)
	fmt.Printf("Центр тяжести c = %.4f\n", g.Centroid())

	cut, err := g.Cut(alpha)
	if err != nil {
		fmt.Println("Ошибка вычисления среза:", err)
		return
	}
	l, _ := g.Length(alpha)
	fmt.Printf("При α=%.2f: срез A=%.4f, B=%.4f, длина L(α)=%.4f\n", alpha, cut.Lo, cut.Hi, l)

	// Функция принадлежности на нескольких точках носителя.
	fmt.Println("μ(k):")
	steps := 10
	for s := 0; s <= steps; s++ {
		k := float64(g.KMin) + float64(s)*(float64(g.KMax-g.KMin))/float64(steps)
		fmt.Printf("  μ(%.2f) = %.4f\n", k, g.Membership(k))
	}
	fmt.Println()
}

// clusterize запрашивает параметры и кластеризует текущий набор.
func clusterize() {
	fmt.Println("\n— Кластеризация —")
	if len(items) < 2 {
		fmt.Println("Нужно минимум 2 величины (пункт 1).")
		return
	}
	fmt.Println("Критерий: 1 — L(α), 2 — центр тяжести, 3 — B(α)")
	critS, _ := parseInt("Критерий (по умолчанию 1)", 1)
	var crit cluster.Criterion
	switch critS {
	case 1:
		crit = cluster.CriterionLength
	case 2:
		crit = cluster.CriterionCentroid
	case 3:
		crit = cluster.CriterionRight
	default:
		fmt.Println("Неизвестный критерий.")
		return
	}
	alpha, _ := parseFloat("Уровень α (по умолчанию 0.7)", 0.7)
	k, _ := parseInt("Число кластеров k (по умолчанию 3)", 3)
	seed, _ := parseInt("seed KMeans (по умолчанию 1)", 1)

	res, err := cluster.Run(items, cluster.Config{
		Criterion: crit,
		Alpha:     alpha,
		K:         k,
		Seed:      int64(seed),
	})
	if err != nil {
		fmt.Println("Ошибка кластеризации:", err)
		return
	}
	fmt.Printf("Кластеры: использовано %d (запрошено %d), инерция %.4f, критерий %s\n",
		res.KUsed, res.KRequested, res.Inertia, res.Criterion.String())
	for _, w := range res.Warnings {
		fmt.Println("Предупреждение:", w)
	}
	for i, s := range res.Summaries {
		fmt.Printf("Кластер %d: размер %d, min %.4f, max %.4f, среднее %.4f\n",
			i, s.Size, s.Min, s.Max, s.Mean)
	}
	fmt.Println()
}