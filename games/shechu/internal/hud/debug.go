package hud

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/view"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The debug views of architecture 6.9, drawn over the 3D picture through
// the same Projector as the names: what blocks movement, seen against what
// is drawn.

// edge is one run of the Walk mask's boundary between an open and a closed
// cell, in map px.
type edge struct{ x0, y0, x1, y1 float32 }

// wallEdges is every open/closed cell boundary of the Walk mask, merged
// into straight runs (a few thousand).
func wallEdges(m *world.Mask) []edge {
	open := func(i, j int) bool {
		return i >= 0 && j >= 0 && i < world.MaskW && j < world.MaskH && m.Open(i, j)
	}
	const c = world.MaskCell
	var out []edge
	for j := 0; j <= world.MaskH; j++ { // horizontal boundaries above row j
		for i := 0; i < world.MaskW; {
			if open(i, j) == open(i, j-1) {
				i++
				continue
			}
			i0, a := i, open(i, j)
			for i < world.MaskW && open(i, j) != open(i, j-1) && open(i, j) == a {
				i++
			}
			out = append(out, edge{float32(i0 * c), float32(j * c), float32(i * c), float32(j * c)})
		}
	}
	for i := 0; i <= world.MaskW; i++ { // vertical boundaries left of column i
		for j := 0; j < world.MaskH; {
			if open(i, j) == open(i-1, j) {
				j++
				continue
			}
			j0, a := j, open(i, j)
			for j < world.MaskH && open(i, j) != open(i-1, j) && open(i, j) == a {
				j++
			}
			out = append(out, edge{float32(i * c), float32(j0 * c), float32(i * c), float32(j * c)})
		}
	}
	return out
}

// wallLift is how high above the ground the edges are drawn (units), just
// over the kerb paint.
const wallLift = 0.02

// DrawWalls draws every Walk-mask edge near the camera in red over dst
// (SHECHU_DEBUG=walls, shechu3d -walls): where units stop, to be checked
// by eye against the drawn kerbs, blocks and buildings.
func (h *HUD) DrawWalls(dst *ebiten.Image, cam view.CameraPose, p Projector, k int) {
	if h.walls == nil {
		h.walls = wallEdges(&world.Get().Masks[world.LayerWalk])
	}
	x0, y0, x1, y1 := groundBounds(cam)
	w := float32(k)
	for _, e := range h.walls {
		if max(e.x0, e.x1) < x0 || min(e.x0, e.x1) > x1 || max(e.y0, e.y1) < y0 || min(e.y0, e.y1) > y1 {
			continue
		}
		ax, ay, ok1 := p.Project(float64(e.x0), float64(e.y0), wallLift)
		bx, by, ok2 := p.Project(float64(e.x1), float64(e.y1), wallLift)
		if ok1 || ok2 {
			vector.StrokeLine(dst, float32(ax), float32(ay), float32(bx), float32(by), w, colWall, false)
		}
	}
}

// DrawFeet outlines every unit's foot box on the ground (SHECHU_DEBUG=feet).
func (h *HUD) DrawFeet(dst *ebiten.Image, f *view.Frame, p Projector, k int) {
	for i := range f.Units {
		u := &f.Units[i]
		ft := world.FootOf(u.Kind)
		hw, hh := float64(ft.HW)/world.Sub, float64(ft.HH)/world.Sub
		c := [4][2]float64{{u.X - hw, u.Y - hh}, {u.X + hw, u.Y - hh}, {u.X + hw, u.Y + hh}, {u.X - hw, u.Y + hh}}
		for j := range c {
			a, b := c[j], c[(j+1)%4]
			ax, ay, ok1 := p.Project(a[0], a[1], wallLift)
			bx, by, ok2 := p.Project(b[0], b[1], wallLift)
			if ok1 && ok2 {
				vector.StrokeLine(dst, float32(ax), float32(ay), float32(bx), float32(by), float32(k), colFoot, false)
			}
		}
	}
}

// groundBounds is the map-px box round the ground the camera sees, with a
// margin.
func groundBounds(cam view.CameraPose) (x0, y0, x1, y1 float32) {
	q := cam.Ground(view.CamAspect)
	lx, ly, hx, hy := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, c := range q {
		lx, ly, hx, hy = min(lx, c[0]), min(ly, c[1]), max(hx, c[0]), max(hy, c[1])
	}
	const m = 64
	return float32(lx - m), float32(ly - m), float32(hx + m), float32(hy + m)
}
