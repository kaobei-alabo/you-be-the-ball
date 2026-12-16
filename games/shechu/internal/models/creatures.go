package models

import (
	"math"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The neutral creatures of the camps (the camps arrive in a later
// milestone; their models are ready). Each is an office thing come alive,
// its face where the high camera looks, and each has two joints: the root
// ("body") at the floor and the part that moves ("top"): the copier's lid,
// the mug's body, the whiteboard's board, the note's sheet, the clock's
// head. Clips: idle, walk, attack, die. Lifted in spirit from the spike's
// creatures_final, rebuilt in vertex colours and sized to the feet.
const (
	cRoot = iota
	cTop
	creatureJoints
)

// creatureShape is a creature's parts, the pivot of its top joint and its
// gesture: rotations of the top for idle (a sway, by sin), the attack's
// strike, and the root's lean when it goes down.
type creatureShape struct {
	pivot        v3
	sway, strike v3
	fall, dead   v3 // the root's and the top's rotation once down
	parts        func(m *mesh, p *palette)
}

// buildCreature is a copier, mug, whiteboard, sticky note or punch clock.
func buildCreature(k world.BodyKind) *rigged {
	var sh creatureShape
	switch k {
	case world.KindCopier:
		sh = copierShape()
	case world.KindMug:
		sh = mugShape()
	case world.KindBoard:
		sh = boardShape()
	case world.KindNote:
		sh = noteShape()
	default:
		sh = clockShape()
	}
	p := newPalette()
	m := &mesh{}
	sh.parts(m, p)
	sk := skeleton{
		cRoot: {"body", -1, v3{}},
		cTop:  {"top", cRoot, sh.pivot},
	}
	return &rigged{sk: sk, m: m, pal: p, height: heights[k], clips: creatureClips(sh)}
}

// creatureClips: idle sways the top, walk rocks it (the copier and the
// clock never move, but every unit has a walk the renderer can ask for),
// attack throws it out and back, die
// tips the whole thing a little and lets the top hang: no more, because a
// creature must stay inside its foot even when it is down.
func creatureClips(sh creatureShape) []clip {
	idle := func(t float64) []v3 {
		r := make([]v3, creatureJoints)
		r[cTop] = sh.sway.mul(math.Sin(2 * math.Pi * t / idleLength))
		return r
	}
	L := attackLength
	n := creatureJoints
	walk := func(t float64) []v3 { // a busy waddle: the top rocks side to side and nods
		r := make([]v3, creatureJoints)
		s := math.Sin(2 * math.Pi * t / walkLength)
		r[cTop] = v3{sh.sway[0] * 0.6 * math.Abs(s), 0, 0.06 * s}
		return r
	}
	return []clip{
		{name: ClipIdle, length: idleLength, loop: true, at: idle},
		{name: ClipWalk, length: walkLength, loop: true, at: walk},
		{name: ClipAttack, length: L, at: keyed(n, []key{{0, nil}, {0.3 * L, map[int]v3{cTop: sh.strike.mul(-0.4)}},
			{0.55 * L, map[int]v3{cTop: sh.strike}}, {0.7 * L, map[int]v3{cTop: sh.strike}}, {L, nil}})},
		{name: ClipDie, length: dieLength, at: keyed(n, []key{{0, nil}, {0.6 * dieLength, map[int]v3{cRoot: sh.fall, cTop: sh.dead}},
			{dieLength, map[int]v3{cRoot: sh.fall, cTop: sh.dead}}})},
	}
}

// eyesOn adds two glaring eyes on a face looking out along +Z at height
// y and depth z: white boxes standing off the face, black pupils off the
// whites, slanted brows above. s is the eyes' size.
func eyesOn(m *mesh, p *palette, j int, x, y, z, s float64, xf func(v3) v3) {
	white, ink := p.c(colWhite), p.c(colInk)
	if xf == nil {
		xf = func(q v3) v3 { return q }
	}
	for _, sx := range []float64{-1, 1} {
		cx := sx * x
		m.box(v3{cx - s, y - s, z - 0.01}, v3{cx + s, y + s, z + 0.022}, xf, one(j), without(faceNZ), allFaces(white))
		m.box(v3{cx - s*0.45 - sx*s*0.2, y - s*0.6, z + 0.022}, v3{cx + s*0.45 - sx*s*0.2, y + s*0.3, z + 0.046}, xf, one(j), without(faceNZ), allFaces(ink))
		brow := xform(0, 0, sx*0.4, v3{cx, y + s*1.45, z})
		m.box(v3{-s * 1.1, -s * 0.22, -0.01}, v3{s * 1.1, s * 0.22, 0.03}, func(q v3) v3 { return xf(brow(q)) }, one(j), without(faceNZ), allFaces(ink))
	}
}

// copierShape is the paper-jamming copier: a box about a 社畜's size with
// glaring eyes on its lid (the lid's top is what the camera sees best) and
// a dark mouth spitting a jammed sheet; the lid, hinged at the back,
// snaps.
func copierShape() creatureShape {
	const w, d, h = 0.66, 0.56, 0.70
	return creatureShape{
		pivot: v3{0, h, -d / 2}, sway: v3{-0.05, 0, 0}, strike: v3{-0.45, 0, 0}, fall: v3{0, 0, 0.08}, dead: v3{-0.55, 0, 0},
		parts: func(m *mesh, p *palette) {
			body, side, dark := p.h(0xe4dfcc), p.h(0xc8c2ac), p.h(0x2a0e12)
			m.box(v3{-w / 2, 0, -d / 2}, v3{w / 2, h, d / 2}, nil, one(cRoot), without(faceNY), func(f face) slot {
				if f == facePZ {
					return body
				}
				return side
			})
			m.box(v3{-0.24, 0.26, d/2 - 0.01}, v3{0.24, 0.50, d/2 + 0.022}, nil, one(cRoot), without(faceNZ), allFaces(dark))
			m.box(v3{-0.12, -0.01, 0}, v3{0.12, 0.01, 0.15}, xform(0.35, 0, 0, v3{0, 0.46, d/2 - 0.02}), one(cRoot), without(), allFaces(p.c(colPaper)))
			m.box(v3{0.22, 0.58, d/2 - 0.01}, v3{0.28, 0.63, d/2 + 0.022}, nil, one(cRoot), without(faceNZ), allFaces(p.h(0xff7a30)))
			lid := p.h(0xd8d3bf)
			m.box(v3{-w/2 + 0.01, h, -d / 2}, v3{w/2 - 0.01, h + 0.07, d/2 - 0.005}, nil, one(cTop), without(faceNY), allFaces(lid))
			// the eyes look up from the lid: built facing +Z, laid back on it
			eyesOn(m, p, cTop, 0.15, 0, 0, 0.075, xform(-math.Pi/2, 0, 0, v3{0, h + 0.07, 0.04}))
		},
	}
}

// mugShape is a gossiping mug: a squat cup with a handle, wide nosy eyes
// and coffee in it; the whole cup leans in to tell you something.
func mugShape() creatureShape {
	const r, h = 0.20, 0.52
	return creatureShape{
		pivot: v3{0, 0.02, 0}, sway: v3{0.06, 0, 0.04}, strike: v3{0.18, 0, 0}, fall: v3{0, 0, 0.12}, dead: v3{-0.1, 0, 0},
		parts: func(m *mesh, p *palette) {
			cup, ink, coffee := p.h(0xf0ece0), p.c(colInk), p.h(0x5a3420)
			around := mirrored(deg(14, 32, 55, 90, 130)...)
			m.tube([]ring{
				{c: v3{0, 0.0, 0}, rx: r * 0.9, rz: r * 0.9, w: one(cTop)},
				{c: v3{0, 0.26, 0}, rx: r, rz: r, w: one(cTop)},
				{c: v3{0, 0.38, 0}, rx: r, rz: r, w: one(cTop)},
				{c: v3{0, h, 0}, rx: r, rz: r, w: one(cTop)},
			}, around, -1, 0, false, func(c v3) slot {
				a := math.Abs(math.Atan2(c[0], c[2])) * 180 / math.Pi
				switch {
				case c[1] > h-0.001:
					return coffee
				case c[1] > 0.26 && c[1] < 0.38 && a > 14 && a < 32:
					return ink
				case c[1] < 0.06:
					return p.h(0xc85a3a)
				}
				return cup
			})
			var rs []ring
			for k := range 5 {
				a := -math.Pi/2 + math.Pi*float64(k)/4
				rs = append(rs, ring{c: v3{-(r - 0.01) - 0.10*math.Cos(a), 0.27 - 0.13*math.Sin(a), 0}, rx: 0.03, rz: 0.03, w: one(cTop)})
			}
			m.tube(rs, even(4), -1, -1, false, solid(cup))
		},
	}
}

// boardShape is the whiteboard of the meeting that never ends: a board on
// two legs, covered in scribbles, scowling; it slams forward.
func boardShape() creatureShape {
	const w, y0, y1 = 0.28, 0.62, 1.32
	return creatureShape{
		pivot: v3{0, y0, 0}, sway: v3{0.03, 0, 0}, strike: v3{0.16, 0, 0}, fall: v3{-0.08, 0, 0}, dead: v3{-0.05, 0, 0},
		parts: func(m *mesh, p *palette) {
			frame, white := p.h(0x9aa0aa), p.h(0xf2f4f6)
			for _, sx := range []float64{-1, 1} {
				m.tube([]ring{{c: v3{sx * (w - 0.03), 0, 0}, rx: 0.02, rz: 0.02, w: one(cRoot)}, {c: v3{sx * (w - 0.03), y0 + 0.05, 0}, rx: 0.02, rz: 0.02, w: one(cRoot)}},
					even(4), -1, -1, false, solid(frame))
				m.box(v3{sx*(w-0.03) - 0.025, 0, -0.14}, v3{sx*(w-0.03) + 0.025, 0.03, 0.14}, nil, one(cRoot), without(faceNY), allFaces(frame))
			}
			m.box(v3{-w, y0, -0.02}, v3{w, y1, 0.02}, nil, one(cTop), without(), func(f face) slot {
				if f == facePZ {
					return white
				}
				return frame
			})
			for k, c := range []uint32{0x3060d0, 0xd03040, 0x30a050} { // scribbles standing off the board
				y := y0 + 0.08 + 0.07*float64(k)
				m.box(v3{-0.22 + 0.04*float64(k), y, 0.02}, v3{0.08 + 0.04*float64(k), y + 0.025, 0.045}, nil, one(cTop), without(faceNZ), allFaces(p.h(c)))
			}
			eyesOn(m, p, cTop, 0.12, y1-0.22, 0.03, 0.06, nil)
			m.box(v3{-w + 0.02, y0 - 0.02, 0.02}, v3{w - 0.02, y0 + 0.02, 0.08}, nil, one(cTop), without(), allFaces(frame))
		},
	}
}

// noteShape is a sticky note on two little legs, one corner curling,
// fretting; it slaps with its top.
func noteShape() creatureShape {
	const w, y0, y1 = 0.15, 0.14, 0.52
	return creatureShape{
		pivot: v3{0, y0, 0}, sway: v3{0.08, 0, 0.05}, strike: v3{0.35, 0, 0}, fall: v3{0, 0, 0.12}, dead: v3{0.3, 0, 0},
		parts: func(m *mesh, p *palette) {
			yellow, ink := p.h(0xf4dc50), p.c(colInk)
			for _, sx := range []float64{-1, 1} {
				m.tube([]ring{{c: v3{sx * 0.07, 0, 0}, rx: 0.018, rz: 0.018, w: one(cRoot)}, {c: v3{sx * 0.07, y0 + 0.03, 0}, rx: 0.018, rz: 0.018, w: one(cRoot)}},
					even(4), 0, -1, false, solid(ink))
			}
			m.box(v3{-w, y0, -0.015}, v3{w, y1, 0.015}, nil, one(cTop), without(), allFaces(yellow))
			a := m.add(v3{w - 0.10, y1, 0.015}, one(cTop))
			b := m.add(v3{w, y1 - 0.10, 0.015}, one(cTop))
			c := m.add(v3{w - 0.04, y1 - 0.04, 0.07}, one(cTop))
			m.tri(a, b, c, v3{w - 0.06, y1 - 0.06, 0}, p.h(0xe0c440))
			m.tri(a, c, b, v3{w - 0.06, y1 - 0.06, 0.2}, p.h(0xe0c440))
			eyesOn(m, p, cTop, 0.06, y1-0.15, 0.015, 0.035, nil)
		},
	}
}

// clockShape is the punch clock on its post: a box head with a round face
// and a time card in its top; the head nods sharply to punch.
func clockShape() creatureShape {
	const y0, y1 = 0.72, 1.24
	return creatureShape{
		pivot: v3{0, y0, 0}, sway: v3{0.03, 0.05, 0}, strike: v3{0.30, 0, 0}, fall: v3{-0.08, 0, 0}, dead: v3{0.35, 0, 0},
		parts: func(m *mesh, p *palette) {
			wood, dark, face := p.h(0x8a6040), p.h(0x4a3020), p.h(0xf2eee0)
			m.box(v3{-0.20, 0, -0.16}, v3{0.20, 0.06, 0.16}, nil, one(cRoot), without(faceNY), allFaces(dark))
			m.tube([]ring{{c: v3{0, 0.06, 0}, rx: 0.045, rz: 0.045, w: one(cRoot)}, {c: v3{0, y0 + 0.02, 0}, rx: 0.045, rz: 0.045, w: one(cRoot)}},
				even(6), -1, -1, false, solid(dark))
			m.box(v3{-0.20, y0, -0.12}, v3{0.20, y1, 0.12}, nil, one(cTop), without(faceNY), allFaces(wood))
			c := v3{0, y0 + 0.30, 0.12}
			m.tube([]ring{{c: c.add(v3{0, 0, -0.01}), rx: 0.15, rz: 0.15, w: one(cTop)}, {c: c.add(v3{0, 0, 0.03}), rx: 0.15, rz: 0.15, w: one(cTop)}},
				even(10), -1, 0, false, solid(face))
			ink := p.c(colInk)
			eyesOn(m, p, cTop, 0.065, c[1]+0.04, c[2]+0.03, 0.035, nil)
			m.box(v3{-0.06, c[1] - 0.085, c[2] + 0.02}, v3{0.06, c[1] - 0.06, c[2] + 0.055}, nil, one(cTop), without(faceNZ), allFaces(ink))
			// the time card, pushed into a slot in the top of the head
			m.box(v3{-0.09, y1, -0.03}, v3{0.09, y1 + 0.02, 0.03}, nil, one(cTop), without(faceNY), allFaces(dark))
			m.box(v3{-0.06, y1, -0.008}, v3{0.06, y1 + 0.13, 0.008}, nil, one(cTop), without(faceNY), allFaces(p.c(colPaper)))
		},
	}
}
