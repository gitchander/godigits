package main

import (
	"fmt"
	"image/color"
	"math"

	"github.com/fogleman/gg"

	"github.com/gitchander/godigits/dgdr"
	"github.com/gitchander/godigits/geom"
	"github.com/gitchander/godigits/hexagone"
)

func drawSegment_v1(c *gg.Context, ps []Point2f, enabled bool) {

	hexagone.GGDrawPolygon(c, ps)

	if enabled {
		c.SetHexColor("#FF0000")
	} else {
		c.SetHexColor("#DDDDDD")
	}

	if true {
		c.FillPreserve()

		c.SetColor(color.White)
		//c.SetHexColor("#0000FF")
		c.Stroke()
	} else {
		c.Fill()
	}
}

func drawSegment_v2(c *gg.Context, ps []Point2f, enabled bool) {

	hexagone.GGDrawPolygon(c, ps)

	if enabled {
		c.SetHexColor("#FF0000")
	} else {
		c.SetHexColor("#DDDDDD")
	}
	c.Fill()
}

func drawSegment(c *gg.Context, ps []Point2f, enabled bool) {
	// drawSegment_v1(c, ps, enabled)
	drawSegment_v2(c, ps, enabled)
}

//------------------------------------------------------------------------------

func drawSSD_v1(c *gg.Context, x0, y0 float64, digitHeight float64, v uint8) error {

	var (
		nx = 4
		ny = 8

		dx = digitHeight / float64(ny)
		dy = dx

		greedWidth = 0.02 * dx
		lineWidth  = 0.35 * dx
	)

	c.Push()
	defer c.Pop()

	c.Translate(x0, y0)
	c.Scale(dx, dy)

	dgdr.DrawGreedGG(c, nx, ny, greedWidth)

	c.SetLineWidth(lineWidth)

	var (
		// x1 = 0.5
		// x2 = 3.5

		// y1 = 1.0
		// y2 = 4.0
		// y3 = 7.0

		x1 = 1.0
		x2 = 3.0

		y1 = 2.0
		y2 = 4.0
		y3 = 6.0
	)

	c.SetColor(color.Black)

	segmentWidth := 0.5

	if segmentIsOn(v, 'a') {
		drawSegmentTrig(c, Pt(x1, y1), Pt(x2, y1), segmentWidth)
	}
	if segmentIsOn(v, 'b') {
		drawSegmentTrig(c, Pt(x2, y1), Pt(x2, y2), segmentWidth)
	}
	if segmentIsOn(v, 'c') {
		drawSegmentTrig(c, Pt(x2, y2), Pt(x2, y3), segmentWidth)
	}
	if segmentIsOn(v, 'd') {
		drawSegmentTrig(c, Pt(x2, y3), Pt(x1, y3), segmentWidth)
	}
	if segmentIsOn(v, 'e') {
		drawSegmentTrig(c, Pt(x1, y3), Pt(x1, y2), segmentWidth)
	}
	if segmentIsOn(v, 'f') {
		drawSegmentTrig(c, Pt(x1, y2), Pt(x1, y1), segmentWidth)
	}
	if segmentIsOn(v, 'g') {
		drawSegmentTrig(c, Pt(x1, y2), Pt(x2, y2), segmentWidth)
	}

	return nil
}

func drawSSDOptical(c *gg.Context, x0, y0 float64, digitHeight float64, v uint8) error {
	var (
		nx = 4
		ny = 8

		dx = digitHeight / float64(ny)
		dy = dx

		greedWidth = 0.02 * dx
	)

	c.Push()
	defer c.Pop()

	c.Translate(x0, y0)
	c.Scale(dx, dy)

	dgdr.DrawGreedGG(c, nx, ny, greedWidth)

	// 1. Співвідношення сторін ~0.58 (ширина 2.32 при висоті 4.0)
	// Симетрично всередині сітки шириною 4: (4 - 2.32) / 2 = 0.84
	var (
		x1 = 0.84
		x2 = 3.16

		y1 = 2.0
		// 2. Оптичний центр: піднімаємо середню перетинку на ~4% від висоти (з 4.0 до 3.84)
		y2 = 3.84
		y3 = 6.0
	)

	// 3. Оптична компенсація товщини штриха (горизонталі на ~12% тонші за вертикалі)
	var (
		vertWidth   = 0.50
		horizWidth  = 0.44
		centerWidth = 0.42 // центральна перетинка трохи легша, щоб не забивати центр у 18/19
	)

	c.SetColor(color.Black)

	// Горизонтальні сегменти
	if segmentIsOn(v, 'a') {
		drawSegmentTrig(c, Pt(x1, y1), Pt(x2, y1), horizWidth)
	}
	if segmentIsOn(v, 'g') {
		drawSegmentTrig(c, Pt(x1, y2), Pt(x2, y2), centerWidth)
	}
	if segmentIsOn(v, 'd') {
		drawSegmentTrig(c, Pt(x2, y3), Pt(x1, y3), horizWidth)
	}

	// Вертикальні сегменти
	if segmentIsOn(v, 'b') {
		drawSegmentTrig(c, Pt(x2, y1), Pt(x2, y2), vertWidth)
	}
	if segmentIsOn(v, 'c') {
		drawSegmentTrig(c, Pt(x2, y2), Pt(x2, y3), vertWidth)
	}
	if segmentIsOn(v, 'e') {
		drawSegmentTrig(c, Pt(x1, y3), Pt(x1, y2), vertWidth)
	}
	if segmentIsOn(v, 'f') {
		drawSegmentTrig(c, Pt(x1, y2), Pt(x1, y1), vertWidth)
	}

	return nil
}

func drawSSD(c *gg.Context, x0, y0 float64, digitHeight float64, v uint8) error {
	return drawSSD_v1(c, x0, y0, digitHeight, v)
	// return drawSSDOptical(c, x0, y0, digitHeight, v)
}

//------------------------------------------------------------------------------

func drawSegmentTrig(c *gg.Context, a, b Point2f, width float64) {

	if true {
		const (
			koef = 0.03
			//koef = 0.04
		)
		var (
			a1 = geom.PtLerp(a, b, koef)
			b1 = geom.PtLerp(b, a, koef)
		)
		a = a1
		b = b1
	}

	var (
		da     = math.Pi / 4
		radius = width / math.Sqrt2
	)

	// Point a:
	var (
		deltaA = b.Sub(a)
		angleA = math.Atan2(deltaA.Y, deltaA.X)

		a1 = a.Add(geom.PolarToCartesian(geom.MakePolar(radius, angleA+da)))
		a2 = a.Add(geom.PolarToCartesian(geom.MakePolar(radius, angleA-da)))
	)

	// Point b:

	var (
		deltaB = a.Sub(b)
		angleB = math.Atan2(deltaB.Y, deltaB.X)

		b1 = b.Add(geom.PolarToCartesian(geom.MakePolar(radius, angleB+da)))
		b2 = b.Add(geom.PolarToCartesian(geom.MakePolar(radius, angleB-da)))
	)

	c.MoveTo(a.X, a.Y)
	c.LineTo(a1.X, a1.Y)
	c.LineTo(b2.X, b2.Y)
	c.LineTo(b.X, b.Y)
	c.LineTo(b1.X, b1.Y)
	c.LineTo(a2.X, a2.Y)
	c.LineTo(a.X, a.Y)

	c.Fill()
}

func makeImagesSSD() {

	var size float64 = 512 // height

	var (
		nx = 10
		ny = 18
	)

	var (
		//lk = 0.25
		lk = 0.0

		w = size / (float64(ny) + lk)

		lineWidth = w * lk
	)

	var (
		width = ceilInt(w*float64(nx) + lineWidth)

		//height = ceilInt(w*float64(ny) + lineWidth)
		height = ceilInt(size) // w*float64(ny) + lineWidth)
	)

	fmt.Println(width, height)

	c := gg.NewContext(width, height)

	c.Translate(lineWidth/2, lineWidth/2)
	c.Scale(w, w)

	c.SetColor(color.White)
	//c.SetColor(color.Black)
	c.Clear()

	c.SetLineWidth(lineWidth)

	c.SetLineCap(gg.LineCapButt)
	//c.SetLineCap(gg.LineCapRound)
	//c.SetLineCap(gg.LineCapSquare)

	//c.SetLineJoin(gg.LineJoinRound)
	c.SetLineJoin(gg.LineJoinBevel)

	m := map[string][]Point2f{
		"a": []Point2f{Pt(1, 1), Pt(2, 0), Pt(8, 0), Pt(9, 1), Pt(8, 2), Pt(2, 2)},
		"b": []Point2f{Pt(9, 1), Pt(10, 2), Pt(10, 8), Pt(9, 9), Pt(8, 8), Pt(8, 2)},
		"c": []Point2f{Pt(9, 9), Pt(10, 10), Pt(10, 16), Pt(9, 17), Pt(8, 16), Pt(8, 10)},
		"d": []Point2f{Pt(9, 17), Pt(8, 18), Pt(2, 18), Pt(1, 17), Pt(2, 16), Pt(8, 16)},
		"e": []Point2f{Pt(1, 17), Pt(0, 16), Pt(0, 10), Pt(1, 9), Pt(2, 10), Pt(2, 16)},
		"f": []Point2f{Pt(1, 9), Pt(0, 8), Pt(0, 2), Pt(1, 1), Pt(2, 2), Pt(2, 8)},
		"g": []Point2f{Pt(1, 9), Pt(2, 8), Pt(8, 8), Pt(9, 9), Pt(8, 10), Pt(2, 10)},
	}

	drawSegment(c, ShrinkPolygon(m["a"]), true)
	drawSegment(c, ShrinkPolygon(m["b"]), false)
	drawSegment(c, ShrinkPolygon(m["c"]), true)
	drawSegment(c, ShrinkPolygon(m["d"]), true)
	drawSegment(c, ShrinkPolygon(m["e"]), false)
	drawSegment(c, ShrinkPolygon(m["f"]), true)
	drawSegment(c, ShrinkPolygon(m["g"]), true)

	err := c.SavePNG("images/ssd.png")
	checkError(err)
}
