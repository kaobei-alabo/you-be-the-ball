package models

import "math"

// The 社畜 skeleton: the spike's 11 joints and a joint in each hand for
// what it holds, parents first, the same for all 14 so one set of clips
// moves every one of them. The prop joints let a clip keep a prop pointing
// the way it is held while the forearm swings, so the prop does not sweep
// out of the foot (anims.go, steadyProps).
const (
	hHips = iota
	hSpine
	hHead
	hUpperArmL
	hLowerArmL
	hUpperArmR
	hLowerArmR
	hUpperLegL
	hLowerLegL
	hUpperLegR
	hLowerLegR
	hPropL // what the left hand holds: a child of the forearm at the hand
	hPropR
	heroJoints
)

// rawSkeleton is the 社畜 at "realistic" proportions, in the raw space the
// body is modelled in (about 1.67 tall to the crown); warp then gives it
// its big head and scales it to the foot.
func rawSkeleton() skeleton {
	return skeleton{
		hHips:      {"hips", -1, v3{0, 0.84, 0}},
		hSpine:     {"spine", hHips, v3{0, 0.98, 0}},
		hHead:      {"head", hSpine, v3{0, 1.31, 0}},
		hUpperArmL: {"upperarm_L", hSpine, v3{0.200, 1.225, 0}},
		hLowerArmL: {"lowerarm_L", hUpperArmL, v3{0.212, 1.000, 0}},
		hUpperArmR: {"upperarm_R", hSpine, v3{-0.200, 1.225, 0}},
		hLowerArmR: {"lowerarm_R", hUpperArmR, v3{-0.212, 1.000, 0}},
		hUpperLegL: {"upperleg_L", hHips, v3{0.083, 0.80, 0}},
		hLowerLegL: {"lowerleg_L", hUpperLegL, v3{0.083, 0.45, 0}},
		hUpperLegR: {"upperleg_R", hHips, v3{-0.083, 0.80, 0}},
		hLowerLegR: {"lowerleg_R", hUpperLegR, v3{-0.083, 0.45, 0}},
		hPropL:     {"prop_L", hLowerArmL, rawHandL},
		hPropR:     {"prop_R", hLowerArmR, rawHandR},
	}
}

// Points of the raw body the parts and props hang from.
var (
	rawHeadC  = v3{0, 1.50, 0.012}
	rawHeadR  = v3{0.163, 0.172, 0.158}
	rawNeck   = v3{0, 1.31, 0}
	rawWristL = v3{0.222, 0.785, 0.004}
	rawWristR = v3{-0.222, 0.785, 0.004}
	rawHandL  = v3{0.225, 0.735, 0.010}
	rawHandR  = v3{-0.225, 0.735, 0.010}
)

// warpBody and warpHead give the stylised big head that keeps a 社畜
// readable from the high game camera (the spike's lesson): whatever the
// head joint moves is scaled up about the neck, the rest made shorter and
// narrower, and everything scaled to heroScale.
func warpBody(p v3) v3 {
	return v3{p[0] * warpBodyXZ, p[1] * warpBodyY, p[2] * warpBodyXZ}.mul(heroScale)
}

func warpHead(p v3) v3 {
	return warpBody(rawNeck).add(p.sub(rawNeck).mul(warpHeadK * heroScale))
}

// warpVert moves a raw vertex by its weights: a vertex half on the head
// is half warped as a head.
func warpVert(v *vert) {
	h := v.w.has(hHead)
	v.p = warpHead(v.p).mul(h).add(warpBody(v.p).mul(1 - h))
}

// heroSkeleton is the warped skeleton the files carry.
func heroSkeleton() skeleton {
	sk := rawSkeleton()
	for k := range sk {
		sk[k].pos = warpBody(sk[k].pos)
	}
	return sk
}

// shape is a body shape: torso half widths and extra depth, raw units.
type shape struct{ shoulder, waist, hip, belly, chest float64 }

var (
	buildMan   = shape{shoulder: 0.192, waist: 0.150, hip: 0.152}
	buildWoman = shape{shoulder: 0.172, waist: 0.132, hip: 0.155, chest: 0.012}
)

// legwear is what a 社畜 wears below the belt.
type legwear uint8

const (
	legTrousers legwear = iota
	legSkirt
	legShorts
)

// body is one 社畜 being built: the raw skeleton, the mesh and palette,
// the look and the detail level.
type body struct {
	sk  skeleton
	m   *mesh
	p   *palette
	l   *look
	d   heroDetail
	top slot // the look's main top colour, used often
	// props are the hand-held parts, for fitProps.
	props []propPart
}

// torso is a lathe from the hips to the collar, painted by the look: the
// shirt front, tie, lapels and belt are rows and columns of its triangles,
// which is why its rings sit where those borders are.
func (b *body) torso() {
	bd := b.l.build
	type pr struct {
		y, rx, rz, z float64
		fine         bool // close-ups only
	}
	prof := []pr{
		{0.70, bd.hip * 0.80, 0.088, 0, false},
		{0.76, bd.hip * 0.96, 0.098, 0, true},
		{0.85, bd.hip, 0.103, 0, false},
		{0.89, bd.waist + 0.004, 0.104 + bd.belly*0.5, 0.004, false},
		{0.98, bd.waist + 0.004, 0.106 + bd.belly, bd.belly * 0.4, true},
		{1.04, (bd.waist + bd.shoulder) / 2, 0.110 + bd.belly*0.8 + bd.chest, bd.belly*0.3 + bd.chest*0.5, false},
		{1.14, bd.shoulder * 0.96, 0.112 + bd.chest, bd.chest * 0.5, false},
		{1.20, bd.shoulder, 0.108, 0, true},
		{1.25, bd.shoulder * 0.93, 0.098, -0.004, false},
		{1.30, bd.shoulder * 0.62, 0.080, -0.006, true},
		{1.33, 0.064, 0.056, -0.006, false},
	}
	var rs []ring
	for _, p := range prof {
		if p.fine && !b.d.fine {
			continue
		}
		w := one(hSpine)
		switch {
		case p.y < 0.87:
			w = one(hHips)
		case p.y < 1.04:
			w = blend(hHips, hSpine, (p.y-0.87)/0.17)
		}
		rs = append(rs, ring{c: v3{0, p.y, p.z}, rx: p.rx, rz: p.rz, w: w})
	}
	b.m.tube(rs, b.d.torso, -1, 0, false, func(c v3) slot {
		az := math.Atan2(c[0], c[2])
		if c[1] > lanyardY {
			return slotTeam // the company lanyard on the collar: the team
		}
		if b.l.torso != nil {
			if s, ok := b.l.torso(b.p, az, c[1]); ok {
				return s
			}
		}
		switch {
		case b.l.legs == legSkirt && c[1] < 0.89:
			return b.p.c(b.l.pants) // under the skirt's waistband: never seen through it
		case c[1] < beltY:
			return b.p.c(b.l.pants)
		}
		return b.top
	})
}

// arms are a sleeve and forearm each, a cuff if the look has one, and a
// hand; short sleeves show skin below the sleeve end.
func (b *body) arms() {
	for _, s := range []float64{1, -1} {
		up, lo, wr, hand := hUpperArmL, hLowerArmL, rawWristL, rawHandL
		if s < 0 {
			up, lo, wr, hand = hUpperArmR, hLowerArmR, rawWristR, rawHandR
		}
		S, E := b.sk[up].pos, b.sk[lo].pos
		sleeveEnd := 2.0 // fraction along shoulder→wrist where the sleeve ends
		if b.l.shortSleeves {
			sleeveEnd = 0.52 // the elbow ring
		}
		cuffFrom := 2.0
		if b.l.cuff != (rgb{}) && !b.l.shortSleeves {
			cuffFrom = 0.86
		}
		rs := []ring{
			{c: S.add(v3{-s * 0.012, 0.030, 0}), rx: 0.060, rz: 0.060, w: blend(hSpine, up, 0.6)},
			{c: E, rx: 0.049, rz: 0.049, w: blend(up, lo, 0.5)},
			{c: lerp3(E, wr, 0.86), rx: 0.044, rz: 0.044, w: one(lo)},
			{c: lerp3(E, wr, 0.98), rx: 0.041, rz: 0.041, w: one(lo)},
		}
		top, skin, cuff := b.top, b.p.c(b.l.skin), b.p.c(b.l.cuff)
		lenArm := wr.sub(S).length()
		b.m.tube(rs, b.d.limb, 0.03, -1, false, func(c v3) slot {
			f := c.sub(S).length() / lenArm
			switch {
			case f > sleeveEnd:
				return skin
			case f > cuffFrom:
				return cuff
			}
			return top
		})
		b.m.sphere(hand, v3{0.036, 0.055, 0.044}, b.d.hand, polarRows(3), one(lo), nil, solid(skin))
	}
}

// legs are trouser legs or bare legs (skirt, shorts) and shoes; a skirt
// is a cone over the tops of the legs that follows them a little.
func (b *body) legs() {
	pants, legSkin := b.p.c(b.l.pants), b.p.c(b.l.legSkin)
	for _, s := range []float64{1, -1} {
		up, lo := hUpperLegL, hLowerLegL
		if s < 0 {
			up, lo = hUpperLegR, hLowerLegR
		}
		x, k := s*0.083, b.sk[lo].pos[1]
		bare := 1.0
		if b.l.legs != legTrousers {
			bare = 0.86 // bare legs are slimmer than trouser legs
		}
		rs := []ring{
			{c: v3{x, 0.86, 0}, rx: 0.080, rz: 0.080, w: blend(hHips, up, 0.5)},
			{c: v3{x, k + 0.05, 0.004}, rx: 0.064 * bare, rz: 0.064 * bare, w: blend(up, lo, 0.2)},
			{c: v3{x, k - 0.05, 0.004}, rx: 0.059 * bare, rz: 0.059 * bare, w: blend(up, lo, 0.8)},
			{c: v3{x, 0.09, 0}, rx: 0.047 * bare, rz: 0.047 * bare, w: one(lo)},
		}
		b.m.tube(rs, b.d.leg, -1, -1, false, func(c v3) slot {
			switch {
			case b.l.legs == legSkirt, b.l.legs == legShorts && c[1] < shortsHem:
				return legSkin
			}
			return pants
		})
		b.shoe(x, lo)
	}
	if b.l.legs == legSkirt {
		b.skirt()
	}
}

// shoe is a rounded wedge, heel to toe along +Z.
func (b *body) shoe(x float64, lo int) {
	sh := b.p.c(b.l.shoes)
	rs := []ring{
		{c: v3{x, 0.040, -0.070}, rx: 0.042, rz: 0.040, w: one(lo)},
		{c: v3{x, 0.055, -0.005}, rx: 0.058, rz: 0.055, w: one(lo)},
		{c: v3{x, 0.036, 0.085}, rx: 0.054, rz: 0.036, w: one(lo)},
	}
	b.m.tube(rs, b.d.shoe, 0.0, 0.03, false, solid(sh))
}

// skirt is a short cone from the waist; its hem is weighted a little to
// each leg so a walking stride does not poke through it.
func (b *body) skirt() { b.flare(skirtHem, b.p.c(b.l.pants)) }

// flare is a cone from the waist down to hem (raw height) in slot col: a
// skirt, or the tails of a coat over trousers. The lower it reaches, the
// more of it is weighted to the legs, so a stride carries the hem along.
func (b *body) flare(hem float64, col slot) {
	start := len(b.m.v)
	bd := b.l.build
	rs := []ring{
		{c: v3{0, 0.90, 0.004}, rx: bd.waist + 0.016, rz: 0.118, w: one(hHips)},
		{c: v3{0, hem, 0.008}, rx: bd.hip + 0.060, rz: 0.150, w: one(hHips)},
	}
	b.m.tube(rs, b.d.skirt, -1, -1, false, solid(col))
	b.m.mapVerts(start, func(v *vert) {
		t := smooth(0.80, hem, v.p[1])
		leg := hUpperLegL
		if v.p[0] < 0 {
			leg = hUpperLegR
		}
		if f := 0.55 * t * min(1, math.Abs(v.p[0])/0.12); f >= 0.001 {
			v.w = blend(hHips, leg, f)
		}
	})
}
