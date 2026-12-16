package world

import (
	"fmt"
	"math"
)

// Check runs the world's self-tests (architecture 3.7, layer 1): symmetry,
// MinionLane inside Walk, the masks against map.md's 16 px grid, every
// footprint on closed ground, the landmarks, every spawn point free,
// reachability, the shortest paths of map.md section 8 and the minion
// corridors. cmd/mapcheck runs it too, so a map edit can be checked without
// the test suite. An empty result means the map keeps the hard rule.
func (w *World) Check() []error {
	var errs []error
	for _, c := range []func() []error{
		w.checkSymmetry, w.checkTwins, w.checkGrid16, w.checkBuildings,
		w.checkLots, w.checkKerbs, w.checkProps, w.checkLandmarks, w.checkSpawns,
		w.checkReach, w.checkPaths, w.checkCorridors,
	} {
		errs = append(errs, c()...)
	}
	return errs
}

// maxErrs caps how many errors one check reports, so a broken map prints
// the first few problems instead of thousands.
const maxErrs = 8

type errList struct{ errs []error }

func (e *errList) add(format string, a ...any) {
	if len(e.errs) < maxErrs {
		e.errs = append(e.errs, fmt.Errorf(format, a...))
	}
}

// checkSymmetry: both masks (and the shapes-only ground) are exactly
// point-symmetric, and MinionLane is a part of Walk.
func (w *World) checkSymmetry() []error {
	var e errList
	names := []string{"Walk", "MinionLane"}
	for l := range w.Masks {
		m := &w.Masks[l]
		for j := range MaskH {
			for i := range MaskW {
				if m.Open(i, j) != m.Open(MaskW-1-i, MaskH-1-j) {
					e.add("mask %s: cell (%d,%d) at (%d,%d) px is not symmetric", names[l], i, j, i*MaskCell, j*MaskCell)
				}
				if l == int(LayerMinionLane) && m.Open(i, j) && !w.Masks[LayerWalk].Open(i, j) {
					e.add("mask MinionLane: cell (%d,%d) is open but closed in Walk", i, j)
				}
			}
		}
	}
	return e.errs
}

// checkTwins: every shape, building, camp, respawn, wave slot and lane has
// its mirror twin.
func (w *World) checkTwins() []error {
	var e errList
	for i := range w.Shapes {
		t := w.Shapes[i].Twin
		if t < 0 || t >= len(w.Shapes) || !sameGeometry(w.Shapes[t], w.Shapes[i].mirrorOf("", 0)) {
			e.add("shape %d %s has no mirror twin", i, w.Shapes[i].Name)
		}
	}
	for i := range NBuildings {
		b, r := w.Buildings[i], w.Buildings[i+NBuildings]
		if r.Box != b.Box.Mirror() || r.Tier != b.Tier || r.Lane != twinLane(b.Lane) || r.Team == b.Team ||
			r.Face != mirrorFace(b.Face) || r.Range != b.Range {
			e.add("buildings %s and %s are not twins", b.Name, r.Name)
		}
	}
	for k := 0; k < len(w.Camps); k += 2 {
		b, r := w.Camps[k], w.Camps[k+1]
		if r.Home != b.Home.Mirror() || r.Kind != b.Kind || len(r.Area) != len(b.Area) {
			e.add("camps %d and %d are not twins", k, k+1)
			continue
		}
		for i := range b.Spots {
			if i >= len(r.Spots) || r.Spots[i] != b.Spots[i].Mirror() {
				e.add("camps %d and %d: spot %d is not a twin", k, k+1, i)
			}
		}
		for a := range b.Area {
			if b.Area[a] < 0 || r.Area[a] != w.Shapes[b.Area[a]].Twin {
				e.add("camp %d: area shape %d has no twin in camp %d", k, b.Area[a], k+1)
			}
		}
	}
	if w.Respawn[1] != w.Respawn[0].Mirror() {
		e.add("the respawns %v and %v are not twins", w.Respawn[0], w.Respawn[1])
	}
	for l := range 3 {
		for s := range 3 {
			if w.WaveSlots[TeamRed][twinLane(int8(l))][s] != w.WaveSlots[TeamBlue][l][s].Mirror() {
				e.add("wave slot lane %d slot %d is not symmetric", l, s)
			}
			if w.ClearSlots[TeamRed][twinLane(int8(l))][s] != w.ClearSlots[TeamBlue][l][s].Mirror() {
				e.add("clear spot lane %d slot %d is not symmetric", l, s)
			}
		}
	}
	e.errs = append(e.errs, w.checkLaneTwins()...)
	return e.errs
}

// checkLaneTwins: 下路 is 上路 mirrored and read backwards, 中路 is its own
// twin, and the lengths are map.md's (3296 / 2959 / 3296).
func (w *World) checkLaneTwins() []error {
	var e errList
	for l, twin := range []int{2, 1, 0} {
		a, b := w.Lanes[l].Points, w.Lanes[twin].Points
		if len(a) != len(b) {
			e.add("lane %d and lane %d differ in length", l, twin)
			continue
		}
		for k := range a {
			if a[k] != b[len(b)-1-k].Mirror() {
				e.add("lane %d point %d is not the twin of lane %d's", l, k, twin)
				break
			}
		}
	}
	for l, want := range []float64{3296, 2959, 3296} {
		if math.Abs(w.Lanes[l].Len-want) > 1 {
			e.add("lane %d is %.1f px long, want %.0f", l, w.Lanes[l].Len, want)
		}
	}
	return e.errs
}

// checkGrid16: wherever no band, circle or building is within reach, the
// 4 px cells equal map.md's 16 px centre-sampled walk grid (architecture
// 3.2), so the conservative mask is the same map as the one map.md checked.
func (w *World) checkGrid16() []error {
	var e errList
	var curved []*Shape
	for i := range w.Shapes {
		if s := &w.Shapes[i]; s.Kind.IsBand() || s.Kind.IsCircle() {
			curved = append(curved, s)
		}
	}
	for J := range WorldH / 16 {
		for I := range WorldW / 16 {
			sq := pxBox(int32(I*16-4), int32(J*16-4), int32(I*16+20), int32(J*16+20))
			if w.nearCurve(curved, sq) || w.nearBuilding(sq) {
				continue
			}
			want := w.grid16(I, J)
			for j := J * 4; j < J*4+4; j++ {
				for i := I * 4; i < I*4+4; i++ {
					if w.ground.Open(i, j) != want {
						e.add("cell (%d,%d) differs from map.md's 16 px grid cell (%d,%d)", i, j, I, J)
					}
				}
			}
		}
	}
	return e.errs
}

// grid16 is map.md's rule: a 16 px cell is walkable if its centre is in
// the playable area and in a shape.
func (w *World) grid16(I, J int) bool {
	c := pxPt(int32(I*16+8), int32(J*16+8))
	if c.X < Border*Sub || c.Y < Border*Sub || c.X >= (WorldW-Border)*Sub || c.Y >= (WorldH-Border)*Sub {
		return false
	}
	for i := range w.Shapes {
		if w.Shapes[i].Contains(c) {
			return true
		}
	}
	return false
}

func (w *World) nearCurve(curved []*Shape, sq Box) bool {
	p := boxPoly(sq)
	for _, s := range curved {
		if s.Kind.IsCircle() {
			cx, cy := s.C.PxF()
			if p.minDist(fvec{cx, cy}) <= float64(s.R)/Sub {
				return true
			}
			continue
		}
		ax, ay := s.A.PxF()
		bx, by := s.B.PxF()
		if segPolyDist(fvec{ax, ay}, fvec{bx, by}, p) <= float64(s.HalfW)/Sub {
			return true
		}
	}
	return false
}

func (w *World) nearBuilding(sq Box) bool {
	for i := range w.Buildings {
		if overlaps(sq, w.Buildings[i].Box) {
			return true
		}
	}
	return false
}

// segPolyDist is the distance from segment ab to a convex polygon.
func segPolyDist(a, b fvec, p fpoly) float64 {
	if p.inside(a) || p.inside(b) {
		return 0
	}
	best := math.Inf(1)
	for k := range p.v {
		c, d := p.v[k], p.v[(k+1)%len(p.v)]
		if segsCross(a, b, c, d) {
			return 0
		}
		best = min(best, segDistF(a, c, d), segDistF(b, c, d), segDistF(c, a, b), segDistF(d, a, b))
	}
	return best
}

func segsCross(a, b, c, d fvec) bool {
	cr := func(o, p, q fvec) float64 { return (p.x-o.x)*(q.y-o.y) - (p.y-o.y)*(q.x-o.x) }
	d1, d2 := cr(c, d, a), cr(c, d, b)
	d3, d4 := cr(a, b, c), cr(a, b, d)
	return (d1 > 0) != (d2 > 0) && (d3 > 0) != (d4 > 0)
}
