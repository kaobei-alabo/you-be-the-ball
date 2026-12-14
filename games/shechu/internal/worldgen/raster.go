package worldgen

import (
	"math"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// HeightGrid is the top of what is drawn over each cell of the map, in
// units. The view uses it for shot arcs over roofs, the tests for "nothing
// walkable looks blocked".
type HeightGrid struct {
	W, H   int
	CellPx float64
	Top    []float32 // row-major, W*H
}

// Raster is the height grid of the meshes whose class keep accepts. It is
// conservative: a cell takes the highest vertex of every triangle whose
// ground outline meets the cell's open square, so a wall standing exactly
// on a cell edge counts for neither side, and anything that reaches into a
// cell at all counts at its full height.
func Raster(ms []Mesh, keep func(Class) bool, cellPx float64) HeightGrid {
	h := HeightGrid{W: int(math.Ceil(world.WorldW / cellPx)), H: int(math.Ceil(world.WorldH / cellPx)), CellPx: cellPx}
	h.Top = make([]float32, h.W*h.H)
	for k := range ms {
		m := &ms[k]
		if !keep(m.Class) {
			continue
		}
		for t := 0; t+2 < len(m.Idx); t += 3 {
			a, b, c := m.Pos[m.Idx[t]], m.Pos[m.Idx[t+1]], m.Pos[m.Idx[t+2]]
			h.addTri(a, b, c)
		}
	}
	return h
}

// addTri raises every cell the triangle's outline meets to its top.
func (h *HeightGrid) addTri(a, b, c V3) {
	top := max(a.Y, b.Y, c.Y)
	if top <= 0 {
		return
	}
	var tr [3]fv
	for k, v := range [3]V3{a, b, c} {
		x, y := pxOf(v)
		tr[k] = fv{x, y}
	}
	x0, y0, x1, y1 := bounds(tr[:])
	i0, i1 := max(0, int(math.Floor(x0/h.CellPx))), min(h.W-1, int(math.Floor(x1/h.CellPx)))
	j0, j1 := max(0, int(math.Floor(y0/h.CellPx))), min(h.H-1, int(math.Floor(y1/h.CellPx)))
	for j := j0; j <= j1; j++ {
		for i := i0; i <= i1; i++ {
			sq := [4]float64{float64(i) * h.CellPx, float64(j) * h.CellPx, float64(i+1) * h.CellPx, float64(j+1) * h.CellPx}
			if triMeetsOpenBox(tr, sq) && h.Top[j*h.W+i] < top {
				h.Top[j*h.W+i] = top
			}
		}
	}
}

// triMeetsOpenBox is whether the closed triangle t meets the open box
// (x0, y0)-(x1, y1), by separating axes: the box's two and the triangle's
// edge normals. Touching does not count, because the box is open.
func triMeetsOpenBox(t [3]fv, b [4]float64) bool {
	x0, y0, x1, y1 := bounds(t[:])
	if x1 <= b[0] || x0 >= b[2] || y1 <= b[1] || y0 >= b[3] {
		return false
	}
	for k := range 3 {
		p, q := t[k], t[(k+1)%3]
		nx, ny := q.y-p.y, p.x-q.x
		if nx == 0 && ny == 0 {
			continue
		}
		tlo, thi := math.Inf(1), math.Inf(-1)
		for _, v := range t {
			d := nx*v.x + ny*v.y
			tlo, thi = math.Min(tlo, d), math.Max(thi, d)
		}
		blo, bhi := math.Inf(1), math.Inf(-1)
		for _, c := range [4]fv{{b[0], b[1]}, {b[2], b[1]}, {b[2], b[3]}, {b[0], b[3]}} {
			d := nx*c.x + ny*c.y
			blo, bhi = math.Min(blo, d), math.Max(bhi, d)
		}
		if thi <= blo || tlo >= bhi {
			return false
		}
	}
	return true
}

// At is the top at map pixel (xPx, yPx); 0 outside the grid.
func (h HeightGrid) At(xPx, yPx float64) float32 {
	if h.CellPx <= 0 || xPx < 0 || yPx < 0 {
		return 0
	}
	i, j := int(xPx/h.CellPx), int(yPx/h.CellPx)
	if i >= h.W || j >= h.H {
		return 0
	}
	return h.Top[j*h.W+i]
}

// MaxAlong is the highest top on the segment from (ax, ay) to (bx, by), in
// map pixels, sampled every half cell (so no cell the segment crosses
// properly is skipped).
func (h HeightGrid) MaxAlong(ax, ay, bx, by float64) float32 {
	if h.CellPx <= 0 {
		return 0
	}
	n := int(math.Ceil(math.Hypot(bx-ax, by-ay)/(h.CellPx/2))) + 1
	best := h.At(ax, ay)
	for k := 1; k <= n; k++ {
		t := float64(k) / float64(n)
		best = max(best, h.At(ax+(bx-ax)*t, ay+(by-ay)*t))
	}
	return best
}
