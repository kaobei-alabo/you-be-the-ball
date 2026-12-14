package world

// raster fills both masks from the shapes (exact per shape, splitting a
// cell that straddles two shapes down to 1 px squares), then closes every
// cell any building box or obstacle touches (architecture 3.2). It also
// keeps the shapes-only Walk mask, so Check can tell that a lane building
// stands on block ground and changes no walkable cell.
func (w *World) raster() {
	walk := shapeRegions(w.Shapes)
	w.ground = rasterRegions(walk, nil)
	w.Masks[LayerWalk] = w.ground
	w.closeSolids(&w.Masks[LayerWalk])
	corr := corridorRegions(w)
	w.Masks[LayerMinionLane] = rasterRegions(corr, &w.Masks[LayerWalk])
	w.closeSolids(&w.Masks[LayerMinionLane])
}

// shapeRegions is the walkable shapes as exact regions.
func shapeRegions(ss []Shape) []region {
	rs := make([]region, len(ss))
	for i := range ss {
		rs[i] = shapeRegion(&ss[i])
	}
	return rs
}

// corridorRegions is the MinionLane ground before it meets Walk: every
// lane segment grown by LaneHalfW with square ends, the base plazas and
// 宵夜圓環.
func corridorRegions(w *World) []region {
	var rs []region
	for l := range w.Lanes {
		pts := w.Lanes[l].Points
		for k := 1; k < len(pts); k++ {
			a, b := pts[k-1], pts[k]
			rs = append(rs, segRegion(regSlab, int64(a.X/Sub), int64(a.Y/Sub), int64(b.X/Sub), int64(b.Y/Sub), LaneHalfW))
		}
	}
	for i := range w.Shapes {
		if k := w.Shapes[i].Kind; k == ShapePlaza || k == ShapeRoundabout {
			rs = append(rs, shapeRegion(&w.Shapes[i]))
		}
	}
	return rs
}

// rasterRegions is the mask whose open cells are the playable cells held
// by the union of rs (and open in within, when within is not nil).
func rasterRegions(rs []region, within *Mask) Mask {
	var m Mask
	near := make([]int, 0, len(rs))
	for j := Border / MaskCell; j < (WorldH-Border)/MaskCell; j++ {
		y0 := int64(j * MaskCell)
		for i := Border / MaskCell; i < (WorldW-Border)/MaskCell; i++ {
			if within != nil && !within.Open(i, j) {
				continue
			}
			x0 := int64(i * MaskCell)
			if regionsHoldSquare(rs, x0, y0, x0+MaskCell, y0+MaskCell, near) {
				m.set(i, j, true)
			}
		}
	}
	return m
}

// closeSolids closes every cell a building box or an obstacle touches at
// all.
func (w *World) closeSolids(m *Mask) {
	for i := range w.Buildings {
		closeBox(m, w.Buildings[i].Box)
	}
	for i := range w.Obstacles {
		o := &w.Obstacles[i]
		if !o.Circle {
			closeBox(m, o.Box)
			continue
		}
		closeDisc(m, o.C, o.R)
	}
}

func closeBox(m *Mask, b Box) {
	i0, j0, i1, j1 := CellsOf(b)
	for j := max(j0, 0); j < min(j1, MaskH); j++ {
		for i := max(i0, 0); i < min(i1, MaskW); i++ {
			m.set(i, j, false)
		}
	}
}

// closeDisc closes every cell whose square comes within r of c.
func closeDisc(m *Mask, c Pt, r int32) {
	i0, j0, i1, j1 := CellsOf(Box{c.X - r, c.Y - r, c.X + r, c.Y + r})
	for j := max(j0, 0); j < min(j1, MaskH); j++ {
		for i := max(i0, 0); i < min(i1, MaskW); i++ {
			cb := CellBox(i, j)
			dx := int64(max(cb.X0-c.X, 0, c.X-cb.X1))
			dy := int64(max(cb.Y0-c.Y, 0, c.Y-cb.Y1))
			if dx*dx+dy*dy < int64(r)*int64(r) {
				m.set(i, j, false)
			}
		}
	}
}
