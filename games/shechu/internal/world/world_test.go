package world

import (
	"math"
	"slices"
	"testing"
)

// px is a point in whole map pixels, for the tables below.
func px(x, y float64) Pt { return PX(x, y) }

func TestGetIsBuiltOnce(t *testing.T) {
	if Get() != Get() {
		t.Fatal("Get built the world twice")
	}
}

// TestMasksAtKnownPoints samples both masks at places map.md names, as a
// hand check of the raster against the shape table.
func TestMasksAtKnownPoints(t *testing.T) {
	w := Get()
	for _, tc := range []struct {
		name       string
		p          Pt
		walk, lane bool
	}{
		{"上路 west leg", px(176, 600), true, true},
		{"上路 north street", px(1200, 176), true, true},
		{"中路 H2", px(1100, 720), true, true},
		{"宵夜圓環 north of H2", px(1280, 600), true, true},
		{"大會議室 clearing", px(544, 712), true, false},
		{"抽菸弄 alley", px(672, 288), true, false},
		{"宵夜街 between plazas", px(1144, 584), true, false},
		{"block south of 上路", px(500, 500), false, false},
		{"block under 慣老闆 責任制路營業所", px(288, 304), false, false},
		{"慣老闆科技總部 on its plaza", px(176, 1264), false, false},
		{"the border", px(50, 700), false, false},
		{"just inside the border", px(98, 700), true, true},
		{"block beside the ramp", px(300, 960), false, false},
		{"ramp over block ground", px(340, 1040), true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			i, j := cellOf(tc.p)
			if got := w.Masks[LayerWalk].Open(i, j); got != tc.walk {
				t.Errorf("Walk open = %v, want %v", got, tc.walk)
			}
			if got := w.Masks[LayerMinionLane].Open(i, j); got != tc.lane {
				t.Errorf("MinionLane open = %v, want %v", got, tc.lane)
			}
		})
	}
}

// TestFreeBoxTouchingIsFree: a foot touching a wall is free, one 1/16 px
// further is not (the rounding lemma of architecture 3.3 rests on this).
func TestFreeBoxTouchingIsFree(t *testing.T) {
	m := &Get().Masks[LayerWalk]
	f := FootOf(KindHero)
	at := px(244, 600) // the foot's east edge on the west leg's kerb, x 256
	if !m.FreeBox(f.Box(at)) {
		t.Error("a foot touching the kerb is not free")
	}
	if m.FreeBox(f.Box(at.Add(Pt{1, 0}))) {
		t.Error("a foot 1/16 px into the block is free")
	}
	if !m.FreeBox(Box{}) {
		t.Error("an empty box is not free")
	}
	if m.FreeBox(f.Box(px(-5, 600))) {
		t.Error("a foot off the map is free")
	}
}

func TestShapeAndAreaNames(t *testing.T) {
	w := Get()
	for _, tc := range []struct {
		p           Pt
		shape, area string
	}{
		{px(176, 600), "責任制路 西段", "責任制路 一段"},
		{px(176, 200), "責任制路 北段", "責任制路 二段"},
		{px(176, 290), "責任制路 西段", "責任制路 二段"},
		{px(1000, 176), "責任制路 北段", "責任制路 三段"},
		{px(736, 176), "責任制路 北段", "宵夜街 北口"},
		{px(1280, 720), "宵夜圓環", "宵夜圓環"},
		{px(1144, 584), "宵夜街", "宵夜街"},
		{px(1008, 800), "爆肝大道 V1", "爆肝大道 二段"},
		{px(2384, 600), "共體時艱路 東段", "共體時艱路 四段"},
		{px(240, 1200), "員工廣場", "員工廣場"},
		{px(340, 1040), "公司大門車道", "爆肝大道 一段"},
		{px(672, 288), "抽菸弄", "抽菸弄"},
		{px(1888, 1040), "打樣室", "打樣室"},
	} {
		i, area := w.AreaAt(tc.p)
		if s := w.ShapeAt(tc.p); s < 0 || w.Shapes[s].Name != tc.shape {
			t.Errorf("ShapeAt%v = %d, want %s", ptPx(tc.p), s, tc.shape)
		}
		if i < 0 || area != tc.area {
			t.Errorf("AreaAt%v = %d %q, want %q", ptPx(tc.p), i, area, tc.area)
		}
	}
	for _, p := range []Pt{px(500, 500), px(288, 304), px(10, 10)} {
		if s := w.ShapeAt(p); s != -1 {
			t.Errorf("ShapeAt%v = %d on closed ground", ptPx(p), s)
		}
		if i, n := w.AreaAt(p); i != -1 || n != "" {
			t.Errorf("AreaAt%v = %d %q on closed ground", ptPx(p), i, n)
		}
	}
}

func TestHalfOf(t *testing.T) {
	w := Get()
	for _, tc := range []struct {
		p    Pt
		want Team
	}{
		{w.Respawn[0], TeamBlue}, {w.Respawn[1], TeamRed},
		{px(1552, 992), TeamBlue}, {px(1008, 448), TeamRed}, // the clocks, on the line
		{px(1280, 720), TeamNeutral},
		{px(1248, 976), TeamBlue}, {px(1312, 464), TeamRed}, // the mug camps
	} {
		if got := w.HalfOf(tc.p); got != tc.want {
			t.Errorf("HalfOf%v = %d, want %d", ptPx(tc.p), got, tc.want)
		}
		if got, want := w.HalfOf(tc.p.Mirror()), mirrorTeam(tc.want); got != want {
			t.Errorf("HalfOf of the mirror of %v = %d, want %d", ptPx(tc.p), got, want)
		}
	}
}

func mirrorTeam(t Team) Team {
	if t == TeamNeutral {
		return t
	}
	return 1 - t
}

func TestLanes(t *testing.T) {
	w := Get()
	for _, tc := range []struct {
		lane      int
		d         float64
		at        Pt
		tangent   [2]float64
		rightOf20 Pt
	}{
		{0, 0, px(176, 1264), [2]float64{0, -1}, px(196, 1264)},
		{0, 500, px(176, 764), [2]float64{0, -1}, px(196, 764)},
		{0, 1648, px(736, 176), [2]float64{1, 0}, px(736, 196)},
		{1, 1479.5, px(1280.2, 720), [2]float64{1, 0}, px(1280.2, 740)},
		{2, 1000, px(1176, 1264), [2]float64{1, 0}, px(1176, 1284)},
	} {
		ln := &w.Lanes[tc.lane]
		p, tan := ln.At(tc.d)
		if DistPx(p, tc.at) > 0.5 || math.Abs(tan[0]-tc.tangent[0]) > 1e-9 || math.Abs(tan[1]-tc.tangent[1]) > 1e-9 {
			t.Errorf("lane %d At(%v) = %v %v, want %v %v", tc.lane, tc.d, ptPx(p), tan, ptPx(tc.at), tc.tangent)
		}
		if q := ln.Offset(tc.d, 20); DistPx(q, tc.rightOf20) > 0.5 {
			t.Errorf("lane %d Offset(%v, 20) = %v, want %v (right of travel)", tc.lane, tc.d, ptPx(q), ptPx(tc.rightOf20))
		}
		d, off := ln.Project(ln.Offset(tc.d, -30))
		if math.Abs(d-tc.d) > 0.5 || math.Abs(off+30) > 0.5 {
			t.Errorf("lane %d Project(Offset(%v, -30)) = %v, %v", tc.lane, tc.d, d, off)
		}
	}
	if got := Duan(1, 1300); got != "二段" {
		t.Errorf("Duan(中路, 1300) = %s", got)
	}
}

func TestBuildingsAndUnlockOrder(t *testing.T) {
	w := Get()
	if b := w.Buildings[HQ(TeamRed)]; b.Name != "大餅文化傳媒總部" || b.Box != pxBox(2332, 104, 2436, 248) || b.Range != HQRange {
		t.Errorf("red 總公司 = %+v", b)
	}
	if b := w.Buildings[11]; b.Name != "大餅 責任制路營業所" || b.Box != pxBox(1352, 256, 1416, 352) || b.Lane != LaneTop {
		t.Errorf("red 上路 營業所 = %+v", b)
	}
	for _, tc := range []struct {
		i    int
		want []int
	}{
		{0, nil}, {1, []int{0}}, {3, []int{2}}, {5, []int{4}}, {6, []int{1, 3, 5}},
		{8, []int{7}}, {13, []int{8, 10, 12}},
	} {
		if got := w.Prereq(tc.i); !slices.Equal(got, tc.want) {
			t.Errorf("Prereq(%d %s) = %v, want %v", tc.i, w.Buildings[tc.i].Name, got, tc.want)
		}
	}
}

func TestPointsAndCamps(t *testing.T) {
	w := Get()
	// The door at d = 100 along the lane; the clear line WaveShift = 193 px on.
	if got := w.WaveSlots[TeamBlue][LaneTop][SlotTemp]; got != px(176, 1164) {
		t.Errorf("blue 上路 工讀生 door = %v, want (176,1164)", ptPx(got))
	}
	if got := w.WaveSlots[TeamRed][LaneBot][SlotTemp]; got != px(2384, 276) {
		t.Errorf("red 下路 工讀生 door = %v, want (2384,276)", ptPx(got))
	}
	if got := w.ClearSlots[TeamBlue][LaneTop][SlotTemp]; got != px(176, 971) {
		t.Errorf("blue 上路 工讀生 clear spot = %v, want (176,971)", ptPx(got))
	}
	if got := w.ClearSlots[TeamRed][LaneBot][SlotTemp]; got != px(2384, 469) {
		t.Errorf("red 下路 工讀生 clear spot = %v, want (2384,469)", ptPx(got))
	}
	if !w.InCampArea(0, px(672, 288)) || w.InCampArea(0, px(176, 600)) || !w.InCampArea(7, px(1008, 448)) {
		t.Error("InCampArea is wrong for the copier or the 北 clock")
	}
	if len(w.Landmarks) != 8 {
		t.Errorf("%d landmarks, want 8", len(w.Landmarks))
	}
}

func TestSteerOff(t *testing.T) {
	w := Get()
	f := FootOf(KindDispatch)
	if got := w.Lanes[LaneTop].SteerOff(500, f); got != MinionOff {
		t.Errorf("SteerOff on 上路 = %v, want %d", got, MinionOff)
	}
	if got := w.Lanes[LaneMid].SteerOff(200, f); math.Abs(got-(80-16*math.Sqrt2)) > 1e-6 {
		t.Errorf("SteerOff on the ramp = %v, want 80 - 16·√2", got)
	}
}

// TestCheckPasses is the hard rule's first layer (architecture 3.7): the
// real map passes every self-test.
func TestCheckPasses(t *testing.T) {
	for _, err := range Get().Check() {
		t.Error(err)
	}
}

func TestPathsMatchMapMd(t *testing.T) {
	for _, r := range Get().Paths() {
		if math.Abs(r.Got-r.Want) > PathTolerance*r.Want {
			t.Errorf("%s: %.0f px, map.md %.0f", r.Name, r.Got, r.Want)
		}
		if r.True > r.Got+1e-9 {
			t.Errorf("%s: the 16-way walk %.0f is longer than the 8-way %.0f", r.Name, r.True, r.Got)
		}
	}
}
