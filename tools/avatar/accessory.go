package main

// Signature items [spec 16.2]: hats and head accessories are drawn over
// the hair; body accessories over the outfit. Each uses the look's accent
// colour unless it has a natural material (gold hoops, white pearls).

func (f figure) drawHat() {
	a := f.a
	v := f.pos.View
	cx := frameCX
	if v == ViewSide {
		cx = 19
	}
	switch a.Look.Hat {
	case "beanie":
		rib := func(x, y int) (Tone, bool) {
			if x%2 == 0 {
				return ToneShade, true
			}
			return 0, false
		}
		f.p.Add(and(ellipseS(cx, 16, 14.6, 14), above(12)), a.Accent, Opt{Group: gHat, Shade: 2, Tone: f.capTone(cx, 16, 14.6, 14, HairSpec{})})
		f.p.Add(and(ellipseS(cx, 16, 14.6, 14), above(12), func(v vec) bool { return int(v.Y)%4 == 0 && int(v.X)%3 == 0 }), a.Accent, Opt{Group: gHat, Flat: true, FlatT: ToneShade, NoLine: true})
		x0, x1 := 6, 33
		if v == ViewSide {
			x0, x1 = 5, 32
		}
		f.p.Add(roundRectS(x0, 10, x1, 15, 2), a.Accent, Opt{Group: gHat2, Shadow: 2, Tone: rib})
	case "cap":
		f.p.Add(and(ellipseS(cx, 14, 13.9, 11.5), above(12.5)), a.Accent, Opt{Group: gHat, Shade: 2, Tone: f.capTone(cx, 14, 13.9, 11.5, HairSpec{})})
		f.p.Add(roundRectS(int(cx)-1, 2, int(cx), 3, 0.6), a.Accent, Opt{Group: gHat, Flat: true, FlatT: ToneDeep})
		switch v {
		case ViewFront:
			f.line(20, 4, 20, 11, a.Accent, ToneShade, gHat)
			f.p.Add(and(ellipseS(20, 12.5, 14.6, 3.4), below(11)), a.Accent, Opt{Group: gHat2, Shadow: 3, Shade: 1, NoHi: true})
		case ViewSide:
			f.p.Add(and(ellipseS(30, 12.4, 8.5, 2.1), rightOf(22)), a.Accent, Opt{Group: gHat2, Shadow: 3, Shade: 1})
		case ViewBack:
			f.p.Add(ellipseS(20, 11, 3, 1.6), f.a.Hair, Opt{Group: gHat2})
		}
	}
}

func (f figure) drawHeadAccessories() {
	a := f.a
	v := f.pos.View
	if a.Look.Has("headphones") {
		f.headphones()
	}
	if v != ViewBack {
		earX := []float64{8.7, 31.3}
		if v == ViewSide {
			earX = []float64{16.5}
		}
		for _, x := range earX {
			if a.Look.Has("earrings") {
				f.p.Add(ellipseS(x, 26.6, 1.1, 1.1), whiteMat, Opt{Group: gHeadAcc})
			}
			if a.Look.Has("hoops") {
				f.p.Add(minus(ellipseS(x, 28, 2, 2.2), ellipseS(x, 28, 1, 1.2)), goldMat, Opt{Group: gHeadAcc, NoHi: true})
			}
		}
	}
	if a.Look.Has("hairclip") {
		at := map[View]vec{ViewFront: {26.5, 11}, ViewSide: {24, 8}, ViewBack: {13.5, 11}}[v]
		f.p.Add(capsuleS(vec{at.X - 2, at.Y + 1}, vec{at.X + 2, at.Y - 1}, 1.2), a.Accent, Opt{Group: gHeadAcc})
	}
}

func (f figure) headphones() {
	a := f.a
	band := func(cx float64) Shape {
		return and(minus(ellipseS(cx, 17, 15, 14.5), ellipseS(cx, 17, 13.2, 12.7)), above(18))
	}
	switch f.pos.View {
	case ViewSide:
		f.p.Add(lockS(vec{16.5, 18}, vec{16, 6}, vec{20, 2.5}, 3.2), a.Accent, Opt{Group: gHeadAcc, Shade: 1})
		f.p.Add(ellipseS(16.5, 22.5, 4, 4.8), a.Accent, Opt{Group: gHeadAcc2, Shade: 2})
		f.p.Add(ellipseS(16, 22, 2, 2.6), a.Accent, Opt{Group: gHeadAcc2, Flat: true, FlatT: ToneDeep, NoLine: true})
	default:
		f.p.Add(band(20), a.Accent, Opt{Group: gHeadAcc, Shade: 1})
		for _, x := range []int{4, 31} {
			f.p.Add(roundRectS(x, 18, x+4, 27, 2), a.Accent, Opt{Group: gHeadAcc2, Shade: 2})
			f.p.Add(rectS(x+1, 20, x+1, 24), a.Accent, Opt{Group: gHeadAcc2, Flat: true, FlatT: ToneHi, NoLine: true})
		}
	}
}

// bodyAccessories draws lanyards, scarves, collars, straps and necklaces.
func (f figure) bodyAccessories() {
	a := f.a
	v := f.pos.View
	if a.Look.Has("necklace") && v == ViewFront {
		for _, q := range [][2]int{{17, 33}, {18, 34}, {19, 35}, {20, 35}, {21, 34}, {22, 33}} {
			f.dots(goldMat, ToneBase, gBodyAcc, q)
		}
		f.dots(whiteMat, ToneHi, gBodyAcc, [2]int{19, 36}, [2]int{20, 36})
	}
	if a.Look.Has("lanyard") && v != ViewBack {
		f.lanyard()
	}
	if a.Look.Has("scarf") {
		f.scarf()
	}
	if a.Look.Has("fur_collar") {
		f.furCollar()
	}
	if a.Look.Has("bag_strap") {
		f.bagStrap()
	}
}

func (f figure) lanyard() {
	a := f.a
	if f.pos.View == ViewSide {
		f.p.Add(capsuleS(vec{21.5, 31.5}, vec{24, 38}, 0.6), a.Accent, Opt{Group: gBodyAcc, NoLine: true, Flat: true})
		f.p.Add(roundRectS(23, 38, 25, 42, 0.6), whiteMat, Opt{Group: gBodyAcc2, Shade: 1})
		return
	}
	f.p.Add(capsuleS(vec{16.5, 31.5}, vec{19.3, 38.5}, 0.6), a.Accent, Opt{Group: gBodyAcc, NoLine: true, Flat: true})
	f.p.Add(capsuleS(vec{23.5, 31.5}, vec{20.7, 38.5}, 0.6), a.Accent, Opt{Group: gBodyAcc, NoLine: true, Flat: true})
	f.p.Add(roundRectS(18, 39, 21, 43, 0.6), whiteMat, Opt{Group: gBodyAcc2, Shade: 1})
	f.line(18, 39, 21, 39, a.Accent, ToneBase, gBodyAcc2)
	f.line(19, 41, 20, 41, a.Accent, ToneShade, gBodyAcc2)
}

func (f figure) scarf() {
	a := f.a
	knit := func(x, y int) (Tone, bool) {
		if y%2 == 0 {
			return ToneShade, true
		}
		return 0, false
	}
	switch f.pos.View {
	case ViewSide:
		f.p.Add(roundRectS(15, 30, 26, 35, 2.5), a.Accent, Opt{Group: gBodyAcc, Shade: 1, Tone: knit})
		f.p.Add(roundRectS(22, 34, 25, 42, 1), a.Accent, Opt{Group: gBodyAcc2, Shade: 1, Tone: knit})
	case ViewBack:
		f.p.Add(roundRectS(13, 30, 26, 35, 2.5), a.Accent, Opt{Group: gBodyAcc, Shade: 1, Tone: knit})
	default:
		f.p.Add(roundRectS(13, 30, 26, 35, 2.5), a.Accent, Opt{Group: gBodyAcc, Shade: 1, Tone: knit})
		f.p.Add(roundRectS(21, 34, 24, 43, 1), a.Accent, Opt{Group: gBodyAcc2, Shade: 1, Tone: knit})
		f.line(21, 44, 21, 44, a.Accent, ToneDeep, gBodyAcc2)
		f.line(23, 44, 23, 44, a.Accent, ToneDeep, gBodyAcc2)
	}
}

func (f figure) furCollar() {
	a := f.a
	fur := a.Inner
	pts := []vec{{12.5, 31.5}, {14.5, 33.5}, {17, 35}, {20, 35.5}, {23, 35}, {25.5, 33.5}, {27.5, 31.5}}
	if f.pos.View == ViewSide {
		pts = []vec{{14.5, 31.5}, {17, 33.5}, {20, 34.5}, {23, 34}, {25.5, 32}}
	}
	o := Opt{Group: gBodyAcc, Strand: true, Shade: 1}
	for i, q := range pts {
		r := 2.6 + 0.4*float64(i%2)
		f.p.Add(ellipseS(q.X, q.Y, r, r*0.9), fur, o)
	}
}

func (f figure) bagStrap() {
	a := f.a
	switch f.pos.View {
	case ViewFront:
		f.p.Add(capsuleS(vec{14, 32}, vec{26, 44}, 0.9), a.Accent, Opt{Group: gBodyAcc, Shade: 1})
		f.p.Add(roundRectS(25, 42, 30, 47, 1.2), a.Accent, Opt{Group: gBodyAcc2, Shade: 2})
		f.dots(goldMat, ToneBase, gBodyAcc2, [2]int{27, 44})
	case ViewBack:
		f.p.Add(capsuleS(vec{26, 32}, vec{14, 44}, 0.9), a.Accent, Opt{Group: gBodyAcc, Shade: 1})
	default:
		f.p.Add(capsuleS(vec{18, 32}, vec{20, 44}, 0.9), a.Accent, Opt{Group: gBodyAcc, Shade: 1})
		f.p.Add(roundRectS(18, 43, 23, 48, 1.2), a.Accent, Opt{Group: gBodyAcc2, Shade: 2})
	}
}
