package view

import (
	"image/color"
	"math"
)

// The decals: flat, lying at FxDecalH (what is painted on them at
// FxPrintH), a unit in radius, in white where the effect's tint should
// show and in their own colours where it should not (the puddle, the
// hazard tape, the cross). They are drawn blended, back faces too, so
// their winding does not matter; within one decal Tetra3D draws the
// triangles in order, so what is painted over something comes after it.

// up is the decals' face normal.
var up = FxV{0, 1, 0}

// makeDecal builds decal id.
func makeDecal(b *mb, id MeshID) {
	switch id {
	case MeshZone:
		b.disc(0.9, 12, withA(fxWhite, 0.10), withA(fxWhite, 0.2))
		b.band(0.88, 1, 16, withA(fxWhite, 0.95), nil)
	case MeshRing:
		b.band(0.86, 1, 16, withA(fxWhite, 0.95), nil)
	case MeshRingS:
		b.band(0.8, 1, 12, withA(fxWhite, 0.95), nil)
	case MeshPull:
		b.band(0.9, 1, 16, withA(fxWhite, 0.95), nil)
		b.chevrons(6, 0.62, -1)
	case MeshTaunt:
		b.band(0.86, 1, 16, withA(fxWhite, 0.95), nil)
		b.spikes(8, 1, 1.22)
	case MeshDashRing:
		b.disc(0.92, 12, withA(fxWhite, 0.06), withA(fxWhite, 0.14))
		b.band(0.9, 1, 24, withA(fxWhite, 0.95), func(i int) bool { return i%4 == 3 })
	case MeshHazard:
		b.disc(0.92, 12, withA(fxYellow, 0.05), withA(fxYellow, 0.16))
		b.hazard(0.9, 1, 24)
	case MeshDot:
		b.disc(1, 12, withA(fxWhite, 1), withA(fxWhite, 0.9))
	case MeshStreak:
		b.streak()
	case MeshDash:
		for i := range 8 {
			x0 := float32(i) / 8
			b.flat(withA(fxWhite, 0.9), FxV{x0, FxDecalH, -0.5}, FxV{x0 + 0.08, FxDecalH, -0.5}, FxV{x0 + 0.08, FxDecalH, 0.5}, FxV{x0, FxDecalH, 0.5})
		}
	case MeshPuddle:
		b.puddle()
	case MeshBurst:
		b.spikes(8, 0.3, 1)
		b.disc(0.36, 8, withA(fxWhite, 0.9), withA(fxWhite, 0.9))
	case MeshCross:
		for _, a := range [2]float64{math.Pi / 4, -math.Pi / 4} {
			b.bar(a, 1, 0.16, withA(fxRed, 0.9))
		}
	case MeshShade:
		b.disc(1, 16, withA(fxNight, 0.66), withA(fxNight, 0.55))
		b.fadeOuter(16)
	default:
		makeDecal2(b, id)
	}
}

// flat adds a flat polygon (both sides are drawn, so any winding).
func (b *mb) flat(c color.NRGBA, pts ...FxV) { b.face(up, c, pts...) }

// ringPt is the point at angle a and radius r on the decal plane.
func ringPt(a float64, r float32, y float32) FxV {
	return FxV{float32(math.Cos(a)) * r, y, -float32(math.Sin(a)) * r}
}

// disc is a fan of n triangles of radius r: centre colour c, rim colour e.
func (b *mb) disc(r float32, n int, c, e color.NRGBA) {
	for i := range n {
		a0, a1 := 2*math.Pi*float64(i)/float64(n), 2*math.Pi*float64(i+1)/float64(n)
		b.triN(up, [3]FxV{{0, FxDecalH, 0}, ringPt(a0, r, FxDecalH), ringPt(a1, r, FxDecalH)}, [3]color.NRGBA{c, e, e})
	}
}

// band is the annulus r0..r1 in n segments of colour c; gap(i) leaves
// segment i out.
func (b *mb) band(r0, r1 float32, n int, c color.NRGBA, gap func(int) bool) {
	for i := range n {
		if gap != nil && gap(i) {
			continue
		}
		a0, a1 := 2*math.Pi*float64(i)/float64(n), 2*math.Pi*float64(i+1)/float64(n)
		b.flat(c, ringPt(a0, r0, FxDecalH), ringPt(a0, r1, FxDecalH), ringPt(a1, r1, FxDecalH), ringPt(a1, r0, FxDecalH))
	}
}

// fadeOuter is a soft outer edge on a band ending at radius 1: a thin
// annulus 1..1.12 fading from the band's alpha to nothing.
func (b *mb) fadeOuter(n int) {
	in, out := withA(fxNight, 0.55), withA(fxNight, 0)
	for i := range n {
		a0, a1 := 2*math.Pi*float64(i)/float64(n), 2*math.Pi*float64(i+1)/float64(n)
		p := [4]FxV{ringPt(a0, 1, FxDecalH), ringPt(a0, 1.12, FxDecalH), ringPt(a1, 1.12, FxDecalH), ringPt(a1, 1, FxDecalH)}
		b.triN(up, [3]FxV{p[0], p[1], p[2]}, [3]color.NRGBA{in, out, out})
		b.triN(up, [3]FxV{p[0], p[2], p[3]}, [3]color.NRGBA{in, out, in})
	}
}

// hazard is a dashed band of yellow and black tape, n segments.
func (b *mb) hazard(r0, r1 float32, n int) {
	for i := range n {
		c := withA(fxYellow, 0.95)
		if i%2 == 1 {
			c = withA(fxInk, 0.9)
		}
		a0, a1 := 2*math.Pi*float64(i)/float64(n), 2*math.Pi*float64(i+1)/float64(n)
		b.flat(c, ringPt(a0, r0, FxDecalH), ringPt(a0, r1, FxDecalH), ringPt(a1, r1, FxDecalH), ringPt(a1, r0, FxDecalH))
	}
}

// chevrons are n arrowheads at radius r pointing along dir (−1 inward,
// +1 outward), each two thin bars.
func (b *mb) chevrons(n int, r float32, dir float32) {
	c := withA(fxWhite, 0.95)
	for i := range n {
		a := 2*math.Pi*float64(i)/float64(n) + math.Pi/float64(n)
		ux, uz := float32(math.Cos(a)), -float32(math.Sin(a)) // outward
		tx, tz := -uz, ux                                     // along the rim
		tip := FxV{ux * (r + dir*0.14), FxDecalH, uz * (r + dir*0.14)}
		for _, s := range [2]float32{-1, 1} {
			wing := FxV{ux*(r-dir*0.06) + tx*s*0.2, FxDecalH, uz*(r-dir*0.06) + tz*s*0.2}
			nx, nz := wing.X-tip.X, wing.Z-tip.Z
			l := float32(math.Hypot(float64(nx), float64(nz)))
			px, pz := -nz/l*0.045, nx/l*0.045
			b.flat(c, FxV{tip.X - px, FxDecalH, tip.Z - pz}, FxV{tip.X + px, FxDecalH, tip.Z + pz},
				FxV{wing.X + px, FxDecalH, wing.Z + pz}, FxV{wing.X - px, FxDecalH, wing.Z - pz})
		}
	}
}

// spikes are n triangles round the centre from radius r0 out to r1.
func (b *mb) spikes(n int, r0, r1 float32) {
	c := withA(fxWhite, 0.95)
	for i := range n {
		a := 2 * math.Pi * float64(i) / float64(n)
		w := math.Pi / float64(n) * 0.55
		b.flat(c, ringPt(a-w, r0, FxDecalH), ringPt(a, r1, FxDecalH), ringPt(a+w, r0, FxDecalH))
	}
}

// bar is a strip of half length l and half width w through the centre at
// angle a.
func (b *mb) bar(a float64, l, w float32, c color.NRGBA) {
	ux, uz := float32(math.Cos(a)), -float32(math.Sin(a))
	px, pz := -uz*w, ux*w
	b.flat(c, FxV{-ux*l - px, FxDecalH, -uz*l - pz}, FxV{ux*l - px, FxDecalH, uz*l - pz},
		FxV{ux*l + px, FxDecalH, uz*l + pz}, FxV{-ux*l + px, FxDecalH, -uz*l + pz})
}

// streak is a trail from its tail at x 0 to its head at x 1, half a unit
// wide at the head: clear at the tail, bright at the head, with a white
// core.
func (b *mb) streak() {
	const n = 6
	for _, layer := range [2]struct {
		w, a float32
	}{{0.5, 0.9}, {0.16, 1}} {
		for i := range n {
			x0, x1 := float32(i)/n, float32(i+1)/n
			w0, w1 := layer.w*(0.25+0.75*x0), layer.w*(0.25+0.75*x1)
			c0, c1 := withA(fxWhite, float64(layer.a*x0*x0)), withA(fxWhite, float64(layer.a*x1*x1))
			p := [4]FxV{{x0, FxDecalH, -w0}, {x1, FxDecalH, -w1}, {x1, FxDecalH, w1}, {x0, FxDecalH, w0}}
			b.triN(up, [3]FxV{p[0], p[1], p[2]}, [3]color.NRGBA{c0, c1, c1})
			b.triN(up, [3]FxV{p[0], p[2], p[3]}, [3]color.NRGBA{c0, c1, c0})
		}
	}
}

// puddle is a wobbly pool of water with a shine, and the yellow wet-floor
// sign painted flat on it, upright as the camera sees it (its top toward
// −Z, north): a board with a warning triangle and its black 「!」. The
// words 「小心地滑」 are a 2D stamp over it (fxdata.go).
func (b *mb) puddle() {
	const n = 20
	deep, edge := withA(fxWater, 0.62), withA(fxWater, 0.42)
	r := func(i int) float32 { return 0.86 + 0.14*float32(math.Sin(float64(i)*2.1)*math.Cos(float64(i)*0.7)) }
	for i := range n {
		a0, a1 := 2*math.Pi*float64(i)/n, 2*math.Pi*float64(i+1)/n
		b.triN(up, [3]FxV{{0, FxDecalH, 0}, ringPt(a0, r(i), FxDecalH), ringPt(a1, r(i+1), FxDecalH)}, [3]color.NRGBA{deep, edge, edge})
	}
	shine := withA(fxWhite, 0.32)
	b.flat(shine, FxV{-0.62, FxDecalH, -0.34}, FxV{-0.2, FxDecalH, -0.56}, FxV{-0.12, FxDecalH, -0.48}, FxV{-0.54, FxDecalH, -0.24})
	y := float32(FxPrintH)
	// The sign stands at the puddle's south-east edge, so the 社畜 who made
	// it does not hide it.
	at := func(x, z float32) FxV { return FxV{0.4 + 0.75*x, y, 0.22 + 0.75*z} }
	board, ink := withA(fxYellow, 1), withA(fxInk, 1)
	b.flat(withA(fxInk, 0.55), at(-0.3, -0.32), at(0.34, -0.32), at(0.4, 0.42), at(-0.36, 0.42)) // its shadow
	b.flat(board, at(-0.26, -0.38), at(0.26, -0.38), at(0.34, 0.36), at(-0.34, 0.36))
	b.flat(ink, at(0, -0.3), at(0.24, 0.12), at(-0.24, 0.12))
	b.flat(board, at(0, -0.19), at(0.14, 0.06), at(-0.14, 0.06))
	b.flat(ink, at(-0.025, -0.12), at(0.025, -0.12), at(0.02, -0.02), at(-0.02, -0.02))
	b.flat(ink, at(-0.025, 0), at(0.025, 0), at(0.025, 0.035), at(-0.025, 0.035))
	b.flat(ink, at(-0.3, 0.2), at(0.3, 0.2), at(0.31, 0.27), at(-0.31, 0.27)) // a stripe under the words
}
