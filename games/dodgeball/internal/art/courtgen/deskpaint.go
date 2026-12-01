package courtgen

import (
	"image/color"
)

// paintDesk paints one desk in 3/4 view from its autotile t. Light comes
// from the top-left: open north and west sides get a highlight, open east
// sides a dark rim, and an open south side shows the desk's front face.
// Sides joined to another desk get a seam instead of an outline, so a run
// of desks reads as one counter made of separate desks.
func (c *canvas) paintDesk(d Desk, t Tile, n Nb) {
	r := d.Rect
	w, h := r.Dx(), r.Dy()
	top := h
	if t.Face {
		top = h - faceH
	}
	vertical := d.Seat == SeatW || d.Seat == SeatE
	seamN, seamW := n&NbN != 0, n&NbW != 0
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if cutCorner(t, x, y, w, h) {
				continue
			}
			gx, gy := r.Min.X+x, r.Min.Y+y
			var col color.RGBA
			if y >= top {
				col = deskFace(t, x, y-top, w, seamW, d.Corner)
			} else {
				col = deskTop(t, x, y, w, top, gx, gy, vertical, seamN, seamW)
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

// onCornerDiagonal is the outline pixel that closes a rounded corner, or
// the dark notch of an inner (concave) corner.
func onCornerDiagonal(t Tile, x, y, w, h int) bool {
	rx, by := w-1-x, h-1-y
	return (t.RoundNW && x+y == 2) || (t.RoundNE && rx+y == 2) ||
		(t.RoundSW && x+by == 2) || (t.RoundSE && rx+by == 2) ||
		(t.InnerNW && x == 0 && y == 0) || (t.InnerNE && rx == 0 && y == 0) ||
		(t.InnerSW && x == 0 && by == 0) || (t.InnerSE && rx == 0 && by == 0)
}

func deskTop(t Tile, x, y, w, top, gx, gy int, vertical, seamN, seamW bool) color.RGBA {
	switch {
	case t.EdgeN && y == 0, t.EdgeW && x == 0, t.EdgeE && x == w-1:
		return Wood.Edge
	case seamN && y == 0, seamW && x == 0:
		return Wood.Dark
	case t.EdgeN && y <= 2, t.EdgeW && x <= 1, seamN && y == 1, seamW && x == 1:
		return Wood.Light
	case t.EdgeE && x == w-2, t.Face && y == top-1:
		return Wood.Dark
	}
	return woodGrain(gx, gy, vertical)
}

// woodGrain is long, broken streaks along the desk.
func woodGrain(gx, gy int, vertical bool) color.RGBA {
	along, across := gx, gy
	if vertical {
		along, across = gy, gx
	}
	switch {
	case across%7 == 3 && noise(along>>3, across, 3) < 0.55:
		return Wood.Dark
	case across%7 == 5 && noise(along>>2, across, 4) < 0.3:
		return Wood.Light
	}
	return Wood.Mid
}

func deskFace(t Tile, x, fy, w int, seamW, corner bool) color.RGBA {
	switch {
	case fy == faceH-1, t.EdgeW && x == 0, t.EdgeE && x == w-1, seamW && x == 0:
		return WoodFace.Edge
	case fy == 0:
		return WoodFace.Light
	case fy == faceH-2:
		return WoodFace.Dark
	case !corner && fy == 2 && abs(x-w/2) <= 3:
		return WoodFace.Dark // drawer handle
	case !corner && fy == 3 && abs(x-w/2) <= 3:
		return WoodFace.Light
	}
	return WoodFace.Mid
}
