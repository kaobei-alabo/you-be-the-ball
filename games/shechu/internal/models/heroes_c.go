package models

import "math"

// Four of the eight 社畜 of M4: 總務, 稽核, 設計師, 人資 (colours and hair
// from the 2D mock). Torso paint follows heroes_a.go: degrees of azimuth
// and raw heights, every border on a row or column of the play torso.

// lookGeneral: 總務, a stocky man with brown skin and stubble under a
// yellow cap, a green polo with short sleeves, the company lanyard, grey
// work trousers, and the big blue water-cooler bottle carried upright in
// front of his belly on his right forearm (at his side it would not fit
// the 24 px foot at a size that reads).
func lookGeneral() *look {
	polo, skin, cap := hex(0x7aa848), hex(0x8a5a3a), hex(0xf0c030)
	l := &look{
		skin: skin, hair: hex(0x2a2226), top: polo, pants: hex(0x5a5850), shoes: hex(0x4a3a2c),
		build: shape{shoulder: 0.206, waist: 0.170, hip: 0.160, belly: 0.03}, shortSleeves: true, eyeY: -0.10,
		hold:    map[int]v3{hLowerArmR: {-1.35, 0, 0}, hUpperArmR: {0.05, 0.45, -0.02}},
		holdAtk: 0.6, attack: attackChop,
	}
	edge := func(az float64) float64 { return 1.15 + 0.32*smooth(0.5, 2.6, math.Abs(az)) }
	l.hairCut = hatted(crop(), edge, func(az, pol float64) float64 { return 1.13 })
	l.face = []facePart{stubble(skin.scale(0.74)), mouth(colMouth, -0.47, true), hatPaint(cap, rgb{}, edge)}
	l.torso = func(p *palette, az, y float64) (slot, bool) {
		a := adeg(az)
		switch {
		case y > 1.14 && y < lanyardY && a < 30:
			return p.c(polo.scale(1.12)), true // the polo collar
		case a < 12 && y > 1.04:
			return p.c(polo.scale(0.82)), true // the placket
		}
		return belt(p, y, hex(0x3a2c20))
	}
	l.extras = func(b *body) {
		capBrim(b, cap.scale(0.9))
		lanyardStrap(b)
		b.prop(hLowerArmR, func(h v3) { waterJug(b, h) })
	}
	return l
}

// waterJug is the water cooler's big bottle, carried upright with the
// fist round its middle: a navy cap on its neck, pale where it is empty
// and deeper blue below the water line, with a ridge round its middle.
func waterJug(b *body, h v3) {
	air, water, ridge, cap := b.p.h(0xc4e8fa), b.p.h(0x5ab4ee), b.p.h(0x3a94d8), b.p.h(0x1e3c8a)
	c := h.add(v3{0.085, 0.02, -0.01})
	ys := []float64{0.22, 0.18, 0.11, 0.055, -0.045, -0.15}
	rs := []float64{0.028, 0.028, 0.088, 0.100, 0.098, 0.094}
	var rings []ring
	for k, y := range ys {
		rings = append(rings, ring{c: c.add(v3{0, y, 0}), rx: rs[k], rz: rs[k]})
	}
	b.m.tube(rings, b.d.prop, 0, 0.004, false, func(q v3) slot {
		switch y := q[1] - c[1]; {
		case y > 0.18:
			return cap
		case y > 0.055:
			return air
		case y > -0.045:
			return ridge
		}
		return water
	})
}

// lookAuditor: 稽核, a sleek red ponytail tied high, dark sunglasses and
// a straight mouth, a belted khaki trench coat whose tails reach the knee
// over dark trousers, the company lanyard, a magnifying glass in her
// right hand.
func lookAuditor() *look {
	coat, inner := hex(0xa08a5a), hex(0x34343e)
	l := &look{
		skin: hex(0xd6a07a), hair: hex(0x9a2e2c), top: coat, pants: inner, shoes: hex(0x2a2226),
		cuff: coat.scale(0.8), build: shape{shoulder: 0.182, waist: 0.140, hip: 0.152, chest: 0.008}, eyeY: -0.06,
		hold:    map[int]v3{hLowerArmR: {-0.55, 0, 0}, hUpperArmR: {0.05, 0, 0.07}},
		holdAtk: 0.4, attack: attackJab,
	}
	l.hairCut = hairStyle{
		cover: func(az float64) float64 {
			a := math.Abs(az)
			return 0.78 + 0.62*smooth(0, math.Pi/2, a) + 0.45*smooth(math.Pi/2, math.Pi, a)
		},
		volume: func(az, pol float64) float64 { return 1.06 },
		extra:  highPony(hex(0x202024)),
	}
	l.face = []facePart{mouth(hex(0x7a3a36), -0.46, false)}
	l.torso = func(p *palette, az, y float64) (slot, bool) {
		if s, ok := vNeck(p, az, y, inner, coat.scale(0.84), nil); ok {
			return s, true
		}
		if y > beltY && y < 0.89 {
			if adeg(az) < 14 {
				return p.c(colGold), true // the buckle
			}
			return p.c(coat.scale(0.72)), true
		}
		return p.c(coat), true // the coat goes on below the belt
	}
	l.extras = func(b *body) {
		shades(b)
		lanyardStrap(b)
		b.flare(0.50, b.p.c(coat.scale(0.94)))
		b.prop(hLowerArmR, func(h v3) { magnifier(b, h) })
	}
	return l
}

// shades are dark sunglasses: two lenses angled round the face on a
// bridge, 1.8 cm off it, with arms back to the ears.
func shades(b *body) {
	lens, frame := b.p.h(0x121216), b.p.h(0x2a2a30)
	y := rawHeadC[1] + b.l.eyeY*rawHeadR[1]
	for _, side := range []float64{-1, 1} {
		fx := 0.31 * side
		fz := math.Sqrt(1 - fx*fx - 0.04)
		at := rawHeadC.add(v3{fx * rawHeadR[0], y - rawHeadC[1], fz*rawHeadR[2] + glassesOff})
		b.m.box(v3{-0.040, -0.026, -0.006}, v3{0.040, 0.022, 0.006}, xform(0, side*0.34, 0, at), one(hHead), without(), allFaces(lens))
		ear := rawHeadC.add(v3{side * rawHeadR[0] * 1.08, y - rawHeadC[1] + 0.01, -0.02})
		out := at.add(v3{side * 0.036, 0.008, -0.016})
		b.m.tube([]ring{{c: out, rx: 0.007, rz: 0.007, w: one(hHead)}, {c: ear, rx: 0.007, rz: 0.007, w: one(hHead)}}, even(3), -1, -1, false, solid(frame))
	}
	z := rawHeadC[2] + rawHeadR[2] + glassesOff
	b.m.box(v3{-0.016, y + 0.004, z - 0.006}, v3{0.016, y + 0.016, z + 0.004}, nil, one(hHead), without(faceNZ), allFaces(frame))
}

// magnifier is a magnifying glass held up: a pale blue lens in a gold
// ring on a dark handle, the lens facing forward.
func magnifier(b *body, h v3) {
	c := h.add(v3{0, 0.15, 0.015})
	var rs []ring
	for k := range 6 {
		a := 2 * math.Pi * float64(k) / 6
		rs = append(rs, ring{c: c.add(v3{0.054 * math.Cos(a), 0.054 * math.Sin(a), 0}), rx: 0.012, rz: 0.012})
	}
	b.m.tube(rs, even(4), -1, -1, true, solid(b.p.c(colGold)))
	b.m.sphere(c, v3{0.046, 0.046, 0.007}, even(6), polarRows(2), one(0), nil, solid(b.p.h(0xbfe4f4)))
	b.m.tube([]ring{{c: h.add(v3{0, -0.045, 0.012}), rx: 0.018, rz: 0.018}, {c: c.add(v3{0, -0.058, 0}), rx: 0.015, rz: 0.015}},
		even(4), 0, -1, false, solid(b.p.h(0x4a2a18)))
}

// lookDesigner: 設計師, long wavy purple hair under a slouchy pink beanie
// with a pompom, a white tee with black stripes, dark jeans, yellow
// sneakers, a drawing tablet in her left hand and a stylus in her right.
func lookDesigner() *look {
	tee, stripe, beanie := hex(0xf4f2ec), hex(0x2a2a3a), hex(0xff6a9a)
	l := &look{
		skin: hex(0xc99268), hair: hex(0x8a4ad0), top: tee, pants: hex(0x2a2a34), shoes: hex(0xf0d040),
		build: buildWoman, shortSleeves: true, eyeY: -0.10,
		hold: map[int]v3{hLowerArmL: {-1.25, -0.55, 0}, hUpperArmL: {0.1, -0.55, -0.07},
			hLowerArmR: {-0.4, 0, 0}, hUpperArmR: {0, 0, 0.06}},
		holdAtk: 0.6, attack: attackThrow,
	}
	edge := func(az float64) float64 { return 0.98 + 0.40*smooth(0.4, 2.4, math.Abs(az)) }
	wavy := hairStyle{
		cover: func(az float64) float64 { return 1.0 + 1.5*smooth(0.30, 1.1, math.Abs(az)) },
		volume: func(az, pol float64) float64 {
			return 1.11 + 0.05*math.Sin(5*az)*smooth(1.2, 2.0, pol) + 0.12*smooth(1.1, 2.3, pol)*smooth(0.4, 1.4, math.Abs(az))
		},
	}
	l.hairCut = hatted(wavy, edge, func(az, pol float64) float64 {
		return 1.17 + 0.10*smooth(1.6, 3.0, math.Abs(az))*smooth(0.2, 0.9, pol) // it slouches at the back
	})
	l.face = []facePart{mouth(colMouth, -0.44, true), hatPaint(beanie, beanie.scale(0.78), edge)}
	l.torso = func(p *palette, az, y float64) (slot, bool) {
		switch {
		case y > 1.04 && y < 1.14, y > beltY && y < 0.89:
			return p.c(stripe), true
		case y < beltY:
			return 0, false
		}
		return p.c(tee), true
	}
	l.extras = func(b *body) {
		pompom(b, beanie.scale(1.08))
		hairDown(b, 1.13, 1.04)
		hoops(b, colGold)
		b.prop(hLowerArmL, func(h v3) { tablet(b, h) })
		b.prop(hLowerArmR, func(h v3) { stylus(b, h) })
	}
	return l
}

// tablet is a drawing tablet held up on the left forearm, its screen of
// bright colour patches facing forward and up for the high camera.
func tablet(b *body, h v3) {
	bezel, screen := b.p.h(0x1c1c22), b.p.h(0xf8f6f0)
	xf := xform(-0.55, 0, 0, h.add(v3{-0.085, 0.05, 0.03}))
	b.m.box(v3{-0.095, -0.07, -0.01}, v3{0.095, 0.07, 0.006}, xf, one(0), without(), func(f face) slot {
		if f == facePZ {
			return screen
		}
		return bezel
	})
	for k, c := range []uint32{0xff4a8a, 0x40c8e8, 0xf8d040} { // the artwork, standing off the screen
		x := -0.065 + 0.045*float64(k)
		y := -0.03 + 0.025*float64(k%2)
		b.m.box(v3{x, y, 0.006}, v3{x + 0.04, y + 0.05, 0.018}, xf, one(0), without(faceNZ), allFaces(b.p.h(c)))
	}
}

// stylus is a pen held point down in the right fist.
func stylus(b *body, h v3) {
	b.m.tube([]ring{
		{c: h.add(v3{0, -0.06, 0.03}), rx: 0.010, rz: 0.010},
		{c: h.add(v3{0.005, 0.09, 0.02}), rx: 0.010, rz: 0.010},
	}, even(4), 0.015, 0, false, solid(b.p.h(0xf0f0f4)))
}

// lookHR: 人資, long light-brown hair parted in the middle, a soft
// lavender blazer over a white blouse, a cream skirt, purple shoes and a
// clipboard held up in her right hand.
func lookHR() *look {
	blazer, blouse := hex(0xb8a4e8), hex(0xfcf8f0)
	l := &look{
		skin: hex(0xf4cca8), hair: hex(0x9a6440), top: blazer, pants: hex(0xe8dcc8), shoes: hex(0x8a6ac0),
		cuff: blouse, legSkin: hex(0xeec6a2), build: buildWoman, legs: legSkirt, hairCut: long(), eyeY: -0.07,
		hold:    map[int]v3{hLowerArmR: {-0.75, 0, 0}, hUpperArmR: {0.05, 0.3, 0.06}},
		holdAtk: 0.6, attack: attackThrow,
	}
	l.face = []facePart{blush(hex(0xf2a0a0), -0.28), mouth(colMouth, -0.43, true)}
	l.torso = func(p *palette, az, y float64) (slot, bool) {
		if adeg(az) < 12 && y > 1.14 && y < 1.25 {
			return p.c(colGold), true // the pendant
		}
		if s, ok := vNeck(p, az, y, blouse, blazer.scale(0.84), nil); ok {
			return s, true
		}
		if y < 0.89 {
			return p.h(0xe8dcc8), true // the skirt's waistband
		}
		return 0, false
	}
	l.extras = func(b *body) {
		hairDown(b, 1.08, 1.0)
		hoops(b, colGold)
		b.prop(hLowerArmR, func(h v3) { clipboard(b, h) })
	}
	return l
}

// clipboard is a brown board with a sheet held by a steel clip, tilted
// back so the camera sees the sheet.
func clipboard(b *body, h v3) {
	board, sheet, clip, line := b.p.h(0xa8743e), b.p.c(colPaper), b.p.h(0xc0c4cc), b.p.h(0x9aa0b4)
	xf := xform(-0.4, 0.35, 0, h.add(v3{0.04, 0.06, 0.02}))
	b.m.box(v3{-0.075, -0.10, -0.008}, v3{0.075, 0.10, 0.004}, xf, one(0), without(), allFaces(board))
	b.m.box(v3{-0.060, -0.088, 0.004}, v3{0.060, 0.075, 0.014}, xf, one(0), without(faceNZ), allFaces(sheet))
	b.m.box(v3{-0.040, -0.010, 0.014}, v3{0.040, 0.004, 0.022}, xf, one(0), without(faceNZ, faceNY), allFaces(line))
	b.m.box(v3{-0.030, 0.070, -0.004}, v3{0.030, 0.105, 0.026}, xf, one(0), without(faceNZ), allFaces(clip))
}
