package courtgen

import (
	"image"
	"math"
	"sort"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
)

// Kind is the material of one grid cell.
type Kind uint8

const (
	KindFloor Kind = iota // office floor around the court
	KindPanel             // HUD / roster strip
	KindWall              // back-wall skirting under the HUD
	KindGap               // out-of-bounds opening (no desks)
	KindInner             // carpeted inner court
	KindDesk              // outfield desk band
)

// Cell is one tile of the court grid. Cells are at most tile×tile; the grid's
// column and row edges are every edge of every sim.Layout rectangle, with long
// spans cut into tiles, so cells never straddle a geometry boundary.
type Cell struct {
	Rect image.Rectangle
	Kind Kind
	Side sim.Side // desk cells: which outfield
	Desk int      // desk cells: index into Outfield.Desks, else -1
}

// Grid is a row-major grid of cells.
type Grid struct {
	Cols, Rows int
	cells      []Cell
}

// At returns the cell at column c, row r; ok is false outside the grid.
func (g Grid) At(c, r int) (Cell, bool) {
	if c < 0 || r < 0 || c >= g.Cols || r >= g.Rows {
		return Cell{Desk: -1}, false
	}
	return g.cells[r*g.Cols+c], true
}

func (g Grid) is(c, r int, k Kind) bool {
	cell, ok := g.At(c, r)
	return ok && cell.Kind == k
}

// Nb is a bit set of the 8 neighbours of a cell that share its kind.
type Nb uint8

const (
	NbN Nb = 1 << iota
	NbS
	NbW
	NbE
	NbNW
	NbNE
	NbSW
	NbSE
)

// Neighbours reports which of the 8 neighbours of (c, r) are of kind k.
// Cells outside the grid never match.
func (g Grid) Neighbours(c, r int, k Kind) Nb {
	var n Nb
	for _, d := range []struct {
		dc, dr int
		bit    Nb
	}{
		{0, -1, NbN}, {0, 1, NbS}, {-1, 0, NbW}, {1, 0, NbE},
		{-1, -1, NbNW}, {1, -1, NbNE}, {-1, 1, NbSW}, {1, 1, NbSE},
	} {
		if g.is(c+d.dc, r+d.dr, k) {
			n |= d.bit
		}
	}
	return n
}

// Tile is the autotile decision for one cell of a solid region (a desk run)
// seen in pokesurvivor's 3/4 top-down view: outlines where the region ends,
// a front face on its south side, rounded outer corners and a dark notch in
// concave (inner) corners.
type Tile struct {
	EdgeN, EdgeS, EdgeW, EdgeE         bool // outline on that side
	Face                               bool // front face along the south edge
	RoundNW, RoundNE, RoundSW, RoundSE bool // outer corners: cut away
	InnerNW, InnerNE, InnerSW, InnerSE bool // inner corners: dark notch
}

// Autotile maps a neighbour set to the pieces a cell must draw.
func Autotile(n Nb) Tile {
	has := func(b Nb) bool { return n&b != 0 }
	N, S, W, E := has(NbN), has(NbS), has(NbW), has(NbE)
	return Tile{
		EdgeN: !N, EdgeS: !S, EdgeW: !W, EdgeE: !E,
		Face:    !S,
		RoundNW: !N && !W, RoundNE: !N && !E,
		RoundSW: !S && !W, RoundSE: !S && !E,
		InnerNW: N && W && !has(NbNW), InnerNE: N && E && !has(NbNE),
		InnerSW: S && W && !has(NbSW), InnerSE: S && E && !has(NbSE),
	}
}

// BuildGrid cuts the screen into cells along every edge of l's rectangles.
func BuildGrid(l sim.Layout) Grid {
	rects := []sim.Rect{l.HUD, l.Roster, l.Inner, l.Gaps[0], l.Gaps[1]}
	for _, o := range l.Out {
		rects = append(rects, o.Desks[:]...)
	}
	xs, ys := []int{0, sim.ScreenW}, []int{0, sim.ScreenH}
	for _, r := range rects {
		ir := irect(r)
		xs = append(xs, ir.Min.X, ir.Max.X)
		ys = append(ys, ir.Min.Y, ir.Max.Y)
	}
	xs, ys = splitSpans(xs), splitSpans(ys)
	g := Grid{Cols: len(xs) - 1, Rows: len(ys) - 1}
	g.cells = make([]Cell, 0, g.Cols*g.Rows)
	for r := 0; r < g.Rows; r++ {
		for c := 0; c < g.Cols; c++ {
			g.cells = append(g.cells, classify(l, image.Rect(xs[c], ys[r], xs[c+1], ys[r+1])))
		}
	}
	return g
}

// splitSpans sorts and dedups edges, then cuts any span longer than a tile
// into whole tiles (the remainder goes last).
func splitSpans(edges []int) []int {
	sort.Ints(edges)
	out := []int{edges[0]}
	for _, e := range edges[1:] {
		last := out[len(out)-1]
		if e == last {
			continue
		}
		for p := last + tile; p < e; p += tile {
			out = append(out, p)
		}
		out = append(out, e)
	}
	return out
}

func classify(l sim.Layout, r image.Rectangle) Cell {
	ctr := sim.Vec{X: float64(r.Min.X+r.Max.X) / 2, Y: float64(r.Min.Y+r.Max.Y) / 2}
	cell := Cell{Rect: r, Kind: KindFloor, Desk: -1}
	courtTop := math.Inf(1)
	for _, o := range l.Out {
		for i, d := range o.Desks {
			courtTop = math.Min(courtTop, d.Y)
			if d.Contains(ctr) {
				cell.Kind, cell.Side, cell.Desk = KindDesk, o.Side, i
			}
		}
	}
	switch {
	case cell.Kind == KindDesk:
	case l.HUD.Contains(ctr) || l.Roster.Contains(ctr):
		cell.Kind = KindPanel
	case l.Gaps[0].Contains(ctr) || l.Gaps[1].Contains(ctr):
		cell.Kind = KindGap
	case l.Inner.Contains(ctr):
		cell.Kind = KindInner
	case ctr.Y > l.HUD.Bottom() && ctr.Y < courtTop:
		cell.Kind = KindWall
	}
	return cell
}

// irect rounds a sim rectangle to pixels.
func irect(r sim.Rect) image.Rectangle {
	return image.Rect(int(math.Round(r.X)), int(math.Round(r.Y)), int(math.Round(r.Right())), int(math.Round(r.Bottom())))
}
