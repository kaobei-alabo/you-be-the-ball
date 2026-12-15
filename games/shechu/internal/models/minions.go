package models

import (
	"math"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The two minions, lifted from the spike's gencast at its low level (the
// one that fits 54 on screen), in vertex colours, their suits and caps in
// the team's colours:
//   - 派遣人員 carries a cardboard box in both hands, with the company's
//     label on its lid (what the high camera sees), and shoves with it;
//   - 工讀生 wears the team cap and a white apron and throws a paper plane.
const (
	mHips = iota
	mSpine
	mArmL
	mArmR
	mLegL
	mLegR
	minionJoints
)

// minionSkeleton is the 6 joints in the spike's raw space (1.06 tall to
// the crown); the head rides on the spine.
func minionSkeleton() skeleton {
	return skeleton{
		mHips:  {"hips", -1, v3{0, 0.42, 0}},
		mSpine: {"spine", mHips, v3{0, 0.55, 0}},
		mArmL:  {"arm_L", mSpine, v3{0.155, 0.76, 0}},
		mArmR:  {"arm_R", mSpine, v3{-0.155, 0.76, 0}},
		mLegL:  {"leg_L", mHips, v3{0.065, 0.42, 0}},
		mLegR:  {"leg_R", mHips, v3{-0.065, 0.42, 0}},
	}
}

var (
	minionHead  = v3{0, 0.90, 0.01}
	minionHeadR = v3{0.150, 0.158, 0.142}
)

// The minions' detail: few, well-placed vertices (6.6: 130-160 each).
var (
	minionBodyAround = mirrored(deg(30, 110)...)
	minionHeadAround = mirrored(deg(15, 33, 100)...)
	minionHeadPolar  = []float64{0, 1.0, 1.50, 1.74, math.Pi}
)

// buildMinion is a 派遣人員 (KindDispatch) or 工讀生 (KindTemp).
func buildMinion(k world.BodyKind) *rigged {
	temp := k == world.KindTemp
	p := newPalette()
	m := &mesh{}
	skin, trousers, shoe := p.h(0xf2c8a2), p.h(0x30303a), p.h(0x3a2c2c)
	hair := p.h(0x7a4832)
	if temp {
		hair = p.h(0x6a4028)
	}
	apron := p.c(colWhite)
	m.tube([]ring{
		{c: v3{0, 0.30, 0}, rx: 0.112, rz: 0.088, w: one(mHips)},
		{c: v3{0, 0.47, 0}, rx: 0.124, rz: 0.094, w: blend(mHips, mSpine, 0.4)},
		{c: v3{0, 0.79, 0}, rx: 0.122, rz: 0.092, w: one(mSpine)},
	}, minionBodyAround, -1, -1, false, func(c v3) slot {
		switch {
		case c[1] < 0.47:
			return trousers
		case temp && front(math.Atan2(c[0], c[2])) && math.Abs(math.Atan2(c[0], c[2])) < 0.6:
			return apron
		}
		return slotTeam
	})
	minionHeadMesh(m, p, temp, skin, hair)
	minionLimbs(m, temp, skin, trousers, shoe)
	if temp {
		paperPlaneMinion(m, p)
	} else {
		cardboardBox(m, p)
	}
	scaleRig(m, heights[k]/minionRawHeight(temp))
	sk := minionSkeleton()
	for j := range sk {
		sk[j].pos = sk[j].pos.mul(heights[k] / minionRawHeight(temp))
	}
	return &rigged{sk: sk, m: m, pal: p, height: heights[k], clips: minionClips(temp)}
}

// minionRawHeight is the raw figure's height, crown or cap.
func minionRawHeight(temp bool) float64 {
	if temp {
		return minionHead[1] + minionHeadR[1]*1.10
	}
	return minionHead[1] + minionHeadR[1]
}

// scaleRig scales every vertex about the origin.
func scaleRig(m *mesh, s float64) {
	m.mapVerts(0, func(v *vert) { v.p = v.p.mul(s) })
}

// minionHeadMesh is the round head: two painted eyes, the hair (a bob for
// the 派遣人員, a low fringe under the team cap for the 工讀生).
func minionHeadMesh(m *mesh, p *palette, temp bool, skin, hair slot) {
	ink := p.c(colInk)
	m.sphere(minionHead, minionHeadR, minionHeadAround, minionHeadPolar, one(mSpine), nil, func(c v3) slot {
		d := c.sub(minionHead)
		az, pol := math.Atan2(d[0], d[2]), math.Acos(min(max(d[1]/d.length(), -1), 1))
		a := math.Abs(az)
		switch {
		case temp && pol < 1.0:
			return slotTeam // the cap's crown
		case pol > 1.50 && pol < 1.74 && a > 15*math.Pi/180 && a < 33*math.Pi/180:
			return ink
		case pol < 1.50 && a > 33*math.Pi/180, pol < 1.0, a > 1.75 && pol < 2.2:
			return hair
		}
		return skin
	})
	if temp {
		y := minionHead[1] + minionHeadR[1]*math.Cos(1.0)
		m.box(v3{-0.10, -0.012, 0}, v3{0.10, 0.012, 0.11}, xform(-0.15, 0, 0, v3{0, y, minionHeadR[2] * 0.78}), one(mSpine), without(faceNY, faceNZ), allFaces(slotTeamDark))
	}
}

// minionLimbs are the arms (in the suit, hands in skin), the trouser legs
// and boxy shoes. A 派遣人員's arms reach forward to its box.
func minionLimbs(m *mesh, temp bool, skin, trousers, shoe slot) {
	for _, sx := range []float64{1, -1} {
		arm, leg := mArmL, mLegL
		if sx < 0 {
			arm, leg = mArmR, mLegR
		}
		start := v3{sx * 0.15, 0.775, 0}
		end := v3{sx * 0.15, 0.62, 0.12}
		if temp {
			end = v3{sx * 0.18, 0.53, 0.03}
		}
		hand := lerp3(start, end, 1.18)
		m.tube([]ring{
			{c: start, rx: 0.045, rz: 0.045, w: blend(mSpine, arm, 0.7)},
			{c: end, rx: 0.038, rz: 0.038, w: one(arm)},
			{c: hand, rx: 0.030, rz: 0.030, w: one(arm)},
		}, even(4), -1, -1, false, func(c v3) slot {
			if c.sub(start).length() > end.sub(start).length() {
				return skin
			}
			return slotTeam
		})
		x := sx * 0.065
		m.tube([]ring{
			{c: v3{x, 0.40, 0}, rx: 0.052, rz: 0.052, w: blend(mHips, leg, 0.6)},
			{c: v3{x, 0.07, 0}, rx: 0.045, rz: 0.045, w: one(leg)},
		}, even(4), -1, -1, false, solid(trousers))
		m.box(v3{x - 0.05, 0, -0.055}, v3{x + 0.05, 0.075, 0.10}, nil, one(leg), without(faceNY), allFaces(shoe))
	}
}

// cardboardBox is held in both hands, half on each arm; the lid carries
// the company label in the team's colour, standing off the lid.
func cardboardBox(m *mesh, p *palette) {
	card, side := p.h(0xc08850), p.h(0xa47040)
	bw := weights{j: [2]uint8{mArmL, mArmR}, w: [2]float32{0.5, 0.5}}
	m.box(v3{-0.12, 0.52, 0.06}, v3{0.12, 0.72, 0.22}, nil, bw, without(faceNZ), func(f face) slot {
		if f == facePY || f == facePZ {
			return card
		}
		return side
	})
	m.box(v3{-0.08, 0.72, 0.09}, v3{0.08, 0.742, 0.19}, nil, bw, without(faceNY), allFaces(slotTeam))
}

// paperPlaneMinion is a paper plane in the right hand, both sides drawn.
func paperPlaneMinion(m *mesh, p *palette) {
	h := v3{-0.18, 0.48, 0.05}
	pts := []v3{h.add(v3{0, 0.02, 0.09}), h.add(v3{-0.06, 0.03, -0.04}), h.add(v3{0, -0.01, -0.04}), h.add(v3{0.06, 0.03, -0.04})}
	for _, side := range []struct {
		inside v3
		col    rgb
	}{{h.add(v3{0, -0.2, 0}), colWhite}, {h.add(v3{0, 0.3, 0}), hex(0xd8d8e0)}} {
		var id [4]uint32
		for k, q := range pts {
			id[k] = m.add(q, one(mArmR))
		}
		s := p.c(side.col)
		m.tri(id[0], id[1], id[2], side.inside, s)
		m.tri(id[0], id[2], id[3], side.inside, s)
	}
}

// minionClips are idle, walk, attack and die: the spike's walk and its
// shove (派遣人員) or overhead throw (工讀生), and a small crumple.
func minionClips(temp bool) []clip {
	n := minionJoints
	arms := 0.0
	if temp {
		arms = 0.08
	}
	rest := map[int]v3{mArmL: {0, 0, arms}, mArmR: {0, 0, -arms}}
	idle := func(t float64) []v3 {
		b := math.Sin(2 * math.Pi * t / idleLength)
		r := make([]v3, n)
		r[mSpine] = v3{0.03 * b, 0, 0}
		r[mArmL], r[mArmR] = v3{0.03 * b, 0, arms}, v3{0.03 * b, 0, -arms}
		return r
	}
	walk := func(t float64) []v3 {
		s, c := math.Sin(2*math.Pi*t/minionWalk), math.Cos(2*math.Pi*t/minionWalk)
		r := make([]v3, n)
		r[mHips] = v3{0, 0, 0.05 * s}
		r[mSpine] = v3{0.06, 0.05 * s, -0.08 * s}
		if temp {
			r[mArmL], r[mArmR] = v3{0.45 * s, 0, arms}, v3{-0.3 * s, 0, -arms}
		} else {
			r[mArmL], r[mArmR] = v3{0.04 * c, 0, 0}, v3{0.04 * c, 0, 0}
		}
		r[mLegL], r[mLegR] = v3{-0.45 * s, 0, -0.05 * s}, v3{0.45 * s, 0, -0.05 * s}
		return r
	}
	var wind, hit, back map[int]v3
	// A minion's arm has no elbow, so a windmill would sweep it out of the
	// foot at shoulder height: the throw is an underarm flick.
	if temp {
		wind = map[int]v3{mSpine: {-0.06, -0.3, 0}, mArmR: {0.7, 0, -0.05}, mArmL: {-0.3, 0, 0.2}, mLegL: {-0.15, 0, 0}, mLegR: {0.1, 0, 0}}
		hit = map[int]v3{mSpine: {0.08, 0.3, 0}, mArmR: {-0.85, 0, 0.15}, mArmL: {0.2, 0, 0.2}, mLegL: {-0.2, 0, 0}, mLegR: {0.15, 0, 0}}
		back = rest
	} else { // a shove: the box drawn in, then pushed out
		wind = map[int]v3{mSpine: {-0.12, 0, 0}, mArmL: {0.3, 0, 0}, mArmR: {0.3, 0, 0}, mLegL: {-0.15, 0, 0}, mLegR: {0.1, 0, 0}}
		hit = map[int]v3{mSpine: {0.10, 0, 0}, mArmL: {-0.2, 0, 0}, mArmR: {-0.2, 0, 0}, mLegL: {-0.25, 0, 0}, mLegR: {0.15, 0, 0}}
		back = rest
	}
	L := minionAttack
	down := map[int]v3{mHips: {0.05, 0, 0}, mSpine: {0.15, 0, 0.1}, mArmL: {0.5, 0, 0.15}, mArmR: {0.5, 0, -0.15}, mLegL: {-0.35, 0, 0.1}, mLegR: {-0.3, 0, -0.1}}
	return []clip{
		{name: ClipIdle, length: idleLength, loop: true, at: idle},
		{name: ClipWalk, length: minionWalk, loop: true, at: walk},
		{name: ClipAttack, length: L, at: keyed(n, []key{{0, rest}, {0.36 * L, wind}, {0.6 * L, hit}, {0.72 * L, hit}, {L, back}})},
		{name: ClipDie, length: dieLength, at: keyed(n, []key{{0, rest}, {0.6 * dieLength, down}, {dieLength, down}})},
	}
}
