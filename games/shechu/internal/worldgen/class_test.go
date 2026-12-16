package worldgen

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The class rules of architecture 3.5, layer 4 of the hard rule (3.7). Each
// check is a function returning its findings, so a test can also prove it
// catches a broken mesh.

const eps = 1e-3 // px: vertices exactly on a footprint's edge are inside

// checkSolidSources: every vertex of a Solid below ClearHeight lies inside
// its Source's footprint (a lot's polygon, a building box, a standing
// prop's foot), and a kerb (SrcGround) is checked by its cells below.
func checkSolidSources(w *world.World, ms []Mesh) []error {
	var errs []error
	for k := range ms {
		m := &ms[k]
		if m.Class != ClassSolid {
			continue
		}
		in, err := footprint(w, m.Src)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %v", m.Name, err))
			continue
		}
		for _, v := range m.Pos {
			if v.Y >= world.ClearHeight || in == nil {
				continue
			}
			if x, y := pxOf(v); !in(x, y) {
				errs = append(errs, fmt.Errorf("%s: vertex (%.2f, %.2f) px at %.2f units is outside its %v", m.Name, x, y, v.Y, m.Src))
				break
			}
		}
	}
	return errs
}

// footprint is the inside test of a Source, nil for a kerb (whose
// footprint is the closed cells, checked by checkSolidOffOpen).
func footprint(w *world.World, s Source) (func(x, y float64) bool, error) {
	box := func(b world.Box) func(x, y float64) bool {
		x0, y0, x1, y1 := footPx(b)
		return func(x, y float64) bool { return x >= x0-eps && x <= x1+eps && y >= y0-eps && y <= y1+eps }
	}
	switch s.Kind {
	case SrcLot:
		if int(s.Index) >= len(w.Lots) {
			return nil, fmt.Errorf("no lot %d", s.Index)
		}
		poly := make([]fv, len(w.Lots[s.Index].Poly))
		for k, p := range w.Lots[s.Index].Poly {
			poly[k] = fvOf(p)
		}
		return func(x, y float64) bool { return inConvex(poly, x, y, eps) }, nil
	case SrcBuilding:
		if int(s.Index) >= len(w.Buildings) {
			return nil, fmt.Errorf("no building %d", s.Index)
		}
		return box(w.Buildings[s.Index].Box), nil
	case SrcProp:
		if int(s.Index) >= len(w.Props) || w.Props[s.Index].Class != world.PropOnSolid {
			return nil, fmt.Errorf("prop %d is not a standing prop", s.Index)
		}
		return box(w.Props[s.Index].Foot), nil
	case SrcGround:
		return nil, nil
	}
	return nil, fmt.Errorf("a Solid may not have source %v", s)
}

// checkSolidOffOpen: no triangle of a Solid that reaches below ClearHeight
// has a ground outline that meets an open cell of either mask.
func checkSolidOffOpen(w *world.World, ms []Mesh) []error {
	var errs []error
	for k := range ms {
		m := &ms[k]
		if m.Class != ClassSolid {
			continue
		}
		for t := 0; t < len(m.Idx); t += 3 {
			tr, lo, _ := triPx(m, t)
			if lo >= world.ClearHeight {
				continue
			}
			for l, name := range []string{"Walk", "MinionLane"} {
				if c := openCellsMet(&w.Masks[l], tr); len(c) > 0 {
					errs = append(errs, fmt.Errorf("%s: a triangle stands on open %s cell %v", m.Name, name, c[0]))
					t = len(m.Idx)
					break
				}
			}
		}
	}
	return errs
}

// checkFlatAndHigh: Ground and Decal lie at most MaxDecalY up; Overhead is
// wholly at or above ClearHeight; Skirt is wholly outside the map.
func checkFlatAndHigh(ms []Mesh) []error {
	var errs []error
	for k := range ms {
		m := &ms[k]
		for _, v := range m.Pos {
			x, y := pxOf(v)
			bad := ""
			switch m.Class {
			case ClassGround, ClassDecal:
				if v.Y > MaxDecalY || v.Y < -MaxDecalY {
					bad = "is not flat"
				}
			case ClassOverhead:
				if v.Y < world.ClearHeight {
					bad = "hangs below ClearHeight"
				}
			case ClassSkirt:
				if x > eps && x < world.WorldW-eps && y > eps && y < world.WorldH-eps {
					bad = "is inside the map"
				}
			}
			if bad != "" {
				errs = append(errs, fmt.Errorf("%s (%v) %s at (%.1f, %.1f) px, %.3f units", m.Name, m.Class, bad, x, y, v.Y))
				break
			}
		}
	}
	return errs
}

func TestSolidMeshesStayInTheirSource(t *testing.T) {
	w, s := testScene(t)
	ms := everyMesh(s)
	for _, e := range append(checkSolidSources(w, ms), checkSolidOffOpen(w, ms)...) {
		t.Error(e)
	}
}

func TestClassRules(t *testing.T) {
	_, s := testScene(t)
	for _, e := range checkFlatAndHigh(everyMesh(s)) {
		t.Error(e)
	}
	for _, m := range everyMesh(s) {
		if m.Layer != layerOf(m.Class) {
			t.Errorf("%s: class %v in layer %v", m.Name, m.Class, m.Layer)
		}
		if m.Src.Kind == SrcProp && m.Class == ClassDecal && w0().Props[m.Src.Index].Class != world.PropFlat {
			t.Errorf("%s: a decal from a prop that is not flat", m.Name)
		}
	}
}

func w0() *world.World { return world.Get() }

// TestChecksCatchMistakes breaks meshes on purpose: each must be reported.
func TestChecksCatchMistakes(t *testing.T) {
	w, s := testScene(t)
	pick := func(kind SourceKind, cl Class) Mesh {
		for _, m := range everyMesh(s) {
			// A lot's first mesh is its slab, which fills the lot.
			if m.Src.Kind == kind && m.Class == cl && len(m.Pos) > 0 && (kind != SrcLot || strings.Contains(m.Name, "_slab")) {
				c := m
				c.Pos = append([]V3(nil), m.Pos...)
				return c
			}
		}
		t.Fatalf("no %v mesh", kind)
		return Mesh{}
	}
	move := func(m Mesh, dxPx, dyPx float32) Mesh {
		for k := range m.Pos {
			m.Pos[k].X += dxPx / world.PxPerUnit
			m.Pos[k].Z += dyPx / world.PxPerUnit
		}
		return m
	}
	onStreet := func(m Mesh) Mesh { // the blue respawn is open street
		r := w.Respawn[0]
		x, y := r.PxF()
		lo, hi := meshBounds(&m)
		cx, cy := pxOf(V3{X: (lo.X + hi.X) / 2, Z: (lo.Z + hi.Z) / 2})
		return move(m, float32(x-cx), float32(y-cy))
	}
	lower := func(m Mesh, y float32) Mesh {
		for k := range m.Pos {
			m.Pos[k].Y = min(m.Pos[k].Y, y)
		}
		return m
	}
	cases := []struct {
		name  string
		m     Mesh
		check func([]Mesh) []error
	}{
		{"lot moved onto the street", onStreet(pick(SrcLot, ClassSolid)), func(ms []Mesh) []error { return checkSolidOffOpen(w, ms) }},
		{"lot moved 6 px", move(pick(SrcLot, ClassSolid), 6, 0), func(ms []Mesh) []error { return checkSolidSources(w, ms) }},
		{"building moved 1 px", move(pick(SrcBuilding, ClassSolid), 0, 1), func(ms []Mesh) []error { return checkSolidSources(w, ms) }},
		{"kerb on the street", onStreet(pick(SrcGround, ClassSolid)), func(ms []Mesh) []error { return checkSolidOffOpen(w, ms) }},
		{"prop off its foot", move(pick(SrcProp, ClassSolid), 12, 12), func(ms []Mesh) []error { return checkSolidSources(w, ms) }},
		{"overhead too low", lower(pick(SrcProp, ClassOverhead), 2.3), checkFlatAndHigh},
		{"skirt inside the map", move(pick(SrcSkirt, ClassSkirt), 300, 300), checkFlatAndHigh},
	}
	for _, c := range cases {
		if errs := c.check([]Mesh{c.m}); len(errs) == 0 {
			t.Errorf("%s: not caught", c.name)
		}
	}
}

func TestWalkableLooksClear(t *testing.T) {
	w, s := testScene(t)
	keep := func(c Class) bool { return c != ClassGround && c != ClassDecal && c != ClassOverhead }
	m := &w.Masks[world.LayerWalk]
	hs := stateRasters(s, keep)
	for k := range 4 {
		h := hs[k]
		bad := 0
		for j := range world.MaskH {
			for i := range world.MaskW {
				if !m.Open(i, j) {
					continue
				}
				for _, p := range [4][2]float64{{0, 0}, {2, 0}, {0, 2}, {2, 2}} {
					if top := h.At(float64(i*4)+p[0]+1, float64(j*4)+p[1]+1); top >= 0.06 {
						if bad < 5 {
							t.Errorf("%s: open cell (%d, %d) is drawn %.2f units high", stateNames[k], i, j, top)
						}
						bad++
					}
				}
			}
		}
	}
}

func TestSolidLooksSolid(t *testing.T) {
	w, s := testScene(t)
	keep := func(c Class) bool { return c == ClassSolid }
	m := &w.Masks[world.LayerWalk]
	hs := stateRasters(s, keep)
	for k := range 4 {
		h := hs[k]
		bad := 0
		for j := range world.MaskH {
			for i := range world.MaskW {
				if m.Open(i, j) || !(m.Open(i+1, j) || m.Open(i-1, j) || m.Open(i, j+1) || m.Open(i, j-1)) {
					continue
				}
				if !tallNear(h, float64(i*4), float64(j*4), 5) {
					if bad < 5 {
						t.Errorf("%s: closed kerb cell (%d, %d) has nothing solid within 5 px", stateNames[k], i, j)
					}
					bad++
				}
			}
		}
		for b := range w.Buildings {
			if c := covered(h, w.Buildings[b].Box); c < 0.95 {
				t.Errorf("%s: building %d box only %.0f%% covered", stateNames[k], b, 100*c)
			}
		}
	}
}

// tallNear is whether a raster cell within r px of the 4 px cell at (x, y)
// is at least MinSolidTop high.
func tallNear(h HeightGrid, x, y, r float64) bool {
	for yy := math.Floor((y-r)/h.CellPx) * h.CellPx; yy < y+4+r; yy += h.CellPx {
		for xx := math.Floor((x-r)/h.CellPx) * h.CellPx; xx < x+4+r; xx += h.CellPx {
			if h.At(xx+h.CellPx/2, yy+h.CellPx/2) >= MinSolidTop {
				return true
			}
		}
	}
	return false
}

// covered is the share of b's raster cells at least MinSolidTop high.
func covered(h HeightGrid, b world.Box) float64 {
	x0, y0, x1, y1 := footPx(b)
	n, ok := 0, 0
	for y := y0; y < y1; y += h.CellPx {
		for x := x0; x < x1; x += h.CellPx {
			n++
			if h.At(x+h.CellPx/2, y+h.CellPx/2) >= MinSolidTop {
				ok++
			}
		}
	}
	return float64(ok) / float64(n)
}

// TestHeightRule: no lot block, kerb or skirt hides more than HideAllowPx of
// open ground north of it from the game camera.
func TestHeightRule(t *testing.T) {
	w, s := testScene(t)
	m := &w.Masks[world.LayerWalk]
	ob := openBottoms(m)
	bad := 0
	for k := range s.Meshes {
		ms := &s.Meshes[k]
		if ms.Class == ClassSkirt || ms.Class == ClassSolid && (ms.Src.Kind == SrcLot || ms.Src.Kind == SrcGround) {
			bad += heightRuleBreaks(t, ob, m, ms, lotRule, bad)
		}
	}
	// The game buildings too, in every state: one standing tall right on
	// a plaza's south side hid most of a 社畜 standing north of it. They
	// keep its form for buildings (bldRule).
	for i := range s.Buildings {
		b := &s.Buildings[i]
		for _, st := range [][]Mesh{b.Intact, b.Hurt, b.Low, b.Ruin} {
			for k := range st {
				bad += heightRuleBreaks(t, ob, m, &st[k], bldRule, bad)
			}
		}
	}
}

// heightRuleBreaks samples every triangle edge of ms at 1 px and counts
// the points higher than the rule allows (the first few reported).
func heightRuleBreaks(t *testing.T, ob [][]float64, m *world.Mask, ms *Mesh, r rule, before int) int {
	t.Helper()
	tan := math.Tan(r.pitchDeg * math.Pi / 180)
	bad := 0
	for tt := 0; tt < len(ms.Idx); tt += 3 {
		for e := range 3 {
			a, b := ms.Pos[ms.Idx[tt+e]], ms.Pos[ms.Idx[tt+(e+1)%3]]
			ax, ay := pxOf(a)
			bx, by := pxOf(b)
			n := int(math.Ceil(math.Hypot(bx-ax, by-ay))) + 1
			for q := 0; q <= n; q++ {
				f := float64(q) / float64(n)
				x, y, h := ax+(bx-ax)*f, ay+(by-ay)*f, float64(a.Y)+float64(b.Y-a.Y)*f
				if d := gapNorth(ob, m, x, y); h > tan*(d+r.hidePx)/world.PxPerUnit+1e-4 {
					if before+bad < 5 {
						t.Errorf("%s: %.2f units high at (%.1f, %.1f) px, %.1f px south of open ground", ms.Name, h, x, y, d)
					}
					bad++
				}
			}
		}
	}
	return bad
}

func TestCollapseStaysInItsBox(t *testing.T) {
	w, s := testScene(t)
	for team := range 2 {
		c := &s.Collapse[team]
		hq := world.HQ(world.Team(team))
		ms := s.Buildings[hq].Intact
		n := 0
		for _, m := range ms {
			n += len(m.Pos)
		}
		x0, y0, x1, y1 := footPx(w.Buildings[hq].Box)
		inBox := func(v V3) bool {
			x, y := pxOf(v)
			return x >= x0-eps && x <= x1+eps && y >= y0-eps && y <= y1+eps
		}
		var dst []V3
		for f := 0; float32(f)/30 <= c.Dur+0.5; f++ {
			dst = c.Sample(float32(f)/30, dst)
			if len(dst) != n {
				t.Fatalf("team %d: %d vertices, want %d", team, len(dst), n)
			}
			for _, v := range dst {
				if v.Y < world.ClearHeight && !inBox(v) {
					t.Fatalf("team %d at %.2f s: vertex %v below ClearHeight is outside the box", team, float32(f)/30, v)
				}
			}
			checkCrossings(t, ms, dst, inBox)
		}
		for _, v := range c.Sample(c.Dur, nil) {
			if v.Y > MaxDecalY {
				t.Fatalf("team %d: after the collapse a vertex is still %.3f units up", team, v.Y)
			}
		}
	}
}

// checkCrossings: where a triangle edge of the sampled tower passes down
// through ClearHeight, the crossing is inside the box too.
func checkCrossings(t *testing.T, ms []Mesh, pos []V3, inBox func(V3) bool) {
	t.Helper()
	base := 0
	for _, m := range ms {
		for q := 0; q < len(m.Idx); q += 3 {
			for e := range 3 {
				a, b := pos[base+int(m.Idx[q+e])], pos[base+int(m.Idx[q+(e+1)%3])]
				if (a.Y < world.ClearHeight) == (b.Y < world.ClearHeight) {
					continue
				}
				f := (world.ClearHeight - a.Y) / (b.Y - a.Y)
				p := V3{a.X + (b.X-a.X)*f, world.ClearHeight, a.Z + (b.Z-a.Z)*f}
				if !inBox(p) {
					t.Fatalf("an edge crosses ClearHeight outside the box at %v", p)
				}
			}
		}
		base += len(m.Pos)
	}
}

// TestKerbCellsAreSolid is stricter than TestSolidLooksSolid's 5 px: every
// closed cell beside open ground is itself under a top at least MinSolidTop
// high (a lot's slab, a kerb or a building), so the staircase the mask
// leaves along diagonal and round streets reads as kerb stone, not street.
func TestKerbCellsAreSolid(t *testing.T) {
	w, s := testScene(t)
	h := stateRasters(s, func(c Class) bool { return c == ClassSolid })[0]
	m := &w.Masks[world.LayerWalk]
	bad := 0
	for j := range world.MaskH {
		for i := range world.MaskW {
			if m.Open(i, j) || !(m.Open(i+1, j) || m.Open(i-1, j) || m.Open(i, j+1) || m.Open(i, j-1)) {
				continue
			}
			if !tallNear(h, float64(i*4), float64(j*4), 0) {
				if bad < 5 {
					t.Errorf("closed cell (%d, %d) beside open ground has nothing solid on it", i, j)
				}
				bad++
			}
		}
	}
}
