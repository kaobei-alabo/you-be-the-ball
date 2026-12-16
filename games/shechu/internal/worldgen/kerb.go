package worldgen

import (
	"fmt"
	"math"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// Kerbs fill the closed cells that no lot covers next to open ground. They
// are the staircase the conservative mask leaves along the diagonal and
// round streets (architecture 3.2: a foot stops up to about 5 px before the
// true kerb line, and lots keep 1 px off it), so that where a unit stops,
// something solid is drawn. A kerb is a Solid with Source SrcGround: its
// footprint is the closed cells of the Walk mask themselves, and it is
// built from whole closed cells only.

// coverage is which map pixels some lot covers (by pixel centre).
type coverage struct{ px []bool }

// newCoverage fills every lot polygon at 1 px, row by row.
func newCoverage(w *world.World) *coverage {
	c := &coverage{px: make([]bool, world.WorldW*world.WorldH)}
	for i := range w.Lots {
		poly := make([]fv, len(w.Lots[i].Poly))
		for k, p := range w.Lots[i].Poly {
			poly[k] = fvOf(p)
		}
		_, y0, _, y1 := bounds(poly)
		for y := max(0, int(y0)); y < min(world.WorldH, int(math.Ceil(y1))); y++ {
			xl, xr, ok := rowSpan(poly, float64(y)+0.5)
			if !ok {
				continue
			}
			for x := max(0, int(math.Ceil(xl-0.5))); x < world.WorldW && float64(x)+0.5 <= xr; x++ {
				c.px[y*world.WorldW+x] = true
			}
		}
	}
	return c
}

// rowSpan is where the horizontal line y crosses convex polygon p.
func rowSpan(p []fv, y float64) (xl, xr float64, ok bool) {
	xl, xr = math.Inf(1), math.Inf(-1)
	for k, a := range p {
		b := p[(k+1)%len(p)]
		if (a.y > y) == (b.y > y) {
			continue
		}
		x := a.x + (b.x-a.x)*(y-a.y)/(b.y-a.y)
		xl, xr = math.Min(xl, x), math.Max(xr, x)
	}
	return xl, xr, xl <= xr
}

// cellCovered is whether every pixel of mask cell (i, j) is under a lot.
func (c *coverage) cellCovered(i, j int) bool {
	for y := j * world.MaskCell; y < (j+1)*world.MaskCell; y++ {
		for x := i * world.MaskCell; x < (i+1)*world.MaskCell; x++ {
			if !c.px[y*world.WorldW+x] {
				return false
			}
		}
	}
	return true
}

// kerbCell is whether closed cell (i, j) gets a kerb: near open ground, not
// under a building (which draws itself) and not already under a lot.
func kerbCell(w *world.World, c *coverage, i, j int) bool {
	m := &w.Masks[world.LayerWalk]
	if m.Open(i, j) || !nearOpen(m, i, j) {
		return false
	}
	cb := world.CellBox(i, j)
	for k := range w.Buildings {
		b := w.Buildings[k].Box
		if cb.X0 < b.X1 && b.X0 < cb.X1 && cb.Y0 < b.Y1 && b.Y0 < cb.Y1 {
			return false
		}
	}
	return !c.cellCovered(i, j)
}

// nearOpen is whether an open cell lies within KerbReach cells of (i, j).
func nearOpen(m *world.Mask, i, j int) bool {
	for dj := -KerbReach; dj <= KerbReach; dj++ {
		for di := -KerbReach; di <= KerbReach; di++ {
			if m.Open(i+di, j+dj) {
				return true
			}
		}
	}
	return false
}

// kerbPieces merges kerb cells into runs along each row, each run a box
// and a piece of its own.
func kerbPieces(w *world.World, c *coverage) []*piece {
	var out []*piece
	for j := range world.MaskH {
		for i := 0; i < world.MaskW; i++ {
			if !kerbCell(w, c, i, j) {
				continue
			}
			i1 := i + 1
			for i1 < world.MaskW && kerbCell(w, c, i1, j) {
				i1++
			}
			x0, x1 := float64(i*world.MaskCell), float64(i1*world.MaskCell)
			y0, y1 := float64(j*world.MaskCell), float64((j+1)*world.MaskCell)
			m := newMesh(fmt.Sprintf("kerb%03d_%03d", j, i), ClassSolid, Source{SrcGround, 0})
			// The kerb stone, painted in its half's colour like the lots'
			// street sides: a top, and a front where the street is south of
			// it (its short east and west risers are a few px of nothing).
			h := halfIdx(w.HalfOf(world.PX((x0+x1)/2, (y0+y1)/2)))
			m.flat(x0, y0, x1, y1, KerbHeight, curbTop[h])
			if w.Masks[world.LayerWalk].Open(i, j+1) || w.Masks[world.LayerWalk].Open(i1-1, j+1) {
				m.quad(at(x0, y1, 0), at(x1, y1, 0), at(x1, y1, KerbHeight), at(x0, y1, KerbHeight), [3]float64{0, 0, 1},
					shadeCol(curbCol[h], wallFoot), curbCol[h])
			}
			out = append(out, newPiece(m, rectPoly(x0, y0, x1, y1), 0, KerbHeight, nil))
			i = i1 - 1
		}
	}
	return out
}
