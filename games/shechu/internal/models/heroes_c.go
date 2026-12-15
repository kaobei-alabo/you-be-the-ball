package models

import (
	"math"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
)

// The other eight 社畜 until their own models arrive (M4): the real body,
// clips and budget, each in outfit colours of its own and with a simple
// prop of what it attacks with, so all 14 can be told apart on the pick
// screen and in a match.

// stand is a placeholder's look: colours, cut, legwear and its prop.
type stand struct {
	top, pants, hair, skin rgb
	cut                    hairStyle
	legs                   legwear
	woman                  bool
	prop                   func(b *body, h v3)
	attack                 attackStyle
}

func (s stand) look() *look {
	l := &look{
		skin: s.skin, hair: s.hair, top: s.top, pants: s.pants, shoes: hex(0x2c2628),
		legSkin: s.skin.scale(0.94), build: buildMan, legs: s.legs, hairCut: s.cut, eyeY: -0.06,
		hold: map[int]v3{hLowerArmR: {-0.35, 0, 0}, hUpperArmR: {0, 0, 0.07}}, holdAtk: 0.4, attack: s.attack,
	}
	if s.woman {
		l.build = buildWoman
		l.face = []facePart{mouth(hex(0xb04650), -0.43, false)}
	}
	l.extras = func(b *body) {
		// a nose: the placeholder face's one feature beyond the eyes
		b.blob(rawHeadC.add(v3{0, -0.04, rawHeadR[2] * 0.97}), v3{0.022, 0.026, 0.022}, s.skin.scale(0.92), hHead)
		b.prop(hLowerArmR, func(h v3) { s.prop(b, h) })
	}
	return l
}

func placeholders() map[kit.CharID]*look {
	skin, tan := hex(0xf2c8a2), hex(0xd6a27a)
	return map[kit.CharID]*look{
		kit.CharGeneral:   stand{top: hex(0x6a8a3a), pants: hex(0x3a3a30), hair: hex(0x2a2420), skin: tan, cut: crop(), prop: waterJug, attack: attackChop}.look(),
		kit.CharDesigner:  stand{top: hex(0x222228), pants: hex(0x50505a), hair: hex(0x8a3cc8), skin: skin, cut: bob(1.0), woman: true, legs: legSkirt, prop: paintPot, attack: attackThrow}.look(),
		kit.CharHR:        stand{top: hex(0xb89ad8), pants: hex(0x4a4058), hair: hex(0x4a2a1a), skin: skin, cut: long(), woman: true, legs: legSkirt, prop: paperPlane, attack: attackThrow}.look(),
		kit.CharPM:        stand{top: hex(0x3ab0e0), pants: hex(0x34384a), hair: hex(0x1e1a1c), skin: tan, cut: sidePart(0.06), prop: noteStack, attack: attackThrow}.look(),
		kit.CharLegal:     stand{top: hex(0x6a6e78), pants: hex(0x30323a), hair: hex(0x14141a), skin: skin, cut: bob(0.9), woman: true, legs: legSkirt, prop: envelope, attack: attackThrow}.look(),
		kit.CharMarketing: stand{top: hex(0xf06aa8), pants: hex(0xf4f0f0), hair: hex(0xe8c860), skin: skin, cut: long(), woman: true, prop: phone, attack: attackThrow}.look(),
		kit.CharSecretary: stand{top: hex(0xe8dcc0), pants: hex(0x2a2a34), hair: hex(0x5a3020), skin: tan, cut: bob(0.85), woman: true, legs: legSkirt, prop: folder, attack: attackThrow}.look(),
		kit.CharAuditor:   stand{top: hex(0x2e5a48), pants: hex(0x222a28), hair: hex(0x9aa0a8), skin: skin, cut: crop(), prop: magnifier, attack: attackJab}.look(),
	}
}

// waterJug is the office water-cooler bottle, blue, held by its neck.
func waterJug(b *body, h v3) {
	c := h.add(v3{0, -0.11, 0.01})
	b.m.tube([]ring{
		{c: c.add(v3{0, -0.08, 0}), rx: 0.055, rz: 0.055},
		{c: c.add(v3{0, 0.05, 0}), rx: 0.055, rz: 0.055},
		{c: c.add(v3{0, 0.09, 0}), rx: 0.02, rz: 0.02},
	}, b.d.prop, 0, 0, false, solid(b.p.h(0x7ac8f0)))
}

// paintPot is a pot of bright paint with a brush standing in it.
func paintPot(b *body, h v3) {
	c := h.add(v3{0, -0.06, 0.01})
	b.m.tube([]ring{{c: c.add(v3{0, -0.05, 0}), rx: 0.042, rz: 0.042}, {c: c.add(v3{0, 0.03, 0}), rx: 0.046, rz: 0.046}},
		b.d.prop, 0, -1, false, solid(b.p.h(0xd8d8dc)))
	b.m.tube([]ring{{c: c.add(v3{0, 0.03, 0}), rx: 0.038, rz: 0.038}, {c: c.add(v3{0, 0.035, 0}), rx: 0.025, rz: 0.025}},
		b.d.prop, -1, 0.01, false, solid(b.p.h(0xf03c78)))
	b.m.tube([]ring{{c: c.add(v3{0, 0.02, 0}), rx: 0.011, rz: 0.011}, {c: c.add(v3{0.02, 0.15, 0}), rx: 0.011, rz: 0.011}},
		even(4), -1, 0.02, false, solid(b.p.h(0x40e0f0)))
}

// paperPlane is a folded memo: a flat dart of paper.
func paperPlane(b *body, h v3) {
	xf := xform(0, 1.0, 0, h.add(v3{0.02, 0.04, 0.01}))
	b.m.box(v3{-0.045, -0.008, -0.065}, v3{0.045, 0.008, 0.065}, xf, one(0), without(), allFaces(b.p.c(colPaper)))
	b.m.box(v3{-0.010, -0.032, -0.065}, v3{0.010, -0.008, 0.055}, xf, one(0), without(facePY), allFaces(b.p.h(0xd8d8e0)))
}

// noteStack is a pad of yellow sticky notes.
func noteStack(b *body, h v3) {
	xf := xform(0.5, 0, 0, h.add(v3{0, 0.04, 0.02}))
	b.m.box(v3{-0.055, -0.022, -0.055}, v3{0.055, 0.022, 0.055}, xf, one(0), without(), func(f face) slot {
		if f == facePY {
			return b.p.h(0xfff070)
		}
		return b.p.h(0xe8d040)
	})
}

// envelope is a letter with a red seal.
func envelope(b *body, h v3) {
	xf := xform(0, 0, 0, h.add(v3{-0.01, -0.07, 0.01}))
	b.m.box(v3{-0.01, -0.06, -0.08}, v3{0.01, 0.06, 0.08}, xf, one(0), without(), allFaces(b.p.c(colPaper)))
	b.m.box(v3{-0.03, -0.022, -0.022}, v3{-0.01, 0.022, 0.022}, xf, one(0), without(facePX), allFaces(b.p.h(0xc02030)))
}

// phone is a smartphone held up, its screen showing a pink heart.
func phone(b *body, h v3) {
	xf := xform(-0.6, 0, 0, h.add(v3{0, 0.06, 0.02}))
	b.m.box(v3{-0.035, -0.065, -0.009}, v3{0.035, 0.065, 0.009}, xf, one(0), without(), func(f face) slot {
		if f == facePZ {
			return b.p.h(0x30a0f0)
		}
		return b.p.h(0x202028)
	})
	b.m.box(v3{-0.018, -0.016, 0.009}, v3{0.018, 0.02, 0.024}, xf, one(0), without(faceNZ), allFaces(b.p.h(0xff4a8a)))
}

// folder is a manila folder under the arm.
func folder(b *body, h v3) {
	xf := xform(0, 0, 0, h.add(v3{0, -0.05, 0}))
	b.m.box(v3{-0.016, -0.10, -0.075}, v3{0.016, 0.07, 0.075}, xf, one(0), without(), allFaces(b.p.h(0xe0b860)))
}

// magnifier is a magnifying glass held up: a gold ring on a handle.
func magnifier(b *body, h v3) {
	c := h.add(v3{0, 0.14, 0.01})
	var rs []ring
	for k := range 6 {
		a := 2 * math.Pi * float64(k) / 6
		rs = append(rs, ring{c: c.add(v3{0.05 * math.Cos(a), 0.05 * math.Sin(a), 0}), rx: 0.013, rz: 0.013})
	}
	b.m.tube(rs, even(4), -1, -1, true, solid(b.p.c(colGold)))
	b.m.tube([]ring{{c: h.add(v3{0, -0.04, 0.01}), rx: 0.017, rz: 0.017}, {c: c.add(v3{0, -0.05, 0}), rx: 0.015, rz: 0.015}},
		even(4), 0, -1, false, solid(b.p.h(0x4a2a18)))
}
