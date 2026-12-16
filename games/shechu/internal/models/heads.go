package models

import "math"

// hairStyle is a haircut as two functions of the direction from the
// head's centre (az 0 = the face, pol 0 = the crown): cover is how far down
// the hair reaches at each azimuth, and volume how much it lifts the
// surface there (1 = flat on the scalp). The hair is the head's own
// surface pushed out, never a shell over it: Tetra3D sorts one mesh's
// triangles only roughly, so a shell over the scalp tears (the spike's
// lesson).
type hairStyle struct {
	bald   bool
	cover  func(az float64) float64
	volume func(az, pol float64) float64
	extra  func(b *body) // a ponytail, a bun, spikes
}

// headDir is the direction of c from the head's centre, as azimuth and
// polar angle, and its face coordinates: fx across (+ = the 社畜's left,
// the viewer's right) and fy up, both -1..1 on the front.
func headDir(c v3) (az, pol, fx, fy float64) {
	d := c.sub(rawHeadC)
	d = v3{d[0] / rawHeadR[0], d[1] / rawHeadR[1], d[2] / rawHeadR[2]}.unit()
	return math.Atan2(d[0], d[2]), math.Acos(min(max(d[1], -1), 1)), d[0], d[1]
}

// facePart paints part of the face: given the quad's direction from the
// head's centre, its colour, or false to leave it to the next part.
type facePart func(az, pol, fx, fy float64) (rgb, bool)

// head is the skull with its hair, the painted face, the ears and the
// neck. The look's face parts are tried last to first, so later ones win.
func (b *body) head() {
	l := b.l
	skin, hair := b.p.c(l.skin), b.p.c(l.hair)
	hs := l.hairCut
	vol := func(az, pol float64) float64 {
		if hs.bald || hs.volume == nil {
			return 1
		}
		c := hs.cover(az)
		return 1 + (hs.volume(az, pol)-1)*smooth(c+0.02, c-0.30, pol)
	}
	parts := append([]facePart{b.eyes()}, l.face...)
	b.m.sphere(rawHeadC, rawHeadR, b.d.headAround, b.d.headPolar, one(hHead), vol, func(c v3) slot {
		az, pol, fx, fy := headDir(c)
		for k := len(parts) - 1; k >= 0; k-- {
			if c, ok := parts[k](az, pol, fx, fy); ok {
				return b.p.c(c)
			}
		}
		if !hs.bald && pol < hs.cover(az) {
			return hair
		}
		return skin
	})
	b.m.tube([]ring{
		{c: v3{0, 1.27, -0.005}, rx: 0.052, rz: 0.048, w: one(hSpine)},
		{c: v3{0, 1.40, 0}, rx: 0.050, rz: 0.046, w: blend(hSpine, hHead, 0.9)},
	}, b.d.neck, -1, -1, false, solid(skin))
	if !l.noEars {
		for _, s := range []float64{-1, 1} {
			c := rawHeadC.add(v3{s * rawHeadR[0] * 0.97, -0.02, -0.01})
			b.m.sphere(c, v3{0.026, 0.040, 0.030}, b.d.ear, polarRows(3), one(hHead), nil, solid(skin))
		}
	}
	if hs.extra != nil {
		hs.extra(b)
	}
}

// eyes are two big dark ovals with a white glint (the glint only shows on
// a close-up, where the head has the rows for it).
func (b *body) eyes() facePart {
	y, fine := b.l.eyeY, b.d.fine
	return func(az, _, fx, fy float64) (rgb, bool) {
		if !front(az) {
			return rgb{}, false
		}
		for _, s := range []float64{-1, 1} {
			cx := 0.31 * s
			if fine && inEll(fx, fy, cx+0.03, y+0.045, 0.035, 0.04) {
				return colWhite, true
			}
			if inEll(fx, fy, cx, y, 0.095, 0.125) {
				return colInk, true
			}
		}
		return rgb{}, false
	}
}

func inEll(x, y, cx, cy, rx, ry float64) bool {
	dx, dy := (x-cx)/rx, (y-cy)/ry
	return dx*dx+dy*dy <= 1
}

// front is whether az faces forward.
func front(az float64) bool { return math.Cos(az) > 0 }

// mouth paints a mouth: wide is a grin, else a short line. Only a
// close-up's head has the rows to show it; in play a face is two eyes.
func mouth(c rgb, y float64, wide bool) facePart {
	return func(az, _, fx, fy float64) (rgb, bool) {
		if !front(az) {
			return rgb{}, false
		}
		if wide && inEll(fx, fy, 0, y, 0.20, 0.09) && fy < y+0.02 || !wide && math.Abs(fx) < 0.12 && math.Abs(fy-y) < 0.03 {
			return c, true
		}
		return rgb{}, false
	}
}

// blush is two pink cheeks.
func blush(c rgb, y float64) facePart {
	return func(az, _, fx, fy float64) (rgb, bool) {
		if front(az) && (inEll(fx, fy, 0.47, y, 0.10, 0.06) || inEll(fx, fy, -0.47, y, 0.10, 0.06)) {
			return c, true
		}
		return rgb{}, false
	}
}

// fringeBand paints a bald man's fringe: a band of hair from above the
// ears round the back of the head.
func fringeBand(c rgb) facePart {
	return func(az, pol, _, _ float64) (rgb, bool) {
		a := math.Abs(az)
		if a > 1.25 && pol > 1.20-0.15*smooth(1.6, 3.1, a) && pol < 1.85+0.1*smooth(1.6, 3.1, a) {
			return c, true
		}
		return rgb{}, false
	}
}

// glasses is a frame round each eye (a closed tube 1.5 cm off the face,
// far enough that Tetra3D's rough sorting never lets the face poke
// through), a bridge and two arms back to the ears. round frames have six
// corners, else four.
func (b *body) glasses(frame rgb, round bool) {
	s := b.p.c(frame)
	y := rawHeadC[1] + b.l.eyeY*rawHeadR[1]
	on := func(fx, dy float64) v3 { // a point on the face, pushed out
		fz := math.Sqrt(max(1-fx*fx-0.04, 0.05))
		return rawHeadC.add(v3{fx * rawHeadR[0], 0, fz * rawHeadR[2]}).add(v3{0, y - rawHeadC[1] + dy, glassesOff})
	}
	for _, side := range []float64{-1, 1} {
		cx := 0.31 * side
		var corners []v3
		n := 4
		if round {
			n = 6
		}
		for k := range n {
			a := math.Pi/4 + 2*math.Pi*float64(k)/float64(n)
			if round {
				a = 2 * math.Pi * float64(k) / float64(n)
			}
			corners = append(corners, on(cx+0.19*math.Cos(a)*1.25, 0.030*math.Sin(a)*1.6))
		}
		rs := make([]ring, len(corners))
		for k, c := range corners {
			rs[k] = ring{c: c, rx: 0.008, rz: 0.008, w: one(hHead)}
		}
		b.m.tube(rs, even(3), -1, -1, true, solid(s))
		// the arm from the frame's outer edge back above the ear
		out := on(cx+side*0.24, 0.005)
		ear := rawHeadC.add(v3{side * rawHeadR[0] * 1.08, y - rawHeadC[1] + 0.01, -0.02})
		b.m.tube([]ring{{c: out, rx: 0.007, rz: 0.007, w: one(hHead)}, {c: ear, rx: 0.007, rz: 0.007, w: one(hHead)}}, even(3), -1, -1, false, solid(s))
	}
	b.m.tube([]ring{{c: on(-0.12, 0.012), rx: 0.007, rz: 0.007, w: one(hHead)}, {c: on(0.12, 0.012), rx: 0.007, rz: 0.007, w: one(hHead)}}, even(3), -1, -1, false, solid(s))
}

// blob is a small ellipsoid on the head (a moustache, a bun, a nose):
// solid, and either well inside the skull or standing well off it.
func (b *body) blob(c, r v3, col rgb, j int) {
	b.m.sphere(c, r, b.d.blobAround, polarRows(3), one(j), nil, solid(b.p.c(col)))
}

// Haircuts several 社畜 share.

// sidePart is short hair parted at the side, lifted over one brow.
func sidePart(lift float64) hairStyle {
	return hairStyle{
		cover: func(az float64) float64 {
			a := math.Abs(az)
			return 0.85 + 0.55*smooth(0, math.Pi/2, a) + 0.40*smooth(math.Pi/2, math.Pi, a)
		},
		volume: func(az, pol float64) float64 {
			q := math.Exp(-((az+0.35)*(az+0.35)/0.25 + (pol-0.45)*(pol-0.45)/0.12))
			return 1.08 + lift*q
		},
	}
}

// bob is chin-length hair with a straight fringe.
func bob(fringe float64) hairStyle {
	return hairStyle{
		cover: func(az float64) float64 {
			return fringe + (2.16-fringe)*smooth(0.45, 1.05, math.Abs(az))
		},
		volume: func(az, pol float64) float64 {
			return 1.10 + 0.14*smooth(1.1, 2.0, pol)*smooth(0.5, 1.2, math.Abs(az))
		},
	}
}

// mop is thick untidy hair down to the brows.
func mop() hairStyle {
	return hairStyle{
		cover: func(az float64) float64 {
			a := math.Abs(az)
			return 1.12 + 0.50*smooth(0.4, math.Pi/2, a) + 0.30*smooth(math.Pi/2, math.Pi, a)
		},
		volume: func(az, pol float64) float64 {
			return 1.16 + 0.06*math.Sin(3*az+1)*math.Sin(2.6*pol)
		},
	}
}

// crop is short hair close to the head.
func crop() hairStyle {
	return hairStyle{
		cover: func(az float64) float64 {
			a := math.Abs(az)
			return 0.80 + 0.55*smooth(0, math.Pi/2, a) + 0.35*smooth(math.Pi/2, math.Pi, a)
		},
		volume: func(az, pol float64) float64 { return 1.07 },
	}
}

// long is hair to the shoulders, parted in the middle.
func long() hairStyle {
	return hairStyle{
		cover: func(az float64) float64 {
			return 0.95 + 1.55*smooth(0.35, 1.2, math.Abs(az))
		},
		volume: func(az, pol float64) float64 {
			return 1.09 + 0.12*smooth(1.0, 2.4, pol)*smooth(0.4, 1.4, math.Abs(az))
		},
	}
}
