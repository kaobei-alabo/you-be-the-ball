package models

import "math"

// The other three lifted 社畜: 客服, 會計, 實習生.

// lookService: 客服, a brown ponytail, a headset with a mic boom, a teal
// blouse with a dark collar, a skirt, a desk-phone handset on its coiled
// cord in her right hand.
func lookService() *look {
	teal := hex(0x38b0a8)
	l := &look{
		skin: hex(0xdca47a), hair: hex(0x5a3424), top: teal, pants: hex(0x34385a), shoes: hex(0x2c2830),
		legSkin: hex(0xcf9a72), build: buildWoman, legs: legSkirt, eyeY: -0.06,
		hold:    map[int]v3{hLowerArmR: {-0.6, 0, 0}, hUpperArmR: {0.1, 0, 0.07}},
		holdAtk: 0.3, attack: attackChop,
	}
	l.hairCut = hairStyle{
		cover: func(az float64) float64 {
			a := math.Abs(az)
			return 0.82 + 0.62*smooth(0, math.Pi/2, a) + 0.38*smooth(math.Pi/2, math.Pi, a)
		},
		volume: func(az, pol float64) float64 { return 1.09 + 0.02*math.Sin(pol*2) },
		extra:  ponytail,
	}
	l.face = []facePart{blush(hex(0xf0a090), -0.27), mouth(colMouth, -0.42, false)}
	l.torso = func(p *palette, az, y float64) (slot, bool) {
		a := adeg(az)
		switch {
		case y > 1.14 && y < lanyardY && a < 30:
			return p.h(0x383c4c), true // the collar
		case a < 12 && y > 1.04:
			return p.c(teal.scale(0.8)), true // the placket
		case y < 0.89:
			return p.h(0x34385a), true // the skirt's waistband
		}
		return 0, false
	}
	l.extras = func(b *body) {
		headset(b)
		b.prop(hLowerArmR, func(h v3) { handset(b, h) })
	}
	return l
}

// ponytail hangs from a tie at the back of the crown, swinging with the
// head; its end is weighted half to the spine so it does not leave the back.
func ponytail(b *body) {
	hair, tie := b.p.c(b.l.hair), b.p.h(0x38b0a8)
	pts := []v3{{0, 1.585, -0.160}, {0, 1.53, -0.195}, {0, 1.42, -0.200}, {0, 1.31, -0.180}}
	rad := []float64{0.040, 0.046, 0.040, 0.014}
	rs := make([]ring, len(pts))
	for k, p := range pts {
		w := one(hHead)
		if p[1] < 1.36 {
			w = blend(hHead, hSpine, 0.4)
		}
		rs[k] = ring{c: p, rx: rad[k], rz: rad[k] * 0.85, w: w}
	}
	b.m.tube(rs, b.d.prop, 0, 0, false, func(c v3) slot {
		if c[1] > 1.56 {
			return tie
		}
		return hair
	})
}

// headset: a band over the hair, a cup on each ear and a mic boom round
// the left cheek to the mouth, all standing well off the face.
func headset(b *body) {
	dark, mic := b.p.h(0x383c4c), b.p.h(0xd8d8d0)
	var rs []ring
	for k := range 5 {
		a := -1.62 + 3.24*float64(k)/4
		rs = append(rs, ring{c: rawHeadC.add(v3{rawHeadR[0] * 1.2 * math.Sin(a), rawHeadR[1]*1.2*math.Cos(a) - 0.01, -0.005}), rx: 0.013, rz: 0.020, w: one(hHead)})
	}
	b.m.tube(rs, even(4), -1, -1, false, solid(dark))
	for _, s := range []float64{-1, 1} {
		c := rawHeadC.add(v3{s * rawHeadR[0] * 1.12, -0.02, -0.005})
		b.m.tube([]ring{
			{c: c.add(v3{-s * 0.01, 0, 0}), rx: 0.050, rz: 0.050, w: one(hHead)},
			{c: c.add(v3{s * 0.030, 0, 0}), rx: 0.048, rz: 0.048, w: one(hHead)},
		}, b.d.prop, -1, 0.006, false, solid(dark))
	}
	bp := []v3{
		rawHeadC.add(v3{rawHeadR[0]*1.14 + 0.02, -0.04, 0.03}),
		rawHeadC.add(v3{rawHeadR[0] * 1.02, -0.10, rawHeadR[2] * 0.80}),
		rawHeadC.add(v3{0.06, -0.125, rawHeadR[2] + 0.05}),
	}
	br := make([]ring, len(bp))
	for k, p := range bp {
		br[k] = ring{c: p, rx: 0.009, rz: 0.009, w: one(hHead)}
	}
	b.m.tube(br, even(3), -1, -1, false, solid(dark))
	b.m.sphere(bp[2].add(v3{-0.012, 0, 0.004}), v3{0.022, 0.020, 0.020}, even(4), polarRows(3), one(hHead), nil, solid(mic))
}

// handset is a cream desk-phone handset held upright, its coiled cord
// dangling below.
func handset(b *body, h v3) {
	cream, cord := b.p.h(0xefe4c8), b.p.h(0x303038)
	c := h.add(v3{-0.01, 0, 0.035})
	b.m.tube([]ring{
		{c: c.add(v3{0, 0.12, 0.010}), rx: 0.040, rz: 0.034},
		{c: c.add(v3{0, 0.095, 0.020}), rx: 0.044, rz: 0.044},
		{c: c.add(v3{0, 0.05, 0.008}), rx: 0.026, rz: 0.024},
		{c: c.add(v3{0, -0.05, 0.008}), rx: 0.026, rz: 0.024},
		{c: c.add(v3{0, -0.095, 0.020}), rx: 0.044, rz: 0.044},
		{c: c.add(v3{0, -0.12, 0.010}), rx: 0.040, rz: 0.034},
	}, even(5), 0, 0, false, solid(cream))
	var cr []ring
	for k := range 5 {
		t := float64(k) / 4
		z := 0.0
		if k%2 == 1 {
			z = 0.03
		}
		cr = append(cr, ring{c: c.add(v3{-0.01 + 0.02*t, -0.13 - 0.26*t, z - 0.04*t}), rx: 0.012, rz: 0.012})
	}
	b.m.tube(cr, even(3), -1, 0, false, solid(cord))
}

// lookAccountant: 會計, a dark bob with bangs, round tortoiseshell
// glasses, red lips, a burgundy cardigan over a cream top with a gold
// pendant, a green calculator in her right hand.
func lookAccountant() *look {
	cardigan := hex(0x8a3448)
	l := &look{
		skin: hex(0xf2caa6), hair: hex(0x3a2420), top: cardigan, pants: hex(0x3c3a48), shoes: hex(0x5a3424),
		legSkin: hex(0x3c3a48), build: buildWoman, legs: legSkirt, hairCut: bob(1.12), eyeY: -0.07, noEars: true,
		hold:    map[int]v3{hLowerArmR: {-0.45, 0, 0}, hUpperArmR: {0.05, 0, 0.1}},
		holdAtk: 0.6, attack: attackThrow,
	}
	l.face = []facePart{mouth(hex(0xb83a48), -0.44, false)}
	l.torso = func(p *palette, az, y float64) (slot, bool) {
		a := adeg(az)
		switch {
		case a < 12 && y > 1.14 && y < 1.25:
			return p.c(colGold), true // the pendant
		case a < 30 && y > 1.04 && y < lanyardY:
			return p.h(0xf4ead8), true // the top under the cardigan
		case y > 0.89 && y < 1.04 && a < 52:
			return p.c(cardigan.scale(0.8)), true // the cardigan's buttoned front
		case y < 0.89:
			return p.h(0x3c3a48), true
		}
		return 0, false
	}
	l.extras = func(b *body) {
		b.glasses(hex(0x9a6a3a), true)
		b.prop(hLowerArmR, func(h v3) { calculator(b, h) })
	}
	return l
}

// calculator is held up facing forward, its display and keys standing
// off the case.
func calculator(b *body, h v3) {
	edge, lcd, key, op := b.p.h(0x2e7a52), b.p.h(0xc8d8b0), b.p.h(0xf2f2ec), b.p.h(0xf0a040)
	xf := xform(-0.3, 0, 0, h.add(v3{0.01, 0.05, 0.01}))
	b.m.box(v3{-0.06, -0.085, -0.015}, v3{0.06, 0.085, 0.015}, xf, one(0), without(), func(f face) slot {
		if f == facePZ {
			return b.p.h(0x3aa06a)
		}
		return edge
	})
	b.m.box(v3{-0.045, 0.035, 0.015}, v3{0.045, 0.072, 0.030}, xf, one(0), without(faceNZ), allFaces(lcd))
	for r := range 2 {
		y := -0.065 + 0.045*float64(r)
		b.m.box(v3{-0.045, y, 0.015}, v3{0.015, y + 0.035, 0.028}, xf, one(0), without(faceNZ), allFaces(key))
		b.m.box(v3{0.024, y, 0.015}, v3{0.045, y + 0.035, 0.028}, xf, one(0), without(faceNZ), allFaces(op))
	}
}

// lookIntern: 實習生, a spiky ginger crop, freckles and a grin, a yellow
// tee with a pink bag strap, shorts, white sneakers, a bubble tea.
func lookIntern() *look {
	pink := hex(0xe8486a)
	tee := hex(0xf8e048)
	l := &look{
		skin: hex(0xf4cca8), hair: hex(0xd0904a), top: tee, pants: hex(0x4a78b8), shoes: hex(0xf0f0f0),
		legSkin: hex(0xf4cca8), build: shape{shoulder: 0.180, waist: 0.142, hip: 0.145}, shortSleeves: true,
		legs: legShorts, eyeY: -0.08,
		hold: map[int]v3{hLowerArmR: {-0.3, 0, 0}, hUpperArmR: {0, 0, 0.07}}, holdAtk: 0.4, attack: attackJab,
	}
	l.hairCut = hairStyle{
		cover: func(az float64) float64 {
			a := math.Abs(az)
			return 0.78 + 0.50*smooth(0, math.Pi/2, a) + 0.32*smooth(math.Pi/2, math.Pi, a)
		},
		volume: func(az, pol float64) float64 { return 1.09 + 0.05*smooth(0.9, 0, pol) },
	}
	l.face = []facePart{blush(hex(0xf0a090), -0.28), mouth(colWhite, -0.44, true)}
	l.hairCut.extra = spikes
	l.extras = func(b *body) {
		bagStrap(b, pink)
		b.m.box(v3{0.150, 0.80, -0.06}, v3{0.225, 0.93, 0.07}, nil, one(hHips), without(faceNX), func(f face) slot {
			if f == facePX {
				return b.p.c(pink)
			}
			return b.p.c(pink.scale(0.75))
		})
		b.prop(hLowerArmR, func(h v3) { bubbleTea(b, h, pink) })
	}
	return l
}

// bubbleTea is a tall cup with a domed lid, dark pearls at the bottom and
// a fat pink straw.
func bubbleTea(b *body, h v3, pink rgb) {
	tea, pearls, lid, straw := b.p.h(0xe6c9a0), b.p.h(0x3a2418), b.p.h(0xf4f4f8), b.p.c(pink)
	c := h.add(v3{0.01, 0, 0.03})
	b.m.tube([]ring{
		{c: c.add(v3{0, -0.08, 0}), rx: 0.037, rz: 0.037},
		{c: c.add(v3{0, -0.04, 0}), rx: 0.040, rz: 0.040},
		{c: c.add(v3{0, 0.09, 0}), rx: 0.047, rz: 0.047},
	}, b.d.prop, 0, -1, false, func(q v3) slot {
		if q[1] < c[1]-0.04 {
			return pearls
		}
		return tea
	})
	b.m.sphere(c.add(v3{0, 0.09, 0}), v3{0.048, 0.03, 0.048}, b.d.prop, []float64{0, 0.8, math.Pi / 2, math.Pi}, one(0), nil, solid(lid))
	b.m.tube([]ring{
		{c: c.add(v3{0, 0.10, 0}), rx: 0.011, rz: 0.011},
		{c: c.add(v3{0.02, 0.20, 0.01}), rx: 0.011, rz: 0.011},
	}, even(4), -1, 0, false, solid(straw))
}

// spikes are the intern's tufts: short cones standing out of the crown
// and the fringe.
func spikes(b *body) {
	hair := b.p.c(b.l.hair)
	for _, d := range [][2]float64{{0, 0.25}, {0.9, 0.55}, {-0.9, 0.55}, {0.35, 0.95}, {-0.35, 0.95}, {2.4, 0.7}, {-2.4, 0.7}} {
		az, pol := d[0], d[1]
		dir := v3{math.Sin(pol) * math.Sin(az), math.Cos(pol), math.Sin(pol) * math.Cos(az)}
		base := rawHeadC.add(v3{dir[0] * rawHeadR[0], dir[1] * rawHeadR[1], dir[2] * rawHeadR[2]}.mul(1.02))
		b.m.tube([]ring{{c: base.sub(dir.mul(0.03)), rx: 0.045, rz: 0.045, w: one(hHead)}, {c: base.add(dir.mul(0.02)), rx: 0.035, rz: 0.035, w: one(hHead)}},
			even(4), -1, 0.05, false, solid(hair))
	}
}

// bagStrap runs from the right shoulder across the chest to the bag on
// the left hip, 2.5 cm off the tee.
func bagStrap(b *body, c rgb) {
	pts := []v3{{-0.13, 1.27, 0.087}, {-0.04, 1.13, 0.138}, {0.06, 1.00, 0.128}, {0.15, 0.90, 0.07}}
	rs := make([]ring, len(pts))
	for k, p := range pts {
		w := one(hSpine)
		if p[1] < 0.95 {
			w = blend(hHips, hSpine, 0.5)
		}
		rs[k] = ring{c: p, rx: 0.026, rz: 0.010, w: w}
	}
	b.m.tube(rs, even(4), -1, -1, false, solid(b.p.c(c)))
}
