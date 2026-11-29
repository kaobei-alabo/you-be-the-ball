package main

import (
	"image/color"
	"math"
)

// heroMat is one material of the hero illustration: a 3-tone ramp (lit,
// base, shade) hue-shifted warm-to-cool, a deeper tone for the gaps
// between overlapping locks, and the outline its silhouette edge takes.
type heroMat struct {
	Hi, Base, Shade, Deep, Line color.RGBA
}

// vec is a point in hero-space pixels (pixel centres sit at .5).
type vec struct{ X, Y float64 }

// layer is one painted shape. Later layers sit on top of earlier ones.
type layer struct {
	mat  heroMat
	mask []bool
	flat bool // painted in Base only (no rim light or self shading)
}

// painter assembles the hero from overlapping shapes, then shades every
// pixel from the shapes around it: rim light on the top-left edge of each
// shape, shade on its bottom-right edge, and a deep line wherever an upper
// shape (a lock of fur) hangs over a lower one. That is what makes layered
// fur read as locks instead of one white blob.
type painter struct {
	W, H   int
	layers []layer
	top    []int // index of the topmost layer per pixel, -1 if empty
	pivot  vec   // rotation centre for the current transform
	angle  float64
	design heroView
}

// heroView maps design space (where shapes are authored) onto the canvas:
// design point Anchor lands on canvas point Origin, scaled by Scale.
type heroView struct {
	Anchor, Origin, Scale vec
}

func newPainter(w, h int, design heroView) *painter {
	top := make([]int, w*h)
	for i := range top {
		top[i] = -1
	}
	return &painter{W: w, H: h, top: top, design: design}
}

// tilt rotates every later shape by deg degrees (clockwise) about pivot.
// tilt(0, ...) turns it off.
func (p *painter) tilt(deg float64, pivot vec) {
	p.angle, p.pivot = deg*math.Pi/180, pivot
}

// local maps a canvas pixel centre into shape space: canvas to design
// space, then the inverse tilt.
func (p *painter) local(x, y int) vec {
	d := p.design
	v := vec{
		(float64(x)+0.5-d.Origin.X)/d.Scale.X + d.Anchor.X,
		(float64(y)+0.5-d.Origin.Y)/d.Scale.Y + d.Anchor.Y,
	}
	return rotate(v, p.pivot, -p.angle)
}

// at maps a shape-space point to canvas space (the inverse of local).
func (p *painter) at(v vec) vec {
	d := p.design
	r := rotate(v, p.pivot, p.angle)
	return vec{
		(r.X-d.Anchor.X)*d.Scale.X + d.Origin.X,
		(r.Y-d.Anchor.Y)*d.Scale.Y + d.Origin.Y,
	}
}

func rotate(v, pivot vec, rad float64) vec {
	px, py := v.X-pivot.X, v.Y-pivot.Y
	s, c := math.Sin(rad), math.Cos(rad)
	return vec{px*c - py*s + pivot.X, px*s + py*c + pivot.Y}
}

// fill adds a layer covering every pixel whose centre satisfies inside.
func (p *painter) fill(m heroMat, flat bool, inside func(v vec) bool) {
	mask := make([]bool, p.W*p.H)
	id := len(p.layers)
	for y := 0; y < p.H; y++ {
		for x := 0; x < p.W; x++ {
			if inside(p.local(x, y)) {
				mask[y*p.W+x] = true
				p.top[y*p.W+x] = id
			}
		}
	}
	p.layers = append(p.layers, layer{mat: m, mask: mask, flat: flat})
}

// ellipse paints an axis-aligned (before tilt) ellipse.
func (p *painter) ellipse(c vec, rx, ry float64, m heroMat) {
	p.fill(m, false, func(v vec) bool {
		dx, dy := (v.X-c.X)/rx, (v.Y-c.Y)/ry
		return dx*dx+dy*dy <= 1
	})
}

// lock paints a tapered lock of fur along the quadratic curve root→ctrl→
// tip: width w at the root, narrowing to a point at the tip.
func (p *painter) lock(root, ctrl, tip vec, w float64, m heroMat) {
	const steps = 48
	pts := make([]vec, steps+1)
	rad := make([]float64, steps+1)
	for i := range pts {
		s := float64(i) / steps
		u := 1 - s
		pts[i] = vec{
			u*u*root.X + 2*u*s*ctrl.X + s*s*tip.X,
			u*u*root.Y + 2*u*s*ctrl.Y + s*s*tip.Y,
		}
		rad[i] = w / 2 * math.Pow(u, 0.75)
	}
	p.fill(m, false, func(v vec) bool {
		for i, q := range pts {
			dx, dy := v.X-q.X, v.Y-q.Y
			if dx*dx+dy*dy <= rad[i]*rad[i] {
				return true
			}
		}
		return false
	})
}

func (p *painter) covered(id, x, y int) bool {
	if x < 0 || y < 0 || x >= p.W || y >= p.H {
		return false
	}
	return p.layers[id].mask[y*p.W+x]
}

func (p *painter) topAt(x, y int) int {
	if x < 0 || y < 0 || x >= p.W || y >= p.H {
		return -1
	}
	return p.top[y*p.W+x]
}

// shade picks the colour of pixel (x, y), whose topmost layer is id.
func (p *painter) shade(id, x, y int) color.RGBA {
	m := p.layers[id].mat
	if p.layers[id].flat {
		return m.Base
	}
	over := func(dx, dy int) bool { return p.topAt(x+dx, y+dy) > id }
	switch {
	case over(0, -1): // just under the hem of a lock above
		return m.Deep
	case over(-1, 0) || over(0, -2): // shadow cast down-right by it
		return m.Shade
	}
	own := func(dx, dy int) bool { return p.covered(id, x+dx, y+dy) }
	switch {
	case !own(0, 1) || !own(1, 0):
		return m.Shade
	case !own(0, -1) || !own(-1, 0) || !own(-1, -1):
		return m.Hi
	}
	return m.Base
}

// canvas renders the layers into a Canvas, each pixel remembering its
// material's outline colour for the outline pass.
func (p *painter) canvas() *Canvas {
	c := NewCanvas(p.W, p.H)
	for y := 0; y < p.H; y++ {
		for x := 0; x < p.W; x++ {
			id := p.top[y*p.W+x]
			if id < 0 {
				continue
			}
			c.Put(x, y, Ink{p.shade(id, x, y), p.layers[id].mat.Line})
		}
	}
	return p.despeckle(c)
}

// despeckle softens lone deep pixels (a lock's tip just touching the layer
// below) to the shade tone, so only real hem lines stay dark.
func (p *painter) despeckle(c *Canvas) *Canvas {
	out := c.clone()
	for y := 0; y < p.H; y++ {
		for x := 0; x < p.W; x++ {
			id := p.top[y*p.W+x]
			if id < 0 || c.At(x, y) != p.layers[id].mat.Deep {
				continue
			}
			lone := true
			for _, d := range [2]int{-1, 1} {
				if c.At(x+d, y) == c.At(x, y) || c.At(x+d, y-1) == c.At(x, y) || c.At(x+d, y+1) == c.At(x, y) {
					lone = false
				}
			}
			if lone {
				out.Put(x, y, Ink{p.layers[id].mat.Shade, p.layers[id].mat.Line})
			}
		}
	}
	return out
}
