package models

import "math"

// The first three lifted 社畜, from the spike's gencast (colours from the
// 2D mock): 主管, 業務, 工程師. Torso paint works in degrees of azimuth
// (0 = the shirt front) and raw heights; the play torso's columns are 0,
// 14, 30, 52 … degrees and its rows end at 0.85, 0.89, 1.04, 1.14, 1.25,
// 1.30, so every border here falls on one.

// adeg is |az| in degrees.
func adeg(az float64) float64 { return math.Abs(az) * 180 / math.Pi }

// vNeck paints an open jacket: a shirt V widening to the collar, an
// optional tie down its middle and lapels beside it.
func vNeck(p *palette, az, y float64, shirt, lapel rgb, tie *rgb) (slot, bool) {
	a := adeg(az)
	if y < 1.04 || y > lanyardY {
		return 0, false
	}
	open := smooth(1.04, 1.20, y)
	switch {
	case tie != nil && a < 12 && y > 1.06:
		return p.c(*tie), true
	case a < 12+22*open:
		return p.c(shirt), true
	case a < 30+22*open && y > 1.06:
		return p.c(lapel), true
	}
	return 0, false
}

// belt paints a belt between the trousers and the top.
func belt(p *palette, y float64, c rgb) (slot, bool) {
	if y > beltY && y < 0.89 {
		return p.c(c), true
	}
	return 0, false
}

// lookManager: 主管, bald with a grey fringe and a big moustache, dark
// suit, white shirt, red tie, a paunch, a rolled report in his right fist.
func lookManager() *look {
	suit := hex(0x2c3248)
	l := &look{
		skin: hex(0xf2c9a4), hair: hex(0x4a4048), top: suit, pants: hex(0x262a3c), shoes: hex(0x3a2420),
		cuff: colWhite, build: shape{shoulder: 0.198, waist: 0.165, hip: 0.158, belly: 0.035},
		hairCut: hairStyle{bald: true}, eyeY: -0.06,
		hold: map[int]v3{hLowerArmR: {-0.2, 0, 0}, hUpperArmR: {0, 0, 0.07}}, holdAtk: 0.3, attack: attackChop,
	}
	tie := hex(0xc8303c)
	l.face = []facePart{fringeBand(hex(0x8a868c)), mouth(colMouth, -0.47, false)}
	l.torso = func(p *palette, az, y float64) (slot, bool) {
		if s, ok := vNeck(p, az, y, colWhite, suit.scale(0.62), &tie); ok {
			return s, true
		}
		return belt(p, y, hex(0x1a1410))
	}
	l.extras = func(b *body) {
		// the moustache: a dark bar under the nose, standing off the lip
		b.blob(rawHeadC.add(v3{0, -0.085, rawHeadR[2] * 0.93}), v3{0.062, 0.022, 0.024}, hex(0x2a2428), hHead)
		b.prop(hLowerArmR, func(h v3) { reportRoll(b, h) })
	}
	return l
}

// reportRoll is the rolled-up report with a red band, held across the
// body from the right fist (shortened from the spike's so a pat stays in
// the foot).
func reportRoll(b *body, h v3) {
	paper, band, end := b.p.c(colPaper), b.p.h(0xc8303c), b.p.h(0xdcdacc)
	dir := v3{0.25, 0.85, 0.45}.unit()
	a, z := h.add(dir.mul(-0.07)), h.add(dir.mul(0.17))
	var rs []ring
	for _, f := range []float64{0, 0.40, 0.55, 1} {
		rs = append(rs, ring{c: lerp3(a, z, f), rx: 0.036, rz: 0.036})
	}
	l := z.sub(a).length()
	b.m.tube(rs, b.d.prop, 0, 0, false, func(c v3) slot {
		f := c.sub(a).dot(dir) / l
		switch {
		case f < 0.01 || f > 0.99:
			return end
		case f > 0.40 && f < 0.55:
			return band
		}
		return paper
	})
}

// lookSales: 業務, slick black hair with a side part, tanned, a grin, an
// orange blazer over a white open-collar shirt, a briefcase.
func lookSales() *look {
	blazer := hex(0xf07a28)
	skin := hex(0xc98a5e)
	l := &look{
		skin: skin, hair: hex(0x17141a), top: blazer, pants: hex(0x3a3448), shoes: hex(0x5a3020),
		cuff: hex(0xf6f4e8), build: buildMan, hairCut: sidePart(0.12), eyeY: -0.06,
		hold: map[int]v3{hLowerArmR: {-0.05, 0, 0}, hUpperArmR: {0, 0, 0.07}}, holdAtk: 0.3, attack: attackChop,
	}
	l.torso = func(p *palette, az, y float64) (slot, bool) {
		if y > 1.14 && y < lanyardY && adeg(az) < 12 {
			return p.c(skin.scale(0.95)), true // the open collar
		}
		if s, ok := vNeck(p, az, y, hex(0xf6f4e8), blazer.scale(0.78), nil); ok {
			return s, true
		}
		return belt(p, y, hex(0x40281a))
	}
	l.face = []facePart{mouth(colWhite, -0.42, true)}
	l.extras = func(b *body) {
		b.prop(hLowerArmR, func(h v3) { briefcase(b, h) })
	}
	return l
}

// briefcase hangs below the right fist, its long side along Z, with a
// handle and gold clasps on the lid edge.
func briefcase(b *body, h v3) {
	brown := hex(0x8a5226)
	side, dark, gold := b.p.c(brown), b.p.c(brown.scale(0.62)), b.p.c(colGold)
	top, x := h[1]-0.07, h[0]+0.01
	b.m.box(v3{x - 0.035, top - 0.18, h[2] - 0.085}, v3{x + 0.035, top, h[2] + 0.085}, nil, one(0), without(faceNY), func(f face) slot {
		if f == facePY {
			return dark
		}
		return side
	})
	for _, dz := range []float64{-0.06, 0.03} { // clasps on the outer face
		b.m.box(v3{x - 0.055, top - 0.05, h[2] + dz}, v3{x - 0.034, top - 0.025, h[2] + dz + 0.03}, nil, one(0), without(facePX), allFaces(gold))
	}
	hd := b.p.h(0x2e1c12)
	b.m.box(v3{x - 0.014, top, h[2] - 0.045}, v3{x + 0.014, top + 0.05, h[2] + 0.045}, nil, one(0), without(faceNY), allFaces(hd))
}

// lookEngineer: 工程師, a mop of dark hair, rectangular glasses, a slate
// hoodie with green strings and hem, headphones round his neck, an open
// laptop held up in his left hand.
func lookEngineer() *look {
	// A light heather-grey hoodie with green strings and hem: the slate one
	// went near-black at night beside 會計's dark cardigan (the look review
	// of M4), and grey is no team's colour.
	hood := hex(0xa8acb4)
	green := hex(0x58c870)
	l := &look{
		skin: hex(0xf0c6a0), hair: hex(0x30262c), top: hood, pants: hex(0x2c3448), shoes: hex(0xc8ccd4),
		build: buildMan, hairCut: mop(), eyeY: -0.05,
		hold:    map[int]v3{hLowerArmL: {-1.2, -0.6, 0}, hUpperArmL: {0.1, -0.6, -0.07}},
		holdAtk: 0.8, attack: attackThrow,
	}
	l.torso = func(p *palette, az, y float64) (slot, bool) {
		a := adeg(az)
		switch {
		case y > 1.14 && y < lanyardY && a < 30:
			return p.c(hood.scale(0.7)), true // the hood's opening
		case y > 1.04 && y < 1.14 && a > 12 && a < 30:
			return p.c(green), true // drawstrings
		case y > 0.89 && y < 1.04 && a < 52:
			return p.c(hood.scale(0.82)), true // the front pocket
		case y > beltY && y < 0.89:
			return p.c(green), true // the hem band
		}
		return 0, false
	}
	l.extras = func(b *body) {
		b.glasses(hex(0x141418), false)
		b.blob(v3{0, 1.27, -0.105}, v3{0.15, 0.07, 0.075}, hood.scale(0.9), hSpine) // the hood on his back
		headphones(b, green)
		b.prop(hLowerArmL, func(h v3) { laptop(b, h, green) })
	}
	return l
}

// headphones lie round the neck: a band in front of the collar and a cup
// on each side.
func headphones(b *body, cup rgb) {
	dark, gr := b.p.h(0x202024), b.p.c(cup)
	var rs []ring
	for k := range 5 {
		a := -1.9 + 3.8*float64(k)/4
		rs = append(rs, ring{c: v3{0.118 * math.Sin(a), 1.335 - 0.02*math.Cos(a), 0.025 + 0.095*math.Cos(a)}, rx: 0.018, rz: 0.018, w: one(hSpine)})
	}
	b.m.tube(rs, even(4), -1, -1, false, solid(dark))
	for _, s := range []float64{-1, 1} {
		c := v3{s * 0.122, 1.32, 0.030}
		b.m.tube([]ring{
			{c: c.add(v3{-s * 0.015, 0, 0}), rx: 0.058, rz: 0.058, w: one(hSpine)},
			{c: c.add(v3{s * 0.028, 0, 0}), rx: 0.062, rz: 0.062, w: one(hSpine)},
		}, b.d.prop, 0, 0.006, false, func(c v3) slot {
			if math.Abs(c[0]) > 0.135 {
				return gr
			}
			return dark
		})
	}
}

// laptop is open on the left forearm like a tray, held at its outer
// edge so it lies across the front of him, its lit screen of green code
// facing forward and up so the high camera sees it.
func laptop(b *body, h v3, green rgb) {
	shell, screen := b.p.h(0x8c9098), b.p.h(0x1e4a34)
	c := h.add(v3{-0.08, 0.02, 0})
	b.m.box(v3{-0.09, -0.008, -0.055}, v3{0.09, 0.008, 0.055}, xform(0, 0, 0, c), one(0), without(), allFaces(b.p.h(0x6c7078)))
	xf := xform(-0.35, 0, 0, c.add(v3{0, 0.008, 0.055}))
	b.m.box(v3{-0.09, 0, -0.016}, v3{0.09, 0.12, 0}, xf, one(0), without(), func(f face) slot {
		if f == facePZ {
			return screen
		}
		return shell
	})
	code := b.p.c(green)
	for k, w := range []float64{0.11, 0.07, 0.09} { // lines of code standing off the screen
		y := 0.085 - 0.03*float64(k)
		b.m.box(v3{-0.07, y, 0}, v3{-0.07 + w, y + 0.012, 0.014}, xf, one(0), without(faceNZ), allFaces(code))
	}
}
