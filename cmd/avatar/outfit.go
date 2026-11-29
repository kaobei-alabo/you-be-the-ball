package main

// Outfit details drawn over the torso: necklines, collars, lapels, hoods,
// plackets, pockets, hems and patterns [spec 16.2]. Coordinates are the
// rest pose; drawBody has already offset the painter by the bob.

// line paints a 1 px crease or seam in tone t of m without outlining it.
func (f figure) line(x0, y0, x1, y1 int, m Mat, t Tone, g int) {
	f.p.Add(rectS(x0, y0, x1, y1), m, Opt{Group: g, Flat: true, FlatT: t, NoLine: true})
}

// dots paints single pixels (buttons, studs) in tone t of m.
func (f figure) dots(m Mat, t Tone, g int, pts ...[2]int) {
	for _, q := range pts {
		f.line(q[0], q[1], q[0], q[1], m, t, g)
	}
}

// patternShape selects the pattern's pixels (in rest coordinates).
func (a Avatar) patternShape() Shape {
	switch a.Look.Pattern {
	case "stripes":
		return func(v vec) bool { return int(v.Y)%3 == 0 }
	case "plaid":
		return func(v vec) bool { return int(v.X)%5 == 1 || int(v.Y)%5 == 2 }
	}
	return func(vec) bool { return false }
}

func (f figure) outfit() {
	a := f.a
	if a.Look.Pattern != "solid" {
		f.p.Add(and(f.torsoShape(), a.patternShape()), a.PatternMat, Opt{Group: gTorso, Flat: true, NoLine: true})
		if a.Look.Pattern == "plaid" { // crossings
			cross := func(v vec) bool { return int(v.X)%5 == 1 && int(v.Y)%5 == 2 }
			f.p.Add(and(f.torsoShape(), cross), a.PatternMat, Opt{Group: gTorso, Flat: true, FlatT: ToneDeep, NoLine: true})
		}
	}
	switch f.pos.View {
	case ViewFront:
		f.outfitFront()
	case ViewBack:
		f.outfitBack()
	default:
		f.outfitSide()
	}
}

// neckline shows skin inside a round collar.
func (f figure) neckline(rx, ry float64) {
	f.p.Add(ellipseS(20, 31.4, rx, ry), f.a.Skin, Opt{Group: gNeck, Shade: 1})
}

// collarPair paints pointed shirt collars either side of the neck.
func (f figure) collarPair(m Mat, big bool) {
	l := []vec{{15, 30.5}, {19.6, 31.5}, {18.4, 35}, {15.5, 34}}
	if big {
		l = []vec{{14.5, 30.5}, {19, 31}, {17.6, 37}, {14.8, 34.5}}
	}
	r := make([]vec, len(l))
	for i, v := range l {
		r[i] = mirrorX(v, frameCX)
	}
	f.p.Add(polyS(l...), m, Opt{Group: gCollar, Shade: 1})
	f.p.Add(polyS(r...), m, Opt{Group: gCollar, Shade: 1})
}

func (f figure) folds() {
	a := f.a
	f.line(15, 40, 15, 41, a.Top, ToneShade, gTorso)
	f.line(16, 42, 16, 42, a.Top, ToneShade, gTorso)
	f.line(24, 40, 24, 41, a.Top, ToneShade, gTorso)
	f.line(23, 42, 23, 42, a.Top, ToneShade, gTorso)
}

func (f figure) outfitFront() {
	a := f.a
	switch a.Look.Outfit {
	case "tee":
		f.neckline(3.7, 2.6)
		f.folds()
	case "polo":
		f.neckline(2.6, 2.4)
		f.collarPair(a.Top, false)
		f.line(20, 33, 20, 36, a.Top, ToneDeep, gTorso)
		f.dots(a.Top, ToneHi, gTorso, [2]int{19, 34}, [2]int{19, 36})
		f.folds()
	case "shirt":
		f.shirtFront()
	case "hoodie":
		f.hoodieFront()
	case "blazer", "suit":
		f.jacketFront()
	case "cardigan":
		f.cardiganFront()
	case "coat":
		f.coatFront()
	}
}

func (f figure) shirtFront() {
	a := f.a
	if a.open() { // worn open over a tee
		f.p.Add(polyS(vec{16.5, 31}, vec{23.5, 31}, vec{22.5, 46}, vec{17.5, 46}), a.Inner, Opt{Group: gInner, Shade: 1})
		f.neckline(2.8, 2.2)
		f.collarPair(a.Top, true)
		return
	}
	f.p.Add(polyS(vec{18, 30}, vec{22, 30}, vec{20, 34}), a.Skin, Opt{Group: gNeck})
	f.collarPair(a.Top, false)
	f.line(20, 35, 20, 44, a.Top, ToneDeep, gTorso)
	f.dots(a.Top, ToneHi, gTorso, [2]int{19, 37}, [2]int{19, 40}, [2]int{19, 43})
	f.line(22, 36, 25, 36, a.Top, ToneDeep, gTorso) // pocket flap
	f.line(22, 37, 22, 38, a.Top, ToneShade, gTorso)
	f.folds()
}

func (f figure) hoodieFront() {
	a := f.a
	f.p.Add(ellipseS(20, 32.4, 8.6, 4), a.Top, Opt{Group: gCollar, Shade: 1, Shadow: 1})
	f.p.Add(ellipseS(20, 32, 5.6, 2.8), a.Inner, Opt{Group: gInner, Shade: 1})
	f.p.Add(ellipseS(20, 31.2, 3.4, 1.9), a.Skin, Opt{Group: gNeck})
	f.p.Add(roundRectS(14, 39, 25, 44, 2), a.Top, Opt{Group: gCollar, Shade: 1}) // kangaroo pocket
	for _, x := range []int{17, 22} {
		f.line(x, 35, x, 39, whiteMat, ToneBase, gBodyAcc)
		f.line(x, 40, x, 40, whiteMat, ToneShade, gBodyAcc)
	}
}

func (f figure) jacketFront() {
	a := f.a
	f.p.Add(polyS(vec{15.5, 30.5}, vec{24.5, 30.5}, vec{20, 42}), a.Inner, Opt{Group: gInner, Shade: 1})
	if a.Look.Outfit == "suit" {
		f.collarPair(a.Inner, false)
		f.p.Add(polyS(vec{18.6, 33}, vec{21.4, 33}, vec{22, 40}, vec{20, 42.5}, vec{18, 40}), a.Accent, Opt{Group: gTie, Shade: 1})
		f.p.Add(roundRectS(19, 31, 20, 33, 0.8), a.Accent, Opt{Group: gTie, Flat: true, FlatT: ToneHi})
	} else {
		f.neckline(3, 2.2)
	}
	lapel := []vec{{14.5, 30.5}, {16.5, 30.5}, {20, 42}, {17, 37.5}, {15.5, 34}}
	r := make([]vec, len(lapel))
	for i, v := range lapel {
		r[i] = mirrorX(v, frameCX)
	}
	f.p.Add(polyS(lapel...), a.Top, Opt{Group: gCollar, Shade: 1})
	f.p.Add(polyS(r...), a.Top, Opt{Group: gCollar, Shade: 1})
	f.dots(a.Top, ToneDeep, gTorso, [2]int{20, 43}, [2]int{19, 43})
	f.line(23, 37, 25, 37, a.Top, ToneDeep, gTorso) // breast pocket
	if a.Look.Outfit == "suit" {
		f.line(24, 35, 25, 36, whiteMat, ToneBase, gBodyAcc) // pocket square
	}
	f.folds()
}

func (f figure) cardiganFront() {
	a := f.a
	f.p.Add(polyS(vec{16.5, 30.5}, vec{23.5, 30.5}, vec{21.5, 46}, vec{18.5, 46}), a.Inner, Opt{Group: gInner, Shade: 1})
	f.neckline(2.8, 2)
	rib := func(v vec) bool { return v.Y > 43 && int(v.X)%2 == 0 }
	f.p.Add(and(f.torsoShape(), rib), a.Top, Opt{Group: gTorso, Flat: true, FlatT: ToneShade, NoLine: true})
	f.dots(a.Top, ToneHi, gTorso, [2]int{17, 35}, [2]int{17, 38}, [2]int{17, 41})
	f.line(13, 38, 15, 38, a.Top, ToneDeep, gTorso)
	f.line(24, 38, 26, 38, a.Top, ToneDeep, gTorso)
}

func (f figure) coatFront() {
	a := f.a
	f.neckline(3, 2.2)
	f.line(20, 34, 20, 49, a.Top, ToneDeep, gTorso)
	f.p.Add(rectS(12, 42, 27, 43), a.Top, Opt{Group: gCollar, Shade: 1}) // belt
	f.dots(goldMat, ToneBase, gBodyAcc, [2]int{19, 42}, [2]int{20, 42}, [2]int{19, 43}, [2]int{20, 43})
	for _, y := range []int{36, 39, 46} {
		f.dots(a.Top, ToneHi, gTorso, [2]int{17, y}, [2]int{22, y})
	}
}

func (f figure) outfitBack() {
	a := f.a
	switch a.Look.Outfit {
	case "hoodie":
		f.p.Add(ellipseS(20, 35, 7, 4.8), a.Top, Opt{Group: gCollar, Shade: 2})
		f.line(17, 34, 22, 34, a.Top, ToneDeep, gCollar)
	case "shirt", "polo":
		f.p.Add(roundRectS(14, 30, 25, 33, 1.5), a.Top, Opt{Group: gCollar, Shade: 1})
		f.line(15, 39, 15, 41, a.Top, ToneShade, gTorso)
		f.line(24, 39, 24, 41, a.Top, ToneShade, gTorso)
	case "blazer", "suit", "coat":
		f.p.Add(roundRectS(14, 30, 25, 33, 1.5), a.Top, Opt{Group: gCollar, Shade: 1})
		f.line(20, 38, 20, 45, a.Top, ToneDeep, gTorso)
		if a.Look.Outfit == "coat" {
			f.p.Add(rectS(12, 42, 27, 43), a.Top, Opt{Group: gCollar, Shade: 1})
		}
	case "cardigan":
		rib := func(v vec) bool { return v.Y > 43 && int(v.X)%2 == 0 }
		f.p.Add(and(f.torsoShape(), rib), a.Top, Opt{Group: gTorso, Flat: true, FlatT: ToneShade, NoLine: true})
	default:
		f.line(16, 33, 23, 33, a.Top, ToneShade, gTorso)
	}
}

func (f figure) outfitSide() {
	a := f.a
	switch a.Look.Outfit {
	case "tee":
		f.p.Add(ellipseS(23.5, 31.6, 2.4, 2), a.Skin, Opt{Group: gNeck})
	case "shirt", "polo":
		f.p.Add(polyS(vec{19, 30.5}, vec{24.5, 31}, vec{24, 34.5}), a.Top, Opt{Group: gCollar, Shade: 1})
		f.line(24, 35, 24, 44, a.Top, ToneDeep, gTorso)
		if a.open() {
			f.p.Add(rectS(23, 33, 25, 45), a.Inner, Opt{Group: gInner, Shade: 1})
		}
	case "hoodie":
		f.p.Add(ellipseS(15.5, 33, 3.6, 3.6), a.Top, Opt{Group: gCollar, Shade: 1})
		f.line(24, 34, 24, 39, whiteMat, ToneBase, gBodyAcc)
		f.p.Add(roundRectS(19, 39, 25, 44, 1.5), a.Top, Opt{Group: gCollar, Shade: 1})
	case "blazer", "suit":
		f.p.Add(polyS(vec{21, 30.5}, vec{25.5, 30.5}, vec{25.5, 40}), a.Inner, Opt{Group: gInner})
		if a.Look.Outfit == "suit" {
			f.p.Add(rectS(24, 32, 25, 40), a.Accent, Opt{Group: gTie, Shade: 1})
		}
		f.line(21, 32, 24, 41, a.Top, ToneDeep, gTorso)
	case "cardigan":
		f.p.Add(rectS(23, 31, 25, 45), a.Inner, Opt{Group: gInner, Shade: 1})
	case "coat":
		f.p.Add(rectS(14, 42, 25, 43), a.Top, Opt{Group: gCollar, Shade: 1})
		f.dots(a.Top, ToneHi, gTorso, [2]int{23, 36}, [2]int{23, 39}, [2]int{23, 46})
	}
}
