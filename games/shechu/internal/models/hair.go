package models

import "math"

// Hair, hats and the small worn things the eight 社畜 of M4 share. Hair
// and a hat's crown are the head's own surface pushed out (heads.go);
// what hangs off the head (long hair down the back, a bun, a cap's brim, a
// pompom) is a part of its own that stands well off the skull and the
// back, because Tetra3D sorts one mesh's triangles only roughly.

// hairDown is long hair falling down the back from the back of the head
// to bottom (raw height): a flat tube that leaves the head at its
// widest, just under the hair its own surface carries, curves round it
// and hangs straight behind the neck and shoulders, weighted from the head to the spine so it
// follows both. It meets the head only in a shallow sliver and never the
// back (a 社畜 is drawn in a batch, where hidden parts are not always
// hidden), and is no wider than the head, so it never meets the arms.
func hairDown(b *body, bottom, width float64) {
	hair := b.p.c(b.l.hair)
	rs := []ring{
		{c: v3{0, 1.52, -0.160}, rx: 0.150 * width, rz: 0.020, w: one(hHead)},
		{c: v3{0, 1.43, -0.176}, rx: 0.165 * width, rz: 0.024, w: one(hHead)},
		{c: v3{0, 1.33, -0.178}, rx: 0.162 * width, rz: 0.024, w: blend(hHead, hSpine, 0.5)},
	}
	if bottom < 1.22 { // long hair: a ring between, so it hangs straight
		rs = append(rs, ring{c: v3{0, (1.33 + bottom) / 2, -0.172}, rx: 0.150 * width, rz: 0.022, w: blend(hHead, hSpine, 0.8)})
	}
	rs = append(rs, ring{c: v3{0, bottom, -0.166}, rx: 0.132 * width, rz: 0.016, w: blend(hHead, hSpine, 0.9)})
	start := len(b.m.v)
	b.m.tube(rs, b.d.prop, 0, 0.01, false, solid(hair))
	b.m.mapVerts(start, func(v *vert) { v.p[2] += hairWrap * v.p[0] * v.p[0] }) // it curves round the head
}

// bun is hair wound into a knot high on the back of the head.
func bun(b *body) {
	c := rawHeadC.add(v3{0, 0.125, -0.115})
	b.blob(c, v3{0.074, 0.066, 0.062}, b.l.hair, hHead)
}

// highPony is a sleek ponytail tied high on the crown and swept back
// and down, its end weighted half to the spine so it stays off the back.
func highPony(tie rgb) func(b *body) {
	return func(b *body) {
		hair, band := b.p.c(b.l.hair), b.p.c(tie)
		pts := []v3{{0, 1.665, -0.105}, {0, 1.645, -0.172}, {0, 1.56, -0.196}, {0, 1.45, -0.192}, {0, 1.35, -0.178}}
		rad := []float64{0.040, 0.044, 0.042, 0.034, 0.012}
		rs := make([]ring, len(pts))
		for k, p := range pts {
			w := one(hHead)
			if p[1] < 1.40 {
				w = blend(hHead, hSpine, 0.45)
			}
			rs[k] = ring{c: p, rx: rad[k], rz: rad[k] * 0.8, w: w}
		}
		b.m.tube(rs, b.d.prop, 0, 0, false, func(c v3) slot {
			if c[2] > -0.14 {
				return band
			}
			return hair
		})
	}
}

// hatPaint paints a hat's crown over the hair: everything above edge(az)
// in col, with a band of trim just above the edge (zero trim: none).
func hatPaint(col, trim rgb, edge func(az float64) float64) facePart {
	return func(az, pol, _, _ float64) (rgb, bool) {
		e := edge(az)
		switch {
		case pol < e-0.22 || pol < e && trim == (rgb{}):
			return col, true
		case pol < e:
			return trim, true
		}
		return rgb{}, false
	}
}

// hatted is a haircut under a hat: the hat's crown (above edge) is pushed
// out to crown, the hair below it to the haircut's own volume. The hair
// reaches at least a little below the hat everywhere, so the crown is
// pushed out right down to its edge (heads.go fades volume out over the
// last 0.3 rad of the hair).
func hatted(h hairStyle, edge func(az float64) float64, crown func(az, pol float64) float64) hairStyle {
	vol, cover := h.volume, h.cover
	h.cover = func(az float64) float64 { return max(cover(az), edge(az)+hatHair) }
	h.volume = func(az, pol float64) float64 {
		if pol < edge(az) {
			return crown(az, pol)
		}
		return vol(az, pol)
	}
	return h
}

// capBrim is a cap's peak: a flat oval over the brow, its back half inside
// the crown, tipped a little down.
func capBrim(b *body, col rgb) {
	c := rawHeadC.add(v3{0, 0.062, rawHeadR[2] * 0.72})
	b.m.sphere(c, v3{0.150, 0.016, 0.105}, b.d.blobAround, polarRows(3), one(hHead), func(az, pol float64) float64 {
		return 1 - 0.18*smooth(0.4, 1.2, math.Abs(az)) // narrower at the sides, so it reads as a peak
	}, solid(b.p.c(col)))
}

// pompom is a woolly ball on top of a beanie.
func pompom(b *body, col rgb) {
	b.blob(rawHeadC.add(v3{0, rawHeadR[1] * 1.15, -0.02}), v3{0.054, 0.046, 0.054}, col, hHead)
}

// stubble darkens the jaw and the upper lip.
func stubble(c rgb) facePart {
	return func(az, pol, fx, fy float64) (rgb, bool) {
		if front(az) && fy < -0.33 && math.Abs(fx) < 0.75 && pol < 2.6 {
			return c, true
		}
		return rgb{}, false
	}
}

// lanyardStrap is the company lanyard's cord down from the collar to the
// ID badge on the left chest, in the team's colour like the badge: a thin
// strap from each side of the collar, standing 2 cm off the shirt.
func lanyardStrap(b *body) {
	z := 0.112 + b.l.build.chest*1.5 + b.l.build.belly*0.4 + badgeProud
	for _, x := range []float64{-0.055, 0.07} {
		b.m.tube([]ring{
			{c: v3{x, 1.262, 0.084}, rx: 0.011, rz: 0.006, w: one(hSpine)},
			{c: v3{(x + 0.09) / 2, 1.20, 0.128 + b.l.build.chest}, rx: 0.011, rz: 0.006, w: one(hSpine)},
			{c: v3{0.09, 1.135, z}, rx: 0.011, rz: 0.006, w: one(hSpine)},
		}, even(3), -1, -1, false, solid(slotTeam))
	}
}

// hoops are two gold ear rings hanging below the ears; only a close-up
// has them (in play they would be a pixel each).
func hoops(b *body, col rgb) {
	if !b.d.fine {
		return
	}
	s := b.p.c(col)
	for _, side := range []float64{-1, 1} {
		c := rawHeadC.add(v3{side * rawHeadR[0] * 1.02, -0.095, -0.01})
		var rs []ring
		for k := range 6 {
			a := 2 * math.Pi * float64(k) / 6
			rs = append(rs, ring{c: c.add(v3{side * 0.012, 0.028 * math.Cos(a), 0.028 * math.Sin(a)}), rx: 0.006, rz: 0.006, w: one(hHead)})
		}
		b.m.tube(rs, even(3), -1, -1, true, solid(s))
	}
}

// watch is a strap and face on the left wrist, standing off the sleeve.
func watch(b *body, strap, dial rgb) {
	w := rawWristL.add(v3{0, 0.035, 0})
	b.m.tube([]ring{
		{c: w.add(v3{0, 0.012, 0}), rx: 0.056, rz: 0.056, w: one(hLowerArmL)},
		{c: w.add(v3{0, -0.012, 0}), rx: 0.056, rz: 0.056, w: one(hLowerArmL)},
	}, even(5), -1, -1, false, solid(b.p.c(strap)))
	b.m.box(v3{w[0] + 0.050, w[1] - 0.018, w[2] - 0.018}, v3{w[0] + 0.068, w[1] + 0.018, w[2] + 0.018}, nil, one(hLowerArmL), without(faceNX), allFaces(b.p.c(dial)))
}
