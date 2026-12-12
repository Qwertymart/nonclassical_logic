// Файл plots.go содержит функции построения графиков через gonum.org/v1/plot.
// Все функции принимают данные и размер в пикселях и возвращают image.Image,
// которое отображается в Fyne через canvas.NewImageFromImage.
// Подписи осей и заголовки — на русском; шрифт Liberation (по умолчанию
// в gonum) поддерживает кириллицу.
package gui

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"sort"
	"strconv"

	"gonum.org/v1/plot"
	"gonum.org/v1/plot/plotter"
	"gonum.org/v1/plot/vg"
	"gonum.org/v1/plot/vg/draw"
	"gonum.org/v1/plot/vg/vgimg"

	"fuzzygeo/cluster"
	"fuzzygeo/fuzzy"
)

// plotWidth, plotHeight — размеры графиков по умолчанию (пиксели).
const (
	plotWidth  = 960
	plotHeight = 600
)

// plotColors — палитра из 10 различимых цветов для кластеров.
var plotColors = []color.Color{
	color.RGBA{R: 0xE6, G: 0x1C, B: 0x1C, A: 0xFF}, // красный
	color.RGBA{R: 0x1F, G: 0x77, B: 0xB4, A: 0xFF}, // синий
	color.RGBA{R: 0x2C, G: 0xA0, B: 0x2C, A: 0xFF}, // зелёный
	color.RGBA{R: 0xE3, G: 0x77, B: 0xC2, A: 0xFF}, // розовый
	color.RGBA{R: 0xFF, G: 0x7F, B: 0x0E, A: 0xFF}, // оранжевый
	color.RGBA{R: 0x94, G: 0x6B, B: 0xBD, A: 0xFF}, // фиолетовый
	color.RGBA{R: 0x17, G: 0xBE, B: 0xCF, A: 0xFF}, // голубой
	color.RGBA{R: 0xBC, G: 0xBD, B: 0x22, A: 0xFF}, // оливковый
	color.RGBA{R: 0x8C, G: 0x56, B: 0x4B, A: 0xFF}, // коричневый
	color.RGBA{R: 0x7F, G: 0x7F, B: 0x7F, A: 0xFF}, // серый
}

// clusterColor возвращает цвет кластера l (с зацикливанием по палитре).
func clusterColor(l int) color.Color {
	if l < 0 || l >= len(plotColors) {
		return plotColors[len(plotColors)-1]
	}
	return plotColors[l]
}

// grayColor — цвет «не участвовавших» в кластеризации величин.
var grayColor = color.RGBA{R: 0xA0, G: 0xA0, B: 0xA0, A: 0xFF}

// niceIntStep возвращает целый шаг сетки (не меньше 1), дающий не более
// want делений на интервале [min, max].
func niceIntStep(min, max float64, want int) float64 {
	if want < 1 || max <= min {
		return 1
	}
	raw := (max - min) / float64(want)
	mag := math.Pow10(int(math.Floor(math.Log10(raw))))
	norm := raw / mag
	var step float64
	switch {
	case norm < 1.5:
		step = 1
	case norm < 3:
		step = 2
	case norm < 7:
		step = 5
	default:
		step = 10
	}
	s := step * mag
	if s < 1 {
		s = 1
	}
	return math.Floor(s)
}

// denseTicks возвращает маркер делений с плотной сеткой целых чисел
// (до ~15 меток на ось, подписи без дробной части).
func denseTicks() plot.Ticker {
	return plot.TickerFunc(func(min, max float64) []plot.Tick {
		if max <= min {
			return nil
		}
		step := niceIntStep(min, max, 15)
		start := math.Ceil(min/step) * step
		var out []plot.Tick
		for v := start; v <= max+1e-9; v += step {
			out = append(out, plot.Tick{Value: v, Label: strconv.FormatInt(int64(math.Round(v)), 10)})
		}
		return out
	})
}

// newPlot создаёт график с русскими подписями осей и заголовком.
// Оси получают плотную сетку делений (до ~15 меток на ось).
func newPlot(title, xlabel, ylabel string) *plot.Plot {
	p := plot.New()
	p.Title.Text = title
	p.X.Label.Text = xlabel
	p.Y.Label.Text = ylabel
	p.X.Tick.Marker = denseTicks()
	p.Y.Tick.Marker = denseTicks()
	return p
}

// emptyRGBA возвращает небольшое пустое изображение (для сброса холста).
func emptyRGBA() image.Image {
	return image.NewRGBA(image.Rect(0, 0, 10, 10))
}

// renderImage отрисовывает график p в изображение размером w×h пикселей.
func renderImage(p *plot.Plot, w, h int) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	canvas := vgimg.NewWith(vgimg.UseImage(img))
	p.Draw(draw.New(canvas))
	return canvas.Image()
}

// xyPoints преобразует два слайса в plotter.XYs.
func xyPoints(xs, ys []float64) plotter.XYs {
	pts := make(plotter.XYs, len(xs))
	for i := range xs {
		pts[i].X = xs[i]
		pts[i].Y = ys[i]
	}
	return pts
}

// addLine добавляет ломаную линию на график и возвращает её (для легенды).
func addLine(p *plot.Plot, xs, ys []float64, col color.Color, width float64, dashed bool) *plotter.Line {
	line, err := plotter.NewLine(xyPoints(xs, ys))
	if err != nil {
		return nil
	}
	line.Color = col
	line.Width = vg.Points(width)
	if dashed {
		line.Dashes = []vg.Length{vg.Points(6), vg.Points(4)}
	}
	p.Add(line)
	return line
}

// addPoints добавляет точки-маркеры на график.
func addPoints(p *plot.Plot, xs, ys []float64, col color.Color, radius float64) {
	sc, err := plotter.NewScatter(xyPoints(xs, ys))
	if err != nil {
		return
	}
	sc.GlyphStyle.Color = col
	sc.GlyphStyle.Radius = vg.Points(radius)
	p.Add(sc)
}

// addSegmentsX рисует горизонтальные отрезки [Lo, Hi] на уровне Y.
func addSegmentsX(p *plot.Plot, los, his, ys []float64, col color.Color) {
	for i := range ys {
		line, err := plotter.NewLine(plotter.XYs{{X: los[i], Y: ys[i]}, {X: his[i], Y: ys[i]}})
		if err != nil {
			continue
		}
		line.Color = col
		line.Width = vg.Points(2.5)
		p.Add(line)
	}
}

// addVLine добавляет вертикальную пунктирную линию (границу кластера).
func addVLine(p *plot.Plot, x float64, col color.Color) {
	line, err := plotter.NewLine(plotter.XYs{{X: x, Y: p.Y.Min}, {X: x, Y: p.Y.Max}})
	if err != nil {
		return
	}
	line.Color = col
	line.Width = vg.Points(1.5)
	line.Dashes = []vg.Length{vg.Points(6), vg.Points(4)}
	p.Add(line)
}

// addHLine добавляет горизонтальную пунктирную линию (порог отбора).
func addHLine(p *plot.Plot, y float64, col color.Color) {
	line, err := plotter.NewLine(plotter.XYs{{X: p.X.Min, Y: y}, {X: p.X.Max, Y: y}})
	if err != nil {
		return
	}
	line.Color = col
	line.Width = vg.Points(1.5)
	line.Dashes = []vg.Length{vg.Points(6), vg.Points(4)}
	p.Add(line)
}

// PlotMembership строит график функций принадлежности μ(k).
// Параметр selected — множество индексов (0..len-1) величин, которые нужно
// выделить: каждая рисуется своим цветом с подписью в легенде. Если selected
// равен nil или пуст, рисуются все функции принадлежности. Если labels не nil,
// кривые окрашиваются цветами кластеров. rejected — множество id величин,
// которые закрашиваются серым (не меняя цветов остальных); может быть nil.
func PlotMembership(items []fuzzy.Geometric, selected map[int]bool, alpha float64, labels []int, rejected map[int]bool) image.Image {
	p := newPlot("Функции принадлежности μ(k)", "k", "μ(k)")
	if len(items) == 0 {
		return renderImage(p, plotWidth, plotHeight)
	}

	highlight := len(selected) > 0
	drawIndices := make([]int, 0, len(items))
	if highlight {
		for i := range items {
			if selected[i] {
				drawIndices = append(drawIndices, i)
			}
		}
	} else {
		for i := range items {
			drawIndices = append(drawIndices, i)
		}
	}

	for _, i := range drawIndices {
		g := items[i]
		xs, ys := membershipCurve(g)
		col := color.Color(grayColor)
		width := 2.0
		switch {
		case highlight:
			col = clusterColor(i)
			width = 4.0
		case rejected[g.ID]:
			col = grayColor
		case labels != nil:
			col = clusterColor(labels[i])
		}
		line := addLine(p, xs, ys, col, width, false)
		if highlight {
			p.Legend.Add(fmt.Sprintf("№%d, p = %.3g", g.ID, g.P), line)
		}
	}
	if highlight {
		p.Legend.Top = true
	}

	// Линия уровня α.
	p.Add(plotter.NewFunction(func(k float64) float64 { return alpha }))

	return renderImage(p, plotWidth, plotHeight)
}

// membershipCurve возвращает набор точек (k, μ(k)) для величины g.
func membershipCurve(g fuzzy.Geometric) ([]float64, []float64) {
	steps := 400
	xs := make([]float64, 0, steps+2)
	ys := make([]float64, 0, steps+2)
	for s := 0; s <= steps; s++ {
		k := float64(g.KMin) + float64(s)*(float64(g.KMax-g.KMin))/float64(steps)
		xs = append(xs, k)
		ys = append(ys, g.Membership(k))
	}
	return xs, ys
}

// PlotCut строит α-срез одной величины с подписями A и B.
func PlotCut(g fuzzy.Geometric, alpha float64) image.Image {
	p := newPlot(fmt.Sprintf("α-срез величины #%d при α=%.2f", g.ID, alpha), "k", "μ(k)")
	steps := 300
	xs := make([]float64, 0, steps+2)
	ys := make([]float64, 0, steps+2)
	for s := 0; s <= steps; s++ {
		k := float64(g.KMin) + float64(s)*(float64(g.KMax-g.KMin))/float64(steps)
		xs = append(xs, k)
		ys = append(ys, g.Membership(k))
	}
	addLine(p, xs, ys, color.RGBA{R: 0x1F, G: 0x77, B: 0xB4, A: 0xFF}, 3, false)
	p.Add(plotter.NewFunction(func(k float64) float64 { return alpha }))

	cut, err := g.Cut(alpha)
	if err != nil {
		return renderImage(p, plotWidth, plotHeight)
	}
	// Заливка области среза.
	bl := []plotter.XYs{{{X: cut.Lo, Y: 0}, {X: cut.Lo, Y: alpha},
		{X: cut.Hi, Y: alpha}, {X: cut.Hi, Y: 0}}}
	for _, b := range bl {
		poly, err := plotter.NewPolygon(b)
		if err != nil {
			continue
		}
		poly.Color = color.RGBA{R: 0x1F, G: 0x77, B: 0xB4, A: 0x40}
		poly.LineStyle.Color = color.Transparent
		p.Add(poly)
	}
	// Подписи A и B.
	_ = fmt.Sprintf("A=%.2f B=%.2f", cut.Lo, cut.Hi)
	p.Title.Text = fmt.Sprintf("α-срез #%d: A=%.2f, B=%.2f при α=%.2f", g.ID, cut.Lo, cut.Hi, alpha)
	return renderImage(p, plotWidth, plotHeight)
}

// PlotCutsMany строит горизонтальные отрезки — α-срезы многих величин
// с подписью «№, A, B». consecutive — сколько величин показывать подряд.
func PlotCutsMany(items []fuzzy.Geometric, alpha float64, consecutive int, labels []int) image.Image {
	p := newPlot(fmt.Sprintf("α-срезы величин (α=%.2f)", alpha), "k", "№ величины")
	if len(items) == 0 {
		return renderImage(p, plotWidth, plotHeight)
	}
	if consecutive > len(items) {
		consecutive = len(items)
	}
	los := make([]float64, 0, consecutive)
	his := make([]float64, 0, consecutive)
	ys := make([]float64, 0, consecutive)
	for i := 0; i < consecutive; i++ {
		g := items[i]
		cut, err := g.Cut(alpha)
		if err != nil {
			continue
		}
		los = append(los, cut.Lo)
		his = append(his, cut.Hi)
		ys = append(ys, float64(i))
	}
	addSegmentsX(p, los, his, ys, color.RGBA{R: 0x1F, G: 0x77, B: 0xB4, A: 0xFF})
	_ = labels
	return renderImage(p, plotWidth, plotHeight)
}

// PlotCentroids строит центры тяжести величин в порядке возрастания.
// labels — метки кластеров (nil — один цвет); rejected — множество id
// величин, закрашиваемых серым (не меняя цветов остальных); может быть nil.
// threshold, если не NaN, отмечает горизонтальной линией порог отбора F·Vmax.
func PlotCentroids(items []fuzzy.Geometric, labels []int, rejected map[int]bool, threshold float64) image.Image {
	p := newPlot("Центры тяжести величин", "№ по возрастанию", "центр тяжести c")
	if len(items) == 0 {
		return renderImage(p, plotWidth, plotHeight)
	}
	type cv struct {
		c     float64
		label int
		id    int
	}
	cvs := make([]cv, 0, len(items))
	for i, g := range items {
		l := -1
		if labels != nil {
			l = labels[i]
		}
		cvs = append(cvs, cv{g.Centroid(), l, g.ID})
	}
	sort.Slice(cvs, func(i, j int) bool { return cvs[i].c < cvs[j].c })
	for i := range cvs {
		col := color.Color(color.RGBA{R: 0x1F, G: 0x77, B: 0xB4, A: 0xFF})
		if rejected[cvs[i].id] {
			col = grayColor
		} else if labels != nil {
			col = clusterColor(cvs[i].label)
		}
		addPoints(p, []float64{float64(i)}, []float64{cvs[i].c}, col, 4)
	}
	// Порог отбора — красная горизонтальная линия поверх.
	if !math.IsNaN(threshold) {
		addHLine(p, threshold, color.RGBA{R: 0xD6, G: 0x27, B: 0x28, A: 0xFF})
	}
	return renderImage(p, plotWidth, plotHeight)
}

// PlotClusterBand строит 1D-полосу кластеров: точки на оси признака,
// окрашенные по кластерам, с пунктирными границами между ними.
// rejected — множество id величин, которые закрашиваются серым (не меняя
// цветов остальных); может быть nil. threshold, если не NaN, отмечает
// вертикальной линией порог отбора F·Vmax.
func PlotClusterBand(res *cluster.Result, rejected map[int]bool, threshold float64) image.Image {
	p := newPlot("Кластеры (1D-полоса)", "значение признака", "")
	if res == nil {
		return renderImage(p, plotWidth, plotHeight)
	}
	// Точки, сгруппированные по кластерам.
	groups := make(map[int][]int)
	for i, l := range res.Labels {
		groups[l] = append(groups[l], i)
	}
	for l := 0; l < res.KUsed; l++ {
		col := clusterColor(l)
		for _, i := range groups[l] {
			if rejected[res.IDs[i]] {
				col = grayColor
			}
			addPoints(p, []float64{res.Values[i]}, []float64{0.05 + float64(i)*0.06}, col, 4)
			if rejected[res.IDs[i]] {
				col = clusterColor(l)
			}
		}
		// Центр кластера — вертикальная метка.
		addPoints(p, []float64{res.Centers[l]}, []float64{-0.05}, clusterColor(l), 6)
	}
	// Границы.
	for _, b := range res.Boundaries {
		addVLine(p, b, color.RGBA{R: 0x40, G: 0x40, B: 0x40, A: 0xFF})
	}
	// Порог отбора — красная вертикальная линия поверх.
	if !math.IsNaN(threshold) {
		addVLine(p, threshold, color.RGBA{R: 0xD6, G: 0x27, B: 0x28, A: 0xFF})
	}
	return renderImage(p, plotWidth, plotHeight)
}

// PlotOperation строит график границ A(α) и B(α) для X, Y и результата
// по оси α (ось X — k, ось Y — α), с заливкой области между границами.
func PlotOperation(x, y fuzzy.Geometric, r *fuzzy.Result, op fuzzy.Op) image.Image {
	p := newPlot("Срезы X "+op.String()+" Y по уровням α", "k", "α")
	grid := fuzzy.AlphaGrid()

	// Результат — заливка области.
	if r != nil {
		bl := make(plotter.XYs, 0, 2*len(grid)+1)
		for i := range grid {
			bl = append(bl, plotter.XY{X: r.Cuts[i].Hi, Y: grid[i]})
		}
		for i := len(grid) - 1; i >= 0; i-- {
			bl = append(bl, plotter.XY{X: r.Cuts[i].Lo, Y: grid[i]})
		}
		poly, err := plotter.NewPolygon(bl)
		if err == nil {
			poly.Color = color.RGBA{R: 0x2C, G: 0xA0, B: 0x2C, A: 0x40}
			poly.LineStyle.Color = color.Transparent
			p.Add(poly)
		}
	}
	// Границы X, Y.
	drawResultBounds(p, "X", x)
	drawResultBounds(p, "Y", y)
	return renderImage(p, plotWidth, plotHeight)
}

// drawResultBounds рисует кривые A(α) и B(α) для величины в Result-форме.
func drawResultBounds(p *plot.Plot, name string, g fuzzy.Geometric) {
	grid := fuzzy.AlphaGrid()
	los := make([]float64, len(grid))
	his := make([]float64, len(grid))
	for i, a := range grid {
		c, err := g.Cut(a)
		if err != nil {
			return
		}
		los[i] = c.Lo
		his[i] = c.Hi
	}
	addLine(p, his, grid, color.RGBA{R: 0x1F, G: 0x77, B: 0xB4, A: 0xFF}, 2, false)
	addLine(p, los, grid, color.RGBA{R: 0x1F, G: 0x77, B: 0xB4, A: 0xFF}, 2, true)
	_ = name
}
