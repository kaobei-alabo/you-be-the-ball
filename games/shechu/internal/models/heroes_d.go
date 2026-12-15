package models

import "math"

// The other four of M4: 專案經理, 法務, 行銷, 秘書.

// lookPM: 專案經理, shoulder-length dark-brown hair with straight bangs
// and an orange clip, a pale-blue shirt with darker stripes and a white
// collar, the company lanyard, a watch, dark trousers, a pad of yellow
// sticky notes in her right hand and three more notes stuck on her.
func lookPM() *look {
	// A mustard striped shirt, the colour of her sticky notes' ink: the pale
	// blue one beside 人資's pale lavender blazer and like brown hair made
	// the two hard to tell apart at 1x (the look review of M4).
	shirt, stripe := hex(0xd8a834), hex(0xa87c1c)
	l := &look{
		skin: hex(0xf2c8a4), hair: hex(0x6a3a28), top: shirt, pants: hex(0x2c3040), shoes: hex(0x3c2c28),
		cuff: hex(0xf4f8fc), build: shape{shoulder: 0.176, waist: 0.136, hip: 0.150, chest: 0.010}, hairCut: bob(1.02), eyeY: -0.08,
		hold:    map[int]v3{hLowerArmR: {-0.65, 0, 0}, hUpperArmR: {0.05, 0.3, 0.05}},
		holdAtk: 0.5, attack: attackThrow,
	}
	l.face = []facePart{blush(hex(0xf0a090), -0.28), mouth(colMouth, -0.43, true)}
	l.torso = func(p *palette, az, y float64) (slot, bool) {
		a := adeg(az)
		switch {
		case y > 1.14 && y < lanyardY && a < 30:
			return p.h(0xf4f8fc), true // the collar
		case y > beltY && y < 0.89:
			return 0, false
		case a < 12:
			return p.c(shirt.scale(1.08)), true // the placket
		case a < 30 || a > 52 && a < 80 || a > 112 && a < 146:
			return p.c(stripe), true
		}
		return belt(p, y, hex(0x1e1a1c))
	}
	l.extras = func(b *body) {
		hairDown(b, 1.24, 1.02)
		hairClip(b, hex(0xf08a30))
		lanyardStrap(b)
		watch(b, hex(0x2a2a30), hex(0xe8e8ec))
		stuckNotes(b)
		b.prop(hLowerArmR, func(h v3) { notePad(b, h) })
	}
	return l
}

// hairClip is a small clip in the hair over her left brow, standing off
// the hair.
func hairClip(b *body, col rgb) {
	c := rawHeadC.add(v3{0.105, 0.105, 0.105})
	b.m.box(v3{-0.035, -0.012, -0.012}, v3{0.035, 0.012, 0.012}, xform(0, 0.8, 0.5, c), one(hHead), without(), allFaces(b.p.c(col)))
}

// stuckNotes are sticky notes stuck on her: two on the shirt's right
// front, one on the left sleeve, each standing 2 cm proud.
func stuckNotes(b *body) {
	z := 0.112 + b.l.build.chest*1.5
	for k, c := range []uint32{0xffe860, 0xff8ab0} {
		at := v3{-0.09 + 0.045*float64(k), 0.975 + 0.075*float64(k), z}
		b.m.box(v3{-0.025, -0.025, -0.02}, v3{0.025, 0.025, badgeProud}, xform(0, 0, 0.15*float64(1-2*k), at), one(hSpine), without(faceNZ), allFaces(b.p.h(c)))
	}
	at := lerp3(b.sk[hUpperArmL].pos, b.sk[hLowerArmL].pos, 0.45)
	b.m.box(v3{at[0] + 0.035, at[1] - 0.025, at[2] - 0.025}, v3{at[0] + 0.072, at[1] + 0.025, at[2] + 0.025}, nil, one(hUpperArmL), without(faceNX), allFaces(b.p.h(0x8ae070)))
}

// notePad is a pad of yellow sticky notes held up facing forward, its
// sheets' edges a paler stripe.
func notePad(b *body, h v3) {
	top, edge := b.p.h(0xffe24a), b.p.h(0xf4d890)
	xf := xform(-0.5, 0.3, 0.1, h.add(v3{0.03, 0.05, 0.03}))
	b.m.box(v3{-0.06, -0.06, -0.02}, v3{0.06, 0.06, 0.02}, xf, one(0), without(), func(f face) slot {
		if f == facePZ || f == faceNZ {
			return top
		}
		return edge
	})
}

// lookLegal: 法務, long straight black hair parted in the middle, thin
// black glasses, a dark suit with a white shirt and a deep red tie, a dark
// skirt and stockings, and a cream envelope with a red wax seal held up.
func lookLegal() *look {
	suit := hex(0x2c2c36)
	l := &look{
		skin: hex(0xdcaa80), hair: hex(0x14121c), top: suit, pants: hex(0x2a2c3c), shoes: hex(0x2a2030),
		cuff: colWhite, legSkin: hex(0x4a4450), build: buildWoman, legs: legSkirt, hairCut: long(), eyeY: -0.06,
		hold:    map[int]v3{hLowerArmR: {-0.85, 0, 0}, hUpperArmR: {0.05, 0.3, 0.05}},
		holdAtk: 0.5, attack: attackThrow,
	}
	tie := hex(0xa8243a)
	l.face = []facePart{mouth(hex(0x9a3a40), -0.45, false)}
	l.torso = func(p *palette, az, y float64) (slot, bool) {
		if s, ok := vNeck(p, az, y, colWhite, suit.scale(0.70), &tie); ok {
			return s, true
		}
		if y < 0.89 {
			return p.h(0x2a2c3c), true
		}
		return 0, false
	}
	l.extras = func(b *body) {
		b.glasses(hex(0x0c0c10), false)
		hairDown(b, 1.06, 1.02)
		b.prop(hLowerArmR, func(h v3) { sealedLetter(b, h) })
	}
	return l
}

// sealedLetter is an envelope held up facing forward, its flap a darker
// band and a fat red wax seal standing off its middle.
func sealedLetter(b *body, h v3) {
	paper, flap, seal := b.p.h(0xf0e6cc), b.p.h(0xd8c8a0), b.p.h(0xc81e2e)
	xf := xform(-0.45, 0.45, 0, h.add(v3{0.045, 0.06, 0.02}))
	b.m.box(v3{-0.085, -0.055, -0.006}, v3{0.085, 0.055, 0.006}, xf, one(0), without(), allFaces(paper))
	b.m.box(v3{-0.085, 0.018, 0.006}, v3{0.085, 0.055, 0.014}, xf, one(0), without(faceNZ), allFaces(flap))
	b.m.sphere(xf(v3{0, 0.02, 0.022}), v3{0.030, 0.030, 0.012}, even(6), polarRows(2), one(0), nil, solid(seal))
}

// lookMarketing: 行銷, wavy golden hair to the shoulders, a hot-pink
// hoodie with a white lining and strings, denim shorts,
// white sneakers, gold hoops and a phone held up at her chest.
func lookMarketing() *look {
	hoodie, white := hex(0xff6aa8), hex(0xfff0f6)
	l := &look{
		skin: hex(0xf6d0b0), hair: hex(0xe0a848), top: hoodie, pants: hex(0x3c5a9a), shoes: hex(0xf4f4f4),
		legSkin: hex(0xf6d0b0), build: shape{shoulder: 0.178, waist: 0.140, hip: 0.150, chest: 0.008}, legs: legShorts, eyeY: -0.08,
		hold:    map[int]v3{hLowerArmR: {-1.25, 0, 0}, hUpperArmR: {-0.05, 0.45, 0}},
		holdAtk: 0.5, attack: attackThrow,
	}
	l.hairCut = hairStyle{
		cover: func(az float64) float64 { return 0.92 + 1.55*smooth(0.35, 1.2, math.Abs(az)) },
		volume: func(az, pol float64) float64 {
			side := smooth(0.4, 1.4, math.Abs(az))
			return 1.12 + 0.06*math.Sin(6*az)*smooth(1.1, 2.0, pol) + 0.18*smooth(1.2, 2.45, pol)*side
		},
	}
	l.face = []facePart{blush(hex(0xf4a0a8), -0.28), mouth(hex(0xc8506a), -0.43, true)}
	l.torso = func(p *palette, az, y float64) (slot, bool) {
		a := adeg(az)
		switch {
		case y > 1.14 && y < lanyardY && a < 30:
			return p.c(white), true // the hood's lining at the neck
		case y > 1.04 && y < 1.14 && a > 12 && a < 30:
			return p.c(white), true // the strings
		case y > 0.89 && y < 1.04 && a < 52:
			return p.c(hoodie.scale(0.84)), true // the front pocket
		case y > beltY && y < 0.89:
			return p.c(hoodie.scale(0.84)), true // the hem band
		}
		return 0, false
	}
	l.extras = func(b *body) {
		hairDown(b, 1.24, 1.10)
		hoops(b, colGold)
		watch(b, colWhite, hex(0x30a0f0))
		b.prop(hLowerArmR, func(h v3) { phone(b, h) })
	}
	return l
}

// phone is a smartphone held up, its screen showing a pink heart.
func phone(b *body, h v3) {
	xf := xform(-0.35, 0, 0, h.add(v3{0, 0.065, 0.02}))
	b.m.box(v3{-0.038, -0.07, -0.009}, v3{0.038, 0.07, 0.009}, xf, one(0), without(), func(f face) slot {
		if f == facePZ {
			return b.p.h(0x30a0f0)
		}
		return b.p.h(0x202028)
	})
	b.m.box(v3{-0.022, -0.02, 0.009}, v3{0.022, 0.024, 0.024}, xf, one(0), without(faceNZ), allFaces(b.p.h(0xff4a8a)))
}

// lookSecretary: 秘書, dark hair pinned up in a bun, a cream cardigan
// over a navy top and a navy skirt, a mustard silk scarf tied in a bow at
// her throat, a pearl necklace (close-ups), and a manila folder held to
// her chest with her left arm.
func lookSecretary() *look {
	cardigan, navy := hex(0xeedfc2), hex(0x2c3a5c)
	l := &look{
		skin: hex(0xf4cca8), hair: hex(0x4a2a20), top: cardigan, pants: navy, shoes: hex(0x2a2030),
		legSkin: hex(0xeac2a0), build: buildWoman, legs: legSkirt, eyeY: -0.07,
		hold:    map[int]v3{hLowerArmL: {-1.55, -0.45, 0}, hUpperArmL: {0.05, -0.5, -0.05}},
		holdAtk: 0.9, attack: attackThrow,
	}
	l.hairCut = hairStyle{
		cover: func(az float64) float64 {
			a := math.Abs(az)
			return 0.82 + 0.55*smooth(0, math.Pi/2, a) + 0.40*smooth(math.Pi/2, math.Pi, a)
		},
		volume: func(az, pol float64) float64 { return 1.07 },
		extra:  bun,
	}
	l.face = []facePart{blush(hex(0xf0a090), -0.27), mouth(hex(0xc04a58), -0.43, false)}
	l.torso = func(p *palette, az, y float64) (slot, bool) {
		a := adeg(az)
		switch {
		case a < 30 && y > 1.04 && y < lanyardY:
			return p.c(navy), true // the top under the cardigan
		case a < 12 && y > 0.89:
			return p.c(cardigan.scale(0.86)), true // the buttoned front
		case y < 0.89:
			return p.c(navy), true
		}
		return 0, false
	}
	l.extras = func(b *body) {
		pearls(b)
		scarfBow(b, hex(0xe0a838))
		b.prop(hLowerArmL, func(h v3) { manilaFolder(b, h) })
	}
	return l
}

// scarfBow is a small silk scarf tied at the throat: a knot and two
// wings, standing off the collar.
func scarfBow(b *body, col rgb) {
	at := v3{0, 1.215, 0.128 + b.l.build.chest}
	b.blob(at, v3{0.026, 0.024, 0.02}, col, hSpine)
	for _, s := range []float64{-1, 1} {
		b.blob(at.add(v3{s * 0.045, -0.006, -0.008}), v3{0.034, 0.022, 0.016}, col.scale(0.88), hSpine)
	}
}

// pearls are a string of white beads round the neck, standing off the
// top; only a close-up has them.
func pearls(b *body) {
	if !b.d.fine {
		return
	}
	s := b.p.h(0xf8f4ec)
	for k := range 7 {
		a := -1.1 + 2.2*float64(k)/6
		c := v3{0.105 * math.Sin(a), 1.235 - 0.03*math.Cos(a), 0.012 + 0.112*math.Cos(a)}
		b.m.sphere(c, v3{0.012, 0.012, 0.012}, even(4), polarRows(2), one(hSpine), nil, solid(s))
	}
}

// manilaFolder is a folder held flat against the chest, a sheet of paper
// showing at its top edge.
func manilaFolder(b *body, h v3) {
	tan, paper := b.p.h(0xe0b860), b.p.c(colPaper)
	xf := xform(-0.2, 0, 0, h.add(v3{-0.07, 0.035, 0.035}))
	b.m.box(v3{-0.085, -0.115, -0.012}, v3{0.085, 0.10, 0.012}, xf, one(0), without(), func(f face) slot {
		if f == facePY {
			return b.p.h(0xc89c48)
		}
		return tan
	})
	b.m.box(v3{-0.07, 0.10, -0.006}, v3{0.06, 0.13, 0.006}, xf, one(0), without(faceNY), allFaces(paper))
	b.m.box(v3{-0.085, 0.10, -0.012}, v3{-0.035, 0.125, 0.012}, xf, one(0), without(faceNY), allFaces(b.p.h(0xd0a850))) // the tab
}
