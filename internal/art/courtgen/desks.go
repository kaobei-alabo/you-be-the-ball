package courtgen

import (
	"image"
	"image/color"
	"math"

	"you-be-the-ball-cpn/internal/sim"
)

const (
	faceH    = 4        // rows of front face below a desk run's south edge
	deskUnit = 2 * tile // one desk = two tiles; seams between desks
)

// unitKey identifies which physical desk a desk cell belongs to.
type unitKey struct {
	side       sim.Side
	desk, unit int
}

func deskUnitOf(l sim.Layout, cell Cell) unitKey {
	if cell.Kind != KindDesk {
		return unitKey{desk: -1}
	}
	d := l.Out[cell.Side].Desks[cell.Desk]
	cx, cy := float64(cell.Rect.Min.X+cell.Rect.Max.X)/2, float64(cell.Rect.Min.Y+cell.Rect.Max.Y)/2
	var dist float64
	switch {
	case cell.Desk == 1: // end-line strip runs vertically
		dist = cy - d.Y
	case cell.Side == sim.SideLeft:
		dist = cx - d.X // counted from the outer end of the strip
	default:
		dist = d.Right() - cx
	}
	return unitKey{cell.Side, cell.Desk, int(math.Floor(dist / deskUnit))}
}

// paintDesks draws every desk cell with autotiled edges, then their props.
func (c *canvas) paintDesks(l sim.Layout, g Grid) {
	for r := 0; r < g.Rows; r++ {
		for col := 0; col < g.Cols; col++ {
			cell, _ := g.At(col, r)
			if cell.Kind != KindDesk {
				continue
			}
			key := deskUnitOf(l, cell)
			n, _ := g.At(col, r-1)
			w, _ := g.At(col-1, r)
			seamN := n.Kind == KindDesk && deskUnitOf(l, n) != key
			seamW := w.Kind == KindDesk && deskUnitOf(l, w) != key
			t := Autotile(g.Neighbours(col, r, KindDesk))
			c.paintDeskCell(cell.Rect, t, cell.Desk == 1, seamN, seamW)
		}
	}
	c.paintShadows()
	for r := 0; r < g.Rows; r++ {
		for col := 0; col < g.Cols; col++ {
			cell, _ := g.At(col, r)
			if cell.Kind == KindDesk {
				c.paintDeskProps(l, cell, Autotile(g.Neighbours(col, r, KindDesk)))
			}
		}
	}
}

// paintDeskCell paints one cell of a desk run in 3/4 view. Light comes from
// the top-left: north and west edges get a highlight, south and east edges
// a dark rim; the run's south side shows the desk's front face.
func (c *canvas) paintDeskCell(r image.Rectangle, t Tile, vertical, seamN, seamW bool) {
	w, h := r.Dx(), r.Dy()
	top := h
	if t.Face {
		top = h - faceH
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if cutCorner(t, x, y, w, h) {
				continue
			}
			gx, gy := r.Min.X+x, r.Min.Y+y
			var col color.RGBA
			if y >= top {
				col = deskFace(t, x, y-top, w, gx, seamW)
			} else {
				col = deskTop(t, x, y, w, gx, gy, vertical, seamN, seamW)
			}
			if onCornerDiagonal(t, x, y, w, h) {
				col = Wood.Edge
			}
			c.set(gx, gy, col)
			c.markDesk(gx, gy)
		}
	}
}

// cutCorner reports whether (x, y) is cut away by a rounded outer corner.
func cutCorner(t Tile, x, y, w, h int) bool {
	rx, by := w-1-x, h-1-y
	return (t.RoundNW && x+y < 2) || (t.RoundNE && rx+y < 2) ||
		(t.RoundSW && x+by < 2) || (t.RoundSE && rx+by < 2)
}

// onCornerDiagonal is the outline pixel that closes a rounded corner.
func onCornerDiagonal(t Tile, x, y, w, h int) bool {
	rx, by := w-1-x, h-1-y
	return (t.RoundNW && x+y == 2) || (t.RoundNE && rx+y == 2) ||
		(t.RoundSW && x+by == 2) || (t.RoundSE && rx+by == 2) ||
		(t.InnerNW && x == 0 && y == 0) || (t.InnerNE && rx == 0 && y == 0) ||
		(t.InnerSW && x == 0 && by == 0) || (t.InnerSE && rx == 0 && by == 0)
}

func deskTop(t Tile, x, y, w, gx, gy int, vertical, seamN, seamW bool) color.RGBA {
	switch {
	case t.EdgeN && y == 0, t.EdgeW && x == 0, t.EdgeE && x == w-1,
		seamN && y == 0, seamW && x == 0:
		return Wood.Edge
	case t.EdgeN && y == 1, t.EdgeW && x == 1, seamN && y == 1, seamW && x == 1:
		return Wood.Light
	case t.EdgeE && x == w-2:
		return Wood.Dark
	}
	// Wood grain: streaks along the desk, broken by the hash.
	along, across := gx, gy
	if vertical {
		along, across = gy, gx
	}
	if across%5 == 3 && noise(along>>2, across, 3) < 0.7 {
		return Wood.Dark
	}
	if across%5 == 0 && noise(along>>1, across, 4) < 0.35 {
		return Wood.Light
	}
	return Wood.Mid
}

func deskFace(t Tile, x, fy, w, gx int, seamW bool) color.RGBA {
	switch {
	case fy == 0, fy == faceH-1, t.EdgeW && x == 0, t.EdgeE && x == w-1, seamW && x == 0:
		return WoodFace.Edge
	case fy == 1:
		return WoodFace.Light
	case gx%deskUnit == tile/2 || gx%deskUnit == tile/2+1:
		return WoodFace.Dark // drawer handle
	}
	return WoodFace.Mid
}

// paintShadows darkens the floor and carpet 2 px south and 1 px east of
// every desk pixel.
func (c *canvas) paintShadows() {
	b := c.img.Bounds()
	var marks []image.Point
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if c.isDesk(x, y) {
				continue
			}
			if c.isDesk(x, y-1) || c.isDesk(x, y-2) || c.isDesk(x-1, y) || c.isDesk(x-1, y-1) {
				marks = append(marks, image.Pt(x, y))
			}
		}
	}
	for _, p := range marks {
		c.set(p.X, p.Y, shade(c.at(p.X, p.Y), 0.7))
	}
}

// paintDeskProps puts monitors, mugs, papers and plants on one desk cell's
// top surface: the first tile of every desk gets a monitor and keyboard,
// the second a hash-picked mix of small things.
func (c *canvas) paintDeskProps(l sim.Layout, cell Cell, t Tile) {
	surf := surfaceOf(cell.Rect, t)
	key := deskUnitOf(l, cell)
	first := deskUnitOf(l, shiftCell(cell, l)) != key
	var items []placed
	if first {
		items = monitorSet(noise(cell.Rect.Min.X, cell.Rect.Min.Y, 5))
	} else {
		items = clutterSet(noise(cell.Rect.Min.X, cell.Rect.Min.Y, 6))
	}
	for _, it := range items {
		x := surf.Min.X + (surf.Dx()-it.spr.Bounds().Dx())/2 + it.dx
		y := surf.Max.Y - it.spr.Bounds().Dy() + it.dy
		c.blit(it.spr, x, y, true)
	}
}

// shiftCell returns a cell one tile back toward the outer end of its strip,
// so a cell knows whether it is the first tile of its desk.
func shiftCell(cell Cell, l sim.Layout) Cell {
	step := image.Pt(-tile, 0)
	switch {
	case cell.Desk == 1:
		step = image.Pt(0, -tile)
	case cell.Side == sim.SideRight:
		step = image.Pt(tile, 0)
	}
	moved := cell
	moved.Rect = cell.Rect.Add(step)
	moved = classify(l, moved.Rect)
	if moved.Kind == KindDesk && moved.Desk != cell.Desk {
		moved.Kind = KindFloor
	}
	return moved
}

// surfaceOf is the usable top surface of a desk cell (inside its rims and
// above its face).
func surfaceOf(r image.Rectangle, t Tile) image.Rectangle {
	s := r
	if t.Face {
		s.Max.Y -= faceH
	}
	if t.EdgeW {
		s.Min.X++
	}
	if t.EdgeE {
		s.Max.X--
	}
	return s
}
