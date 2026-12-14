package world

import (
	"fmt"
	"math"
)

// PathRow is one line of map.md section 8's travel table: the shortest
// walk of a 社畜 from the blue respawn, as map.md gives it and as measured
// on the Walk mask. Got is measured as map.md measured it, with 8-way grid
// steps (octile lengths); True is the same walk with 16 directions, close
// to the real shortest length, which is up to about 5% shorter.
type PathRow struct {
	Name string
	Want float64 // px, map.md section 8
	Got  float64 // px, 8-way steps, compared with Want
	True float64 // px, 16-way steps
}

// pathTarget is where a row of the table ends: within r px of point at,
// or (when box is not empty) where the foot first touches box.
type pathTarget struct {
	name string
	want float64
	at   Pt
	box  Box
}

// pathTargets is map.md section 8's table. Its figures fit these ends (to
// within 2%): camp homes, the lane point beside each 營業所 (its d), the
// meeting points, and the first touch of the enemy 總公司's box.
func (w *World) pathTargets() []pathTarget {
	lanePt := func(l int, d float64) Pt { p, _ := w.Lanes[l].At(d); return p }
	return []pathTarget{
		{"大會議室 (own meeting camp)", 538, w.Camps[4].Home, Box{}},
		{"own 營業所 中路", 839, lanePt(1, 1079), Box{}},
		{"own 營業所 上路", 878, lanePt(0, 960), Box{}},
		{"own 營業所 下路", 933, lanePt(2, 1000), Box{}},
		{"通宵影印室 (own copier)", 895, w.Camps[0].Home, Box{}},
		{"慣老闆茶水間 (own mugs)", 1026, w.Camps[2].Home, Box{}},
		{"上路 meeting point (宵夜街 北口)", 1145, pxPt(736, 176), Box{}},
		{"中路 meeting point (宵夜圓環)", 1164, pxPt(1280, 720), Box{}},
		{"北 clock", 1219, w.Camps[7].Home, Box{}},
		{"南 clock", 1324, w.Camps[6].Home, Box{}},
		{"下路 meeting point (宵夜街 南口)", 1589, pxPt(1824, 1264), Box{}},
		{"enemy 總公司", 2371, Pt{}, w.Buildings[HQ(TeamRed)].Box},
	}
}

// Paths measures the table from the blue respawn. Red's are the same by
// symmetry.
func (w *World) Paths() []PathRow { return w.paths(true) }

// paths measures the table; the 16-way walk (True) only when asked, since
// Check needs only the 8-way one.
func (w *World) paths(true16 bool) []PathRow {
	g := newLattice(&w.Masks[LayerWalk], FootOf(KindHero))
	start := latNode(w.Respawn[TeamBlue])
	d8, d16 := g.dist(start, steps8), []float64(nil)
	if true16 {
		d16 = g.dist(start, steps16)
	}
	hw := float64(FootOf(KindHero).HW) / Sub
	var out []PathRow
	for _, t := range w.pathTargets() {
		row := PathRow{Name: t.name, Want: t.want, Got: math.Inf(1), True: math.Inf(1)}
		for n, ok := range g.free {
			if !ok {
				continue
			}
			p := latPt(n%latW, n/latW)
			end := DistPx(p, t.at) <= MaskCell
			if t.box.X1 > t.box.X0 {
				end = DistToBoxPx(p, t.box) <= hw+MaskCell
			}
			if end {
				row.Got = min(row.Got, d8[n])
				if d16 != nil {
					row.True = min(row.True, d16[n])
				}
			}
		}
		out = append(out, row)
	}
	return out
}

// checkPaths: every measured path is within PathTolerance of map.md's.
func (w *World) checkPaths() []error {
	var errs []error
	for _, r := range w.paths(false) {
		if math.IsInf(r.Got, 1) || math.Abs(r.Got-r.Want) > PathTolerance*r.Want {
			errs = append(errs, fmt.Errorf("path to %s is %.0f px, map.md says %.0f (more than %.0f%% off)",
				r.Name, r.Got, r.Want, PathTolerance*100))
		}
	}
	return errs
}
