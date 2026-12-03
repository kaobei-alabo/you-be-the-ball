package avatar

// Painter assembles a sprite from overlapping shapes ("layers"), then shades
// every pixel from the shapes around it, the way Gather-style sprites are
// drawn by hand:
//
//   - a 1 px line in the upper part's Line colour wherever a part of one
//     group (an arm, a collar, the hair) sits over a part of another group;
//   - a Deep crease where a lock of hair (or a fold) of the same group hangs
//     over another, which is what turns a hair blob into strands;
//   - a cast shadow under parts that overhang (hair over the forehead, the
//     head over the neck);
//   - otherwise soft form shading: a lit rim on the top-left edge and a
//     shade band on the bottom-right edge of each shape.
//
// The silhouette's own outline is added later by Canvas.Outlined.
type Painter struct {
	W, H   int
	Off    Vec // added to every later shape's position
	layers []player
	top    []int // topmost layer per pixel, -1 if empty
}

// Opt configures one layer.
type Opt struct {
	Group  int  // parts of one group never outline each other
	Flat   bool // paint FlatT only: no form shading
	FlatT  Tone
	NoLine bool // draws no outline on the layers below it
	Strand bool // within its group, creases the layer below where it overlaps
	Shadow int  // rows of shade it casts on other groups below it
	Shade  int  // width of the bottom/right shade band (0 = 1 px)
	NoHi   bool // no lit rim on the top-left edge
	// Tone overrides the form shading where it returns ok.
	Tone func(x, y int) (Tone, bool)
}

type player struct {
	mat  Mat
	opt  Opt
	mask []bool
}

// NewPainter returns an empty w×h painter.
func NewPainter(w, h int) *Painter {
	top := make([]int, w*h)
	for i := range top {
		top[i] = -1
	}
	return &Painter{W: w, H: h, top: top}
}

// Add paints shape s (offset by p.Off) with material m on top of
// everything so far.
func (p *Painter) Add(s Shape, m Mat, o Opt) {
	mask := make([]bool, p.W*p.H)
	id := len(p.layers)
	for y := 0; y < p.H; y++ {
		for x := 0; x < p.W; x++ {
			if s(Vec{float64(x) + 0.5 - p.Off.X, float64(y) + 0.5 - p.Off.Y}) {
				mask[y*p.W+x] = true
				p.top[y*p.W+x] = id
			}
		}
	}
	p.layers = append(p.layers, player{mat: m, opt: o, mask: mask})
}

func (p *Painter) in(x, y int) bool { return x >= 0 && y >= 0 && x < p.W && y < p.H }

func (p *Painter) topAt(x, y int) int {
	if !p.in(x, y) {
		return -1
	}
	return p.top[y*p.W+x]
}

// GroupAt is the group of the topmost layer at (x, y), or -1.
func (p *Painter) GroupAt(x, y int) int {
	if id := p.topAt(x, y); id >= 0 {
		return p.layers[id].opt.Group
	}
	return -1
}

// run counts the layer's pixels from (x, y) stepping (dx, dy), up to cap.
func (p *Painter) run(id, x, y, dx, dy, limit int) int {
	n := 0
	for n < limit && p.in(x, y) && p.layers[id].mask[y*p.W+x] {
		n++
		x, y = x+dx, y+dy
	}
	return n
}

var neighbours4 = [4][2]int{{0, -1}, {-1, 0}, {1, 0}, {0, 1}}

// shade picks the colour of pixel (x, y), whose topmost layer is id.
func (p *Painter) shade(id, x, y int) Ink {
	l := p.layers[id]
	ink := func(t Tone) Ink { return Ink{l.mat.At(t), l.mat.Line} }
	if l.opt.Flat {
		return ink(l.opt.FlatT)
	}
	for _, d := range neighbours4 {
		up := p.topAt(x+d[0], y+d[1])
		if up <= id {
			continue
		}
		u := p.layers[up]
		switch {
		case u.opt.Group != l.opt.Group && !u.opt.NoLine:
			return Ink{u.mat.Line, l.mat.Line}
		case u.opt.Group == l.opt.Group && u.opt.Strand:
			return ink(ToneDeep)
		}
	}
	for dy := 1; dy <= 3; dy++ {
		up := p.topAt(x, y-dy)
		if up > id && p.layers[up].opt.Group != l.opt.Group && p.layers[up].opt.Shadow >= dy {
			return ink(ToneShade)
		}
	}
	if l.opt.Tone != nil {
		if t, ok := l.opt.Tone(x, y); ok {
			return ink(t)
		}
	}
	sw := max(1, l.opt.Shade)
	if p.run(id, x, y, 1, 0, sw+1) <= sw || p.run(id, x, y, 0, 1, sw+1) <= sw {
		return ink(ToneShade)
	}
	if !l.opt.NoHi && (p.run(id, x, y, -1, 0, 2) == 1 || p.run(id, x, y, 0, -1, 2) == 1) {
		return ink(ToneHi)
	}
	return ink(ToneBase)
}

// Canvas renders the layers; each pixel remembers its material's line
// colour for the outline pass.
func (p *Painter) Canvas() *Canvas {
	c := NewCanvas(p.W, p.H)
	for y := 0; y < p.H; y++ {
		for x := 0; x < p.W; x++ {
			if id := p.top[y*p.W+x]; id >= 0 {
				c.Put(x, y, p.shade(id, x, y))
			}
		}
	}
	return c
}
