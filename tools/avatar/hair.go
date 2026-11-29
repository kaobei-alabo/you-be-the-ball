package main

import "math"

// HairSpec describes a hairstyle as a handful of measurements; one builder
// per view turns it into layered locks. Locks of one group crease where
// they overlap (Painter's Strand rule), which draws the strands, and the
// cap carries a curved sheen band [spec 16.2]. Rows and columns are the
// rest head in the 40×56 frame (forehead hairline ≈ row 10).
type HairSpec struct {
	Vol      float64 // extra cap radius
	Top      float64 // extra cap height
	Fringe   float64 // bang tip row at the centre; 0 = bare forehead
	Locks    int     // bang locks across the forehead
	Sweep    float64 // bang tips shift (+ = towards the viewer's right)
	Choppy   float64 // alternate bang locks are this much shorter
	SideY    float64 // temple hair bottom row; >= 24 covers the ears
	Nape     float64 // back hair bottom row
	Curtains bool    // long locks over the shoulders in front
	Wavy     bool
	PartC    bool    // centre part
	Quiff    float64 // pompadour height above the cap
	Spikes   int
	Buzz     bool // stippled and tight
	Bald     bool
	Tail     string  // "", "pony", "bun"
	Asym     float64 // the viewer's right side is this much longer (bob)
}

// CoversEar reports whether side hair hides the ears.
func (h HairSpec) CoversEar() bool { return h.SideY >= 24 }

// Long reports whether hair falls past the neck.
func (h HairSpec) Long() bool { return h.Nape > 33 }

var hairStyles = map[string]HairSpec{
	"short":       {Fringe: 13, Locks: 6, Sweep: 1.5, Choppy: 1, SideY: 19, Nape: 28, Spikes: 4},
	"buzz":        {Vol: -1, Buzz: true, SideY: 18, Nape: 27},
	"crop_up":     {Fringe: 12, Locks: 5, Choppy: 1, SideY: 18, Nape: 27, Spikes: 6, Top: 1},
	"fringe":      {Fringe: 17, Locks: 7, Choppy: 1.5, SideY: 21, Nape: 29},
	"side_part":   {Vol: 0.5, Fringe: 12, Locks: 5, Sweep: 5, SideY: 19, Nape: 28, Quiff: 1.5},
	"pompadour":   {Quiff: 5, SideY: 18, Nape: 27},
	"mop":         {Vol: 1.4, Top: 1, Fringe: 20, Locks: 7, Choppy: 1.5, Sweep: 1, SideY: 26, Nape: 30},
	"wavy":        {Vol: 1, Top: 1, Fringe: 14, Locks: 6, Sweep: 2.5, Wavy: true, SideY: 21, Nape: 29},
	"bowl":        {Vol: 1.2, Fringe: 17.5, Locks: 9, Choppy: 0.6, SideY: 25, Nape: 29},
	"bald":        {Bald: true, SideY: 21, Nape: 26},
	"bob":         {Vol: 1, Fringe: 15, Locks: 6, Sweep: 3.5, SideY: 31, Asym: 2, Nape: 32},
	"long_bangs":  {Fringe: 18.5, Locks: 9, Choppy: 0.4, SideY: 30, Nape: 46, Curtains: true},
	"long_center": {PartC: true, SideY: 30, Nape: 47, Curtains: true},
	"long_wavy":   {Vol: 0.5, Fringe: 15, Locks: 5, Sweep: -4, Wavy: true, SideY: 30, Nape: 45, Curtains: true},
	"ponytail":    {Fringe: 13, Locks: 5, Sweep: 2, SideY: 19, Nape: 28, Tail: "pony"},
	"bun":         {Fringe: 12, Locks: 4, Sweep: -1, SideY: 19, Nape: 27, Tail: "bun"},
}

func smooth(t float64) float64 {
	t = math.Max(0, math.Min(1, t))
	return t * t * (3 - 2*t)
}

// hairOpt is the option set for a lock of hair.
func hairOpt() Opt { return Opt{Group: gHair, Strand: true, Shadow: 2, Shade: 1} }

// capTone draws the sheen band (and the buzz stipple) on the cap.
func (f figure) capTone(cx, cy, rx, ry float64, h HairSpec) func(x, y int) (Tone, bool) {
	off := f.p.Off
	return func(x, y int) (Tone, bool) {
		u := (float64(x) + 0.5 - off.X - cx) / rx
		v := (float64(y) + 0.5 - off.Y - cy) / ry
		if h.Buzz && (x+y)%2 == 0 && x%3 != 1 {
			return ToneShade, true
		}
		r := math.Hypot(u, v)
		if v < -0.25 && u < 0.45 && r > 0.6 && r < 0.76 {
			return ToneHi, true
		}
		return 0, false
	}
}

// drawBackHair paints hair that hangs behind the body (long hair, tails)
// for the front and side views; it is drawn before the body.
func (f figure) drawBackHair() {
	h, m := f.a.HairSpec, f.a.Hair
	if f.a.Look.Hat == "beanie" && !h.Long() {
		return
	}
	switch f.pos.View {
	case ViewFront:
		if h.Long() {
			f.p.Add(roundRectS(7, 14, 32, int(h.Nape), 5), m, Opt{Group: gBackHair, Shade: 2, Tone: f.lockLines(5)})
		}
		if h.Tail == "bun" {
			f.p.Add(ellipseS(20, 4, 5, 4), m, Opt{Group: gBackHair, Shade: 1})
		}
	case ViewSide:
		if h.Long() {
			f.p.Add(roundRectS(7, 14, 19, int(h.Nape), 4), m, Opt{Group: gBackHair, Shade: 2, Tone: f.lockLines(4)})
		}
		switch h.Tail {
		case "pony":
			f.p.Add(lockS(vec{10, 12}, vec{3, 22}, vec{7, 36}, 8), m, Opt{Group: gBackHair, Shade: 1})
		case "bun":
			f.p.Add(ellipseS(11, 6, 4.5, 4), m, Opt{Group: gBackHair, Shade: 1})
		}
	}
}

// lockLines draws vertical strand creases every n columns on a hair mass.
func (f figure) lockLines(n int) func(x, y int) (Tone, bool) {
	return func(x, y int) (Tone, bool) {
		if x%n == 2 && y%7 != 0 {
			return ToneShade, true
		}
		return 0, false
	}
}

func (f figure) drawHair() {
	h := f.a.HairSpec
	switch f.pos.View {
	case ViewFront:
		f.hairFront(h)
	case ViewBack:
		f.hairBack(h)
	default:
		f.hairSide(h)
	}
}

func (f figure) hairFront(h HairSpec) {
	m := f.a.Hair
	cx, cy := frameCX, 17.5-h.Top/2
	rx, ry := 13.8+h.Vol, 14.5+h.Top/2+h.Vol/2
	if h.Bald {
		f.p.Add(and(ellipseS(cx, cy, rx, ry), below(15), func(v vec) bool { return math.Abs(v.X-cx) > 10 }), m, hairOpt())
		return
	}
	hairline := func(v vec) bool {
		side := h.SideY
		if v.X > cx {
			side += h.Asym
		}
		return v.Y < 10.5+(side-10.5)*smooth((math.Abs(v.X-cx)-7)/3.5)
	}
	o := hairOpt()
	o.Shade, o.Tone = 2, f.capTone(cx, cy, rx, ry, h)
	f.p.Add(and(ellipseS(cx, cy, rx, ry), hairline), m, o)
	if h.SideY > 18 {
		f.sideLocks(h, cx)
	}
	if h.Curtains {
		f.curtains(h)
	}
	f.quiffAndSpikes(h, cx, 0)
	f.fringe(h, cx)
}

// sideLocks hang at the temples, over the ears when long enough.
func (f figure) sideLocks(h HairSpec, cx float64) {
	for _, s := range []float64{-1, 1} {
		bottom := h.SideY
		if s > 0 {
			bottom += h.Asym
		}
		root, ctrl, tip := vec{cx - 10*s, 9}, vec{cx - 13.5*s, 16}, vec{cx - 11.5*s, bottom}
		f.p.Add(lockS(root, ctrl, tip, 6+h.Vol), f.a.Hair, hairOpt())
		if bottom > 24 {
			f.p.Add(lockS(vec{cx - 8*s, 10}, vec{cx - 10*s, 18}, vec{cx - 9*s, bottom - 2}, 5), f.a.Hair, hairOpt())
		}
	}
}

// curtains are long locks falling over the shoulders.
func (f figure) curtains(h HairSpec) {
	wave := 0.0
	if h.Wavy {
		wave = 2.5
	}
	for _, s := range []float64{-1, 1} {
		for i, l := range []struct{ rx, ry, cx, tx, ty, w float64 }{
			{12.5, 13, 15.5, 14, h.Nape - 3, 6},
			{11, 12, 14, 12, h.Nape, 7},
			{9.8, 15, 11.5, 10.5, h.Nape - 8, 4.5},
		} {
			sign := 1.0
			if i%2 == 1 {
				sign = -1
			}
			root := vec{frameCX - l.rx*s, l.ry}
			ctrl := vec{frameCX - (l.cx+wave*sign)*s, (l.ry + l.ty) / 2}
			tip := vec{frameCX - (l.tx-wave*sign*0.5)*s, l.ty}
			f.p.Add(lockS(root, ctrl, tip, l.w), f.a.Hair, hairOpt())
		}
	}
}

func (f figure) quiffAndSpikes(h HairSpec, cx, lean float64) {
	m := f.a.Hair
	if f.a.Look.Hat != "none" { // flattened under the hat
		return
	}
	if h.Quiff > 0 {
		top := 7 - h.Quiff*0.4
		f.p.Add(and(ellipseS(cx+1.5+lean, top, 10, 3+h.Quiff*0.6), above(12)), m, hairOpt())
		for i := -2; i <= 2; i++ {
			x := cx + float64(i)*3.5 + lean
			f.p.Add(lockS(vec{x - 1, 11}, vec{x, top - 1}, vec{x + 3 + lean, top - h.Quiff*0.3}, 4.5), m, hairOpt())
		}
	}
	for i := 0; i < h.Spikes; i++ {
		t := float64(i)/math.Max(1, float64(h.Spikes-1)) - 0.5
		x := cx + t*18 + lean
		tipY := 2.5 - h.Top - (0.5-math.Abs(t))*2
		f.p.Add(lockS(vec{x, 9}, vec{x + 0.5, 5}, vec{x + 1.5 + t*3, tipY}, 4.5), m, hairOpt())
	}
}

// fringe hangs bang locks from the crown to row h.Fringe.
func (f figure) fringe(h HairSpec, cx float64) {
	m := f.a.Hair
	if h.PartC {
		for _, s := range []float64{-1, 1} {
			f.p.Add(lockS(vec{cx + 0.5*s, 5}, vec{cx + 7*s, 6.5}, vec{cx + 11*s, 19}, 8), m, hairOpt())
			f.p.Add(lockS(vec{cx + 1*s, 6}, vec{cx + 5*s, 8}, vec{cx + 9*s, 13}, 4), m, hairOpt())
		}
		return
	}
	if h.Fringe == 0 || h.Locks == 0 {
		return
	}
	n := h.Locks
	span := 20.0
	order := make([]int, n)
	for i := range order {
		order[i] = i
		if h.Sweep < 0 {
			order[i] = n - 1 - i
		}
	}
	for _, i := range order {
		t := (float64(i) + 0.5) / float64(n)
		x := cx - span/2 + t*span
		tipY := h.Fringe - math.Abs(t-0.5)*2.5
		if i%2 == 1 {
			tipY -= h.Choppy
		}
		curl := 0.0
		if h.Wavy {
			curl = 1.5 * float64(i%2*2-1)
		}
		root := vec{x - h.Sweep*0.3, 6}
		ctrl := vec{x + h.Sweep*0.4, (6+tipY)/2 - 1}
		tip := vec{x + h.Sweep + curl, tipY}
		f.p.Add(lockS(root, ctrl, tip, span/float64(n)*1.8), m, hairOpt())
	}
}

func (f figure) hairBack(h HairSpec) {
	m := f.a.Hair
	cx, cy := frameCX, 17.5-h.Top/2
	rx, ry := 13.8+h.Vol, 14.5+h.Top/2+h.Vol/2
	nape := math.Min(h.Nape, 30)
	if h.Bald {
		f.p.Add(and(ellipseS(cx, cy, rx, ry), below(15), above(27)), m, hairOpt())
		return
	}
	earGap := func(v vec) bool { return h.CoversEar() || v.Y < 18 || math.Abs(v.X-cx) < 11.2 }
	o := hairOpt()
	o.Shade, o.Tone = 2, f.capTone(cx, cy, rx, ry, h)
	f.p.Add(and(ellipseS(cx, cy, rx, ry+1), above(nape+1), earGap), m, o)
	for i := 0; i < 6; i++ {
		t := (float64(i) + 0.5) / 6
		x := cx - 11 + t*22
		f.p.Add(and(lockS(vec{cx + (x-cx)*0.2, 6}, vec{x, 14}, vec{x + (x-cx)*0.1, nape}, 6.5), earGap), m, hairOpt())
	}
	if h.Long() {
		f.p.Add(roundRectS(7, 16, 32, int(h.Nape), 5), m, Opt{Group: gHair, Shade: 2, Tone: f.lockLines(5)})
		for i := 0; i < 5; i++ {
			x := 9.5 + float64(i)*5
			f.p.Add(lockS(vec{x, 20}, vec{x + 1, h.Nape - 6}, vec{x, h.Nape + 1}, 5.5), m, hairOpt())
		}
	}
	f.quiffAndSpikes(h, cx, 0)
	switch h.Tail {
	case "pony":
		f.p.Add(lockS(vec{20, 13}, vec{22, 25}, vec{20, 40}, 8), m, hairOpt())
		f.p.Add(roundRectS(18, 13, 21, 14, 0.8), f.a.Accent, Opt{Group: gHeadAcc})
	case "bun":
		f.p.Add(ellipseS(20, 5, 5, 4), m, hairOpt())
		f.p.Add(roundRectS(17, 8, 22, 9, 0.8), f.a.Accent, Opt{Group: gHeadAcc})
	}
}

func (f figure) hairSide(h HairSpec) {
	m := f.a.Hair
	cx, cy := 19.0, 17.5-h.Top/2
	rx, ry := 13.8+h.Vol, 14.5+h.Top/2+h.Vol/2
	if h.Bald {
		f.p.Add(and(ellipseS(cx, cy, rx, ry), below(15), leftOf(16), above(27)), m, hairOpt())
		return
	}
	nape := math.Min(h.Nape, 30)
	ear := 15.5
	if h.CoversEar() {
		ear = nape
	}
	clip := func(v vec) bool {
		switch {
		case v.X >= 22:
			return v.Y < 10.5
		case v.X >= 14.5:
			return v.Y < ear
		}
		return v.Y < nape
	}
	o := hairOpt()
	o.Shade, o.Tone = 2, f.capTone(cx, cy, rx, ry, h)
	f.p.Add(and(ellipseS(cx, cy, rx, ry), clip), m, o)
	for i, l := range []struct{ r, c, t vec }{
		{vec{20, 5}, vec{9, 9}, vec{8, nape - 1}},
		{vec{21, 6}, vec{13, 12}, vec{12, nape}},
		{vec{22, 8}, vec{16, 13}, vec{16.5, ear}},
	} {
		w := 7.0 - float64(i)
		f.p.Add(and(lockS(l.r, l.c, l.t, w), clip), m, hairOpt())
	}
	if h.Long() || h.CoversEar() {
		f.p.Add(lockS(vec{19, 10}, vec{14.5, 20}, vec{16, math.Min(h.Nape, h.SideY+h.Asym)}, 7), m, hairOpt())
	}
	f.quiffAndSpikes(h, cx+1.5, 1.5)
	f.fringeSide(h)
}

func (f figure) fringeSide(h HairSpec) {
	m := f.a.Hair
	switch {
	case h.PartC:
		f.p.Add(lockS(vec{21, 5}, vec{27, 8}, vec{31, 15}, 9), m, hairOpt())
		return
	case h.Fringe == 0:
		return
	}
	for i := 0; i < 3; i++ {
		x := 18.0 + float64(i)*4
		tipY := h.Fringe - float64(2-i)*0.8
		if i == 1 {
			tipY -= h.Choppy
		}
		tipX := math.Min(x+6+math.Max(h.Sweep, 0)*0.4, 32)
		f.p.Add(lockS(vec{x, 5}, vec{x + 4, 7}, vec{tipX, tipY}, 7), m, hairOpt())
	}
}
