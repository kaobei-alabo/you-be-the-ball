package worldgen

import (
	"math"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

func TestTriMeetsOpenBox(t *testing.T) {
	sq := [4]float64{4, 4, 8, 8}
	cases := []struct {
		name string
		tri  [3]fv
		want bool
	}{
		{"inside", [3]fv{{5, 5}, {7, 5}, {6, 7}}, true},
		{"covers it", [3]fv{{0, 0}, {20, 0}, {0, 20}}, true},
		{"touches the west edge", [3]fv{{0, 0}, {4, 4}, {4, 8}}, false},
		{"a wall on the west edge", [3]fv{{4, 4}, {4, 8}, {4, 8}}, false},
		{"a wall through the middle", [3]fv{{6, 0}, {6, 12}, {6, 12}}, true},
		{"touches a corner only", [3]fv{{8, 8}, {12, 8}, {8, 12}}, false},
		{"diagonal edge just past the corner", [3]fv{{0, 8.01}, {8.01, 0}, {0, 0}}, true},
		{"diagonal edge just short of the corner", [3]fv{{0, 7.99}, {7.99, 0}, {0, 0}}, false},
		{"a point inside", [3]fv{{6, 6}, {6, 6}, {6, 6}}, true},
	}
	for _, c := range cases {
		if got := triMeetsOpenBox(c.tri, sq); got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}

func TestInset(t *testing.T) {
	sq := []fv{{0, 0}, {100, 0}, {100, 50}, {0, 50}}
	cases := []struct {
		name string
		d    func(int) float64
		area float64
	}{
		{"none", func(int) float64 { return 0 }, 5000},
		{"10 all round", func(int) float64 { return 10 }, 80 * 30},
		{"north edge only", func(k int) float64 { return map[int]float64{0: 20}[k] }, 100 * 30},
		{"too much", func(int) float64 { return 30 }, 0},
	}
	for _, c := range cases {
		p := inset(sq, c.d)
		got := 0.0
		if p != nil {
			got = area(p)
		}
		if math.Abs(got-c.area) > 1e-9 {
			t.Errorf("%s: area %.1f, want %.1f", c.name, got, c.area)
		}
		for _, v := range p {
			if !inConvex(sq, v.x, v.y, 1e-9) {
				t.Errorf("%s: corner %v left the polygon", c.name, v)
			}
		}
	}
}

func TestNorthGapAndHeightRule(t *testing.T) {
	w := world.Get()
	g := newNorthGap(&w.Masks[world.LayerWalk])
	// The blue 中區分公司 box (672,784)-(744,896) has 爆肝大道 H1 (y 896-1056)
	// south of it and the clearing 大會議室 (y 608-816) north-west of it.
	cases := []struct {
		name string
		i    int
		y    float64
		want float64
	}{
		{"a street cell's own south edge", 100, 1056, 0},
		{"just south of the top lane", 100, 260, 4},
		{"the north border", 100, 40, noOpen},
		{"off the map", -1, 500, noOpen},
	}
	for _, c := range cases {
		if got := g.at(c.i, c.y); math.Abs(got-c.want) > 1e-9 {
			t.Errorf("%s: gap %.2f, want %.2f", c.name, got, c.want)
		}
	}
	if h := allowedH(0); math.Abs(h-math.Tan(55*math.Pi/180)*HideAllowPx/32) > 1e-12 || h < KerbHeight {
		t.Errorf("allowedH(0) = %.3f; a kerb (%.2f) must fit", h, KerbHeight)
	}
	// A square block whose north face is 64 px south of open ground.
	sq := []fv{{400, 320}, {440, 320}, {440, 360}, {400, 360}}
	if got := g.polyAllowed(sq); got > allowedH(g.at(100, 320))+1e-9 && g.at(100, 320) < noOpen {
		t.Errorf("polyAllowed %.2f above the rule", got)
	}
}

func TestRasterAndMaxAlong(t *testing.T) {
	m := newMesh("test", ClassSolid, Source{SrcLot, 0})
	m.box(100, 100, 140, 120, 0, 2, rgb(0xffffff), rgb(0xffffff))
	h := Raster([]Mesh{*m}, func(c Class) bool { return c == ClassSolid }, 2)
	cases := []struct {
		x, y float64
		want float32
	}{{120, 110, 2}, {99, 110, 0}, {141, 110, 0}, {100.5, 100.5, 2}, {139.5, 119.5, 2}, {120, 121, 0}}
	for _, c := range cases {
		if got := h.At(c.x, c.y); got != c.want {
			t.Errorf("At(%.1f, %.1f) = %.2f, want %.2f", c.x, c.y, got, c.want)
		}
	}
	if got := h.MaxAlong(50, 110, 200, 110); got != 2 {
		t.Errorf("MaxAlong across the box = %.2f, want 2", got)
	}
	if got := h.MaxAlong(50, 50, 200, 50); got != 0 {
		t.Errorf("MaxAlong beside the box = %.2f, want 0", got)
	}
	if got := (HeightGrid{}).MaxAlong(0, 0, 10, 10); got != 0 {
		t.Errorf("an empty grid gives %.2f", got)
	}
}

func TestChunkOf(t *testing.T) {
	cases := []struct {
		x, z float32
		want int
	}{
		{-48, -30.5, 0},
		{-37.4, -30, 0},
		{-37.2, -30, 1},
		{47.9, 30.4, lotCols*lotRows - 1},
		{1000, 1000, lotCols*lotRows - 1},
		{0, 0, 3*lotCols + 4},
	}
	for _, c := range cases {
		if got := chunkOf(c.x, c.z); got != c.want {
			t.Errorf("chunkOf(%.1f, %.1f) = %d, want %d", c.x, c.z, got, c.want)
		}
	}
	props := []struct {
		x, y float64
		want int
	}{{0, 0, lotCols * lotRows}, {2559, 1439, lotCols*lotRows + propCols*propRows - 1}, {1280, 100, lotCols*lotRows + 2}}
	for _, c := range props {
		if got := propChunkOf(c.x, c.y); got != c.want {
			t.Errorf("propChunkOf(%.0f, %.0f) = %d, want %d", c.x, c.y, got, c.want)
		}
	}
	if lotCols*lotRows+propCols*propRows > NChunks {
		t.Errorf("%d chunks, NChunks is %d", lotCols*lotRows+propCols*propRows, NChunks)
	}
}

// TestWindingFacesOut: every triangle of a box faces away from its middle
// (front = counter-clockwise from outside, right-handed, Y up).
func TestWindingFacesOut(t *testing.T) {
	m := newMesh("w", ClassSolid, Source{})
	m.slab(0, 0, 32, 32, 1, 2, rgb(0xffffff))
	for _, g := range groundMeshes()[:1] { // its first quad
		m.Pos, m.Idx = append(m.Pos, g.Pos[:4]...), append(m.Idx, offsetIdx(g.Idx[:6], len(m.Pos))...)
	}
	mid := at(16, 16, 1.5)
	for q := 0; q < len(m.Idx); q += 3 {
		a, b, c := m.Pos[m.Idx[q]], m.Pos[m.Idx[q+1]], m.Pos[m.Idx[q+2]]
		n := cross3(sub3(b, a), sub3(c, a))
		if q >= 3*m.tris()-6 { // the ground quad faces up
			if n[1] <= 0 {
				t.Errorf("ground triangle %d faces down", q/3)
			}
			continue
		}
		if dot3(n, sub3(a, mid)) <= 0 {
			t.Errorf("triangle %d faces inward", q/3)
		}
	}
}

func offsetIdx(idx []uint16, n int) []uint16 {
	out := make([]uint16, len(idx))
	for k, i := range idx {
		out[k] = i + uint16(n)
	}
	return out
}

// TestNoSliversNoTowersOnTheRound: no block tier is thinner than
// TierMinThickPx (a sliver reads as a paper-thin wall with windows), and
// nothing on 宵夜圓環's south side rises above RoundSouthMaxH, so the
// camera looking north over the round sees the fighters on its rim.
func TestNoSliversNoTowersOnTheRound(t *testing.T) {
	w := world.Get()
	g := newNorthGap(&w.Masks[world.LayerWalk])
	round := 0
	for i := range w.Lots {
		p := planLot(w, i, g)
		south := southOfRound(w, &w.Lots[i], p.poly)
		if south {
			round++
		}
		for k, tp := range p.tiers {
			if th := thickness(tp.poly); th < TierMinThickPx {
				t.Errorf("lot %d tier %d is %.1f px thin", i, k, th)
			}
			if south && tp.z1 > RoundSouthMaxH+1e-9 {
				t.Errorf("lot %d by the round rises to %.2f units", i, tp.z1)
			}
		}
	}
	if round == 0 {
		t.Error("no lot found south of the round")
	}
}
