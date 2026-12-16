package world

import "math"

// checkBuildings: 14 buildings, edges on whole 4 px cells, every box closed
// in both masks, and every lane building standing on block ground, so it
// changes no walkable cell (map.md section 4). Obstacles are closed too.
func (w *World) checkBuildings() []error {
	var e errList
	for i := range w.Buildings {
		b := &w.Buildings[i]
		if int(b.ID) != i {
			e.add("building %d has ID %d", i, b.ID)
		}
		for _, v := range []int32{b.Box.X0, b.Box.Y0, b.Box.X1, b.Box.Y1} {
			if v%cellSub != 0 {
				e.add("building %s: box edge %v is not on a 4 px cell edge", b.Name, float64(v)/Sub)
			}
		}
		for l := range w.Masks {
			if touchesOpen(&w.Masks[l], b.Box) {
				e.add("building %s: an open cell of layer %d lies under its box", b.Name, l)
			}
		}
		if b.Tier != TierHQ && touchesOpen(&w.ground, b.Box) {
			e.add("building %s stands on walkable ground: it must stand on a block beside its lane", b.Name)
		}
	}
	for i := range w.Obstacles {
		o := &w.Obstacles[i]
		for l := range w.Masks {
			if !o.Circle && touchesOpen(&w.Masks[l], o.Box) || o.Circle && w.Masks[l].Open(cellOf(o.C)) {
				e.add("obstacle %s: an open cell lies under it", o.Name)
			}
		}
	}
	return e.errs
}

// checkLots: every lot is convex, wound as documented, wholly on closed
// cells, clear of every building box and of every other lot.
func (w *World) checkLots() []error {
	var e errList
	polys := make([]fpoly, len(w.Lots))
	for i := range w.Lots {
		l := &w.Lots[i]
		polys[i] = polyOf(l.Poly)
		if int(l.ID) != i || len(l.Poly) < 3 || len(l.Edges) != len(l.Poly) {
			e.add("lot %d is malformed (ID %d, %d corners, %d edges)", i, l.ID, len(l.Poly), len(l.Edges))
			continue
		}
		if !convexCCW(l.Poly) {
			e.add("lot %d is not convex and counter-clockwise", i)
		}
		if c, ok := w.lotOnOpen(polys[i], l.Bounds); ok {
			e.add("lot %d overlaps open cell (%d,%d): something would be built on walkable ground", i, c[0], c[1])
		}
		for b := range w.Buildings {
			if overlapArea(polys[i], boxPoly(w.Buildings[b].Box)) > 0.01 {
				e.add("lot %d overlaps building %s", i, w.Buildings[b].Name)
			}
		}
	}
	for i := range w.Lots {
		for j := i + 1; j < len(w.Lots); j++ {
			if overlaps(grow1(w.Lots[i].Bounds), w.Lots[j].Bounds) && overlapArea(polys[i], polys[j]) > 0.5 {
				e.add("lots %d and %d overlap", i, j)
			}
		}
	}
	return e.errs
}

// cellOf is the cell holding p.
func cellOf(p Pt) (int, int) { return floorDiv(p.X, cellSub), floorDiv(p.Y, cellSub) }

func grow1(b Box) Box { return Box{b.X0 - 1, b.Y0 - 1, b.X1 + 1, b.Y1 + 1} }

// lotOnOpen is the first open Walk cell the polygon overlaps with positive
// area, if any.
func (w *World) lotOnOpen(p fpoly, bounds Box) ([2]int, bool) {
	i0, j0, i1, j1 := CellsOf(bounds)
	for j := max(j0, 0); j < min(j1, MaskH); j++ {
		for i := max(i0, 0); i < min(i1, MaskW); i++ {
			if w.Masks[LayerWalk].Open(i, j) && overlapArea(boxPoly(CellBox(i, j)), p) > 1e-6 {
				return [2]int{i, j}, true
			}
		}
	}
	return [2]int{}, false
}

// convexCCW is whether the polygon is strictly convex and counter-clockwise
// as seen on the map (y down): every turn has a negative cross product.
func convexCCW(pts []Pt) bool {
	n := len(pts)
	for k := range n {
		a, b, c := pts[k], pts[(k+1)%n], pts[(k+2)%n]
		cr := int64(b.X-a.X)*int64(c.Y-b.Y) - int64(b.Y-a.Y)*int64(c.X-b.X)
		if cr > 0 {
			return false
		}
	}
	return true
}

// checkProps: each prop obeys its class (architecture 3.5). A solid prop's
// whole foot is on closed cells and off every building; an overhead lists
// its posts, which are solid props; version 1 has no PropObstacle.
func (w *World) checkProps() []error {
	var e errList
	for i := range w.Props {
		p := &w.Props[i]
		if int(p.ID) != i {
			e.add("prop %d has ID %d", i, p.ID)
		}
		for _, msg := range w.propFaults(p) {
			e.add("prop %d (kind %d at %v px): %s", i, p.Kind, ptPx(p.At), msg)
		}
	}
	return e.errs
}

// propFaults is what is wrong with one prop under its class rule.
func (w *World) propFaults(p *Prop) []string {
	var out []string
	if p.Foot.X1 <= p.Foot.X0 || p.Foot.Y1 <= p.Foot.Y0 {
		out = append(out, "empty foot")
	}
	switch p.Class {
	case PropOnSolid:
		if touchesOpen(&w.Masks[LayerWalk], p.Foot) {
			out = append(out, "a solid prop on an open cell")
		}
		if w.nearBuilding(p.Foot) {
			out = append(out, "a solid prop inside a building box")
		}
	case PropOverhead:
		if len(p.Posts) == 0 {
			out = append(out, "an overhead with no posts listed")
		}
		for _, id := range p.Posts {
			if int(id) >= len(w.Props) || w.Props[id].Class != PropOnSolid {
				out = append(out, "an overhead post that is not a solid prop")
			}
		}
	case PropFlat:
	case PropObstacle:
		out = append(out, "version 1 has no PropObstacle")
		if p.Obstacle < 0 || int(p.Obstacle) >= len(w.Obstacles) {
			out = append(out, "a PropObstacle naming no obstacle")
		}
	default:
		out = append(out, "unknown class")
	}
	return out
}

func ptPx(p Pt) [2]float64 {
	x, y := p.PxF()
	return [2]float64{x, y}
}

// checkLandmarks (TestLandmarksAreOnlyProps): every landmark has a solid
// prop, every prop of it obeys its class rule, and its lot is within
// LandmarkReach of its anchor.
func (w *World) checkLandmarks() []error {
	var e errList
	for _, lm := range w.Landmarks {
		solid := 0
		for _, id := range lm.Props {
			if int(id) >= len(w.Props) {
				e.add("landmark %s: prop %d does not exist", lm.Name, id)
				continue
			}
			p := &w.Props[id]
			if p.Class == PropOnSolid {
				solid++
			}
			for _, msg := range w.propFaults(p) {
				e.add("landmark %s: prop %d: %s", lm.Name, id, msg)
			}
		}
		if solid == 0 {
			e.add("landmark %s has no solid prop: it would not be seen", lm.Name)
		}
		if int(lm.Lot) >= len(w.Lots) {
			e.add("landmark %s: lot %d does not exist", lm.Name, lm.Lot)
			continue
		}
		x, y := lm.At.PxF()
		if d := polyOf(w.Lots[lm.Lot].Poly).minDist(fvec{x, y}); d > LandmarkReach {
			e.add("landmark %s: its lot is %.0f px from the anchor, more than %d", lm.Name, d, LandmarkReach)
		}
	}
	return e.errs
}

// checkSpawns: every place the rules put a body is free for that body's
// foot on its layer: both respawns, the 18 wave slots, every camp home for
// each member, every named-area anchor (and the anchor names its own area)
// and the 董事長立牌's spot DecoyReach px from each respawn in 16 directions.
func (w *World) checkSpawns() []error {
	var e errList
	hero := FootOf(KindHero)
	walk := &w.Masks[LayerWalk]
	for t, p := range w.Respawn {
		if !walk.FreeBox(hero.Box(p)) {
			e.add("respawn %d at %v px is not free", t, ptPx(p))
		}
		for k := range 16 {
			a := float64(k) * math.Pi / 8
			x, y := p.PxF()
			q := PX(x+DecoyReach*math.Cos(a), y+DecoyReach*math.Sin(a))
			if !walk.FreeBox(FootOf(KindDecoy).Box(q)) {
				e.add("respawn %d: the decoy spot %v px is not free", t, ptPx(q))
			}
		}
	}
	for t := range 2 {
		for l := range 3 {
			for s, p := range w.WaveSlots[t][l] {
				k := KindDispatch
				if s == SlotTemp {
					k = KindTemp
				}
				if !w.Masks[LayerMinionLane].FreeBox(FootOf(k).Box(p)) {
					e.add("wave slot team %d lane %d slot %d at %v px is not free", t, l, s, ptPx(p))
				}
				if w.inBuilding(FootOf(k).Box(p)) {
					e.add("wave slot team %d lane %d slot %d at %v px touches a building box", t, l, s, ptPx(p))
				}
				if q := w.ClearSlots[t][l][s]; !w.Masks[LayerMinionLane].FreeBox(FootOf(k).Box(q)) {
					e.add("clear spot team %d lane %d slot %d at %v px is not free", t, l, s, ptPx(q))
				}
			}
		}
	}
	for c := range w.Camps {
		for _, k := range w.Camps[c].Members {
			if !walk.FreeBox(FootOf(k).Box(w.Camps[c].Home)) {
				e.add("camp %d home %v px is not free for kind %d", c, ptPx(w.Camps[c].Home), k)
			}
		}
		e.errs = append(e.errs, w.checkCampSpots(c)...)
	}
	for i := range w.Areas {
		a := &w.Areas[i]
		if !walk.FreeBox(hero.Box(a.Anchor)) {
			e.add("area %s: anchor %v px is not free", a.Name, ptPx(a.Anchor))
		}
		if _, name := w.AreaAt(a.Anchor); name != a.Name {
			e.add("area %d %s: its anchor is named %q", i, a.Name, name)
		}
	}
	return e.errs
}

// checkKerbs: every closed cell beside an open one is under a building or
// within kerbPx of a lot, so wherever a unit stops something solid is drawn
// (architecture 3.5: nothing blocked looks walkable).
func (w *World) checkKerbs() []error {
	var e errList
	m := &w.Masks[LayerWalk]
	polys := make([]fpoly, len(w.Lots))
	for i := range w.Lots {
		polys[i] = polyOf(w.Lots[i].Poly)
	}
	for j := range MaskH {
		for i := range MaskW {
			if m.Open(i, j) || !(m.Open(i+1, j) || m.Open(i-1, j) || m.Open(i, j+1) || m.Open(i, j-1)) {
				continue
			}
			cb := CellBox(i, j)
			if w.nearBuilding(cb) || w.cellNearLot(polys, cb) {
				continue
			}
			e.add("kerb cell (%d,%d) at %v px has no lot within %d px: it would block with nothing drawn", i, j, ptPx(Pt{cb.X0, cb.Y0}), kerbPx)
		}
	}
	return e.errs
}

// kerbPx is how far a kerb cell may be from the lot drawn behind it.
const kerbPx = 5

func (w *World) cellNearLot(polys []fpoly, cb Box) bool {
	near := Box{cb.X0 - kerbPx*Sub, cb.Y0 - kerbPx*Sub, cb.X1 + kerbPx*Sub, cb.Y1 + kerbPx*Sub}
	c := boxPoly(cb)
	for k := range w.Lots {
		if overlaps(near, grow1(w.Lots[k].Bounds)) && (overlapArea(polys[k], c) > 0 || polysNear(polys[k], c, kerbPx)) {
			return true
		}
	}
	return false
}

// checkCampSpots: camp c has a spot per member, the first at home; each
// is free for its member's foot; and no two members' feet overlap where
// one of them is solid (a copier, whiteboard or clock), so a camp never
// appears with a creature inside another's box.
func (w *World) checkCampSpots(c int) []error {
	var e errList
	cp := &w.Camps[c]
	if len(cp.Spots) != len(cp.Members) || len(cp.Spots) == 0 {
		e.add("camp %d has %d spots for %d members", c, len(cp.Spots), len(cp.Members))
		return e.errs
	}
	for i, k := range cp.Members {
		b := FootOf(k).Box(cp.Spots[i])
		if !w.Masks[LayerWalk].FreeBox(b) {
			e.add("camp %d spot %d at %v px is not free for kind %d", c, i, ptPx(cp.Spots[i]), k)
		}
		for j := range i {
			o := FootOf(cp.Members[j]).Box(cp.Spots[j])
			if (FixedKind(k) || FixedKind(cp.Members[j])) && b.X0 < o.X1 && o.X0 < b.X1 && b.Y0 < o.Y1 && o.Y0 < b.Y1 {
				e.add("camp %d: members %d and %d overlap a solid foot", c, j, i)
			}
		}
	}
	return e.errs
}

// inBuilding is whether box b overlaps any building's box: a wave's door
// spot stands outside its 總公司 even where a mask cell would allow it.
func (w *World) inBuilding(b Box) bool {
	for i := range w.Buildings {
		if overlaps(b, w.Buildings[i].Box) {
			return true
		}
	}
	return false
}
