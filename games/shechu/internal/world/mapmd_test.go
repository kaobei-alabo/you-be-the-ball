package world

import (
	"fmt"
	"testing"
)

// This file holds map.md's geometry as map.md writes it (section 2's shape
// table and section 4's building boxes), red twins as listed there rather
// than computed, and checks the world against it. world's own Check builds
// its "map.md grid" from the same shape table it checks, so it cannot see
// a shape typed wrong; this independent copy can. If map.md changes, this
// table changes with it, by hand.

// mdShape is one row's geometry in whole pixels: a rectangle, a band
// (segment and width) or a circle (centre and radius).
type mdShape struct {
	name           string // the world's name for it, "" if map.md names it otherwise
	rect           [4]int32
	a, b           [2]int32
	width          int32
	c              [2]int32
	r              int32
	band, isCircle bool
}

func mdRect(name string, x0, y0, x1, y1 int32) mdShape {
	return mdShape{name: name, rect: [4]int32{x0, y0, x1, y1}}
}

func mdBand(name string, ax, ay, bx, by, width int32) mdShape {
	return mdShape{name: name, a: [2]int32{ax, ay}, b: [2]int32{bx, by}, width: width, band: true}
}

func mdCircle(name string, cx, cy, r int32) mdShape {
	return mdShape{name: name, c: [2]int32{cx, cy}, r: r, isCircle: true}
}

// mapMdShapes is map.md section 2's table, blue then red twin per row.
var mapMdShapes = []mdShape{
	mdRect("員工廣場", 96, 1056, 384, 1344), mdRect("員工廣場", 2176, 96, 2464, 384),
	mdRect("", 96, 256, 256, 1056), mdRect("", 2304, 384, 2464, 1184), // 上路 west leg / 下路 east leg
	mdRect("", 96, 96, 2176, 256), mdRect("", 384, 1184, 2464, 1344), // 上路 north street / 下路 south street
	mdRect("", 384, 896, 1088, 1056), mdRect("", 1472, 384, 2176, 544), // 中路 H1 / H3
	mdRect("", 928, 640, 1088, 1056), mdRect("", 1472, 384, 1632, 800), // 中路 V1 / V2
	mdRect("", 928, 640, 1632, 800), // 中路 H2
	mdBand("公司大門車道", 176, 1264, 464, 976, 160), mdBand("公司大門車道", 2384, 176, 2096, 464, 160),
	mdRect("大會議室", 432, 608, 656, 816), mdRect("提案室", 1904, 624, 2128, 832),
	mdRect("便當弄", 256, 736, 432, 800), mdRect("業配弄", 2128, 640, 2304, 704),
	mdRect("外送弄", 512, 816, 576, 896), mdRect("公關弄", 1984, 544, 2048, 624),
	mdRect("通宵影印室", 576, 320, 768, 480), mdRect("打樣室", 1792, 960, 1984, 1120),
	mdRect("抽菸弄", 640, 256, 704, 320), mdRect("熬夜弄", 1856, 1120, 1920, 1184),
	mdRect("影印巷", 592, 480, 656, 608), mdRect("改稿巷", 1904, 832, 1968, 960),
	mdRect("打卡弄", 768, 368, 896, 432), mdRect("截稿弄", 1664, 1008, 1792, 1072),
	mdRect("慣老闆茶水間", 1152, 896, 1344, 1056), mdRect("大餅茶水間", 1216, 384, 1408, 544),
	mdRect("零食弄", 1088, 944, 1152, 1008), mdRect("茶包弄", 1408, 432, 1472, 496),
	mdRect("插座巷", 1248, 1056, 1312, 1184), mdRect("八卦巷", 1248, 256, 1312, 384),
	mdRect("請假弄", 1344, 944, 1488, 1008), mdRect("摸魚弄", 1072, 432, 1216, 496),
	mdBand("宵夜街", 800, 240, 1760, 1200, 96),
	mdCircle("南夜市廣場", 1552, 992, 120), mdCircle("北夜市廣場", 1008, 448, 120),
	mdCircle("宵夜圓環", 1280, 720, 128),
}

// mapMdBuildings is map.md section 4's boxes, in the world's order (blue
// 上 營/分, 中 營/分, 下 營/分, 總, then the red twins as listed).
var mapMdBuildings = [14][4]int32{
	{256, 256, 320, 352}, {256, 608, 328, 720}, {864, 800, 928, 896}, {672, 784, 744, 896},
	{1144, 1088, 1208, 1184}, {740, 1072, 812, 1184}, {124, 1192, 228, 1336},
	{2240, 1088, 2304, 1184}, {2232, 720, 2304, 832}, {1632, 544, 1696, 640}, {1816, 544, 1888, 656},
	{1352, 256, 1416, 352}, {1748, 256, 1820, 368}, {2332, 104, 2436, 248},
}

// matches is whether world shape s has exactly row m's geometry (a band
// may be read from either end).
func (m mdShape) matches(s Shape) bool {
	switch {
	case m.band:
		a, b := pxPt(m.a[0], m.a[1]), pxPt(m.b[0], m.b[1])
		return s.Kind.IsBand() && s.HalfW == m.width/2*Sub && (s.A == a && s.B == b || s.A == b && s.B == a)
	case m.isCircle:
		return s.Kind.IsCircle() && s.C == pxPt(m.c[0], m.c[1]) && s.R == m.r*Sub
	}
	return !s.Kind.IsBand() && !s.Kind.IsCircle() && s.Rect == pxBox(m.rect[0], m.rect[1], m.rect[2], m.rect[3])
}

// inside is whether point (x, y), in 1/16 px, is walkable by map.md's
// table: in a shape and inside the 96 px border. Plain float geometry,
// independent of the world's own tests.
func (m mdShape) inside(x, y float64) bool {
	switch {
	case m.band:
		ax, ay, bx, by := float64(m.a[0]*Sub), float64(m.a[1]*Sub), float64(m.b[0]*Sub), float64(m.b[1]*Sub)
		dx, dy := bx-ax, by-ay
		t := max(0, min(1, ((x-ax)*dx+(y-ay)*dy)/(dx*dx+dy*dy)))
		ex, ey := x-ax-t*dx, y-ay-t*dy
		h := float64(m.width / 2 * Sub)
		return ex*ex+ey*ey <= h*h
	case m.isCircle:
		dx, dy := x-float64(m.c[0]*Sub), y-float64(m.c[1]*Sub)
		r := float64(m.r * Sub)
		return dx*dx+dy*dy <= r*r
	}
	return x >= float64(m.rect[0]*Sub) && x < float64(m.rect[2]*Sub) && y >= float64(m.rect[1]*Sub) && y < float64(m.rect[3]*Sub)
}

func walkableByMapMd(x, y float64) bool {
	lo, hx, hy := float64(Border*Sub), float64((WorldW-Border)*Sub), float64((WorldH-Border)*Sub)
	if x < lo || y < lo || x >= hx || y >= hy {
		return false
	}
	for _, m := range mapMdShapes {
		if m.inside(x, y) {
			return true
		}
	}
	return false
}

// TestShapesAreMapMds: the world's shapes are exactly map.md's rows, one
// for one, and the rows map.md names carry those names.
func TestShapesAreMapMds(t *testing.T) {
	w := Get()
	used := make([]bool, len(w.Shapes))
	for _, m := range mapMdShapes {
		found := -1
		for i, s := range w.Shapes {
			if !used[i] && m.matches(s) && (m.name == "" || s.Name == m.name) {
				found = i
				break
			}
		}
		if found < 0 {
			t.Errorf("map.md's row %+v is not a world shape", m)
			continue
		}
		used[found] = true
	}
	for i, u := range used {
		if !u {
			t.Errorf("world shape %d %q is in no row of map.md", i, w.Shapes[i].Name)
		}
	}
}

// TestBuildingsAreMapMds: the 14 building boxes are map.md section 4's,
// and both masks close every cell they touch.
func TestBuildingsAreMapMds(t *testing.T) {
	w := Get()
	for i, b := range mapMdBuildings {
		want := pxBox(b[0], b[1], b[2], b[3])
		if got := w.Buildings[i].Box; got != want {
			t.Errorf("building %d %q: box %v, map.md says %v", i, w.Buildings[i].Name, got, want)
		}
		for l := range w.Masks {
			i0, j0, i1, j1 := CellsOf(want)
			for i := i0; i < i1; i++ {
				for j := j0; j < j1; j++ {
					if w.Masks[l].Open(i, j) {
						t.Fatalf("layer %d: cell (%d,%d) under building %v is open", l, i, j, b)
					}
				}
			}
		}
	}
}

// TestOpenCellsAreWalkableByMapMd: every point of every open cell of both
// masks is walkable by map.md's table (its corners and centre are tested;
// every shape is convex) and touches no building box.
func TestOpenCellsAreWalkableByMapMd(t *testing.T) {
	w := Get()
	bad := 0
	for l := range w.Masks {
		for j := range MaskH {
			for i := range MaskW {
				if !w.Masks[l].Open(i, j) {
					continue
				}
				if err := cellByMapMd(CellBox(i, j)); err != nil {
					if bad++; bad <= 10 {
						t.Errorf("layer %d cell (%d,%d): %v", l, i, j, err)
					}
				}
			}
		}
	}
	if bad > 0 {
		t.Errorf("%d open cells are not walkable by map.md", bad)
	}
}

// cellByMapMd is why cell box c is not wholly walkable by map.md, or nil.
func cellByMapMd(c Box) error {
	x0, y0, x1, y1 := float64(c.X0), float64(c.Y0), float64(c.X1)-0.5, float64(c.Y1)-0.5
	for _, p := range [][2]float64{{x0, y0}, {x1, y0}, {x0, y1}, {x1, y1}, {(x0 + x1) / 2, (y0 + y1) / 2}} {
		if !walkableByMapMd(p[0], p[1]) {
			return fmt.Errorf("point (%.2f, %.2f) px is outside map.md's shapes", p[0]/Sub, p[1]/Sub)
		}
	}
	for _, b := range mapMdBuildings {
		if c.X0 < b[2]*Sub && b[0]*Sub < c.X1 && c.Y0 < b[3]*Sub && b[1]*Sub < c.Y1 {
			return fmt.Errorf("it overlaps the building %v", b)
		}
	}
	return nil
}

// TestMapMdGroundIsOpen is the other way round: a 16 px cell of map.md's
// grid inside one of its rectangles, inside the border and clear of every
// building, is open on the Walk mask. (Near a band or
// a circle the conservative 4 px cells may close a strip; rectangles are
// on the 16 px grid, so nothing there may be lost.)
func TestMapMdGroundIsOpen(t *testing.T) {
	w := Get()
	for _, m := range mapMdShapes {
		if m.band || m.isCircle {
			continue
		}
		for y := m.rect[1]; y < m.rect[3]; y += 16 {
			for x := m.rect[0]; x < m.rect[2]; x += 16 {
				c := pxBox(x, y, x+16, y+16)
				if x < Border || y < Border || x+16 > WorldW-Border || y+16 > WorldH-Border || nearBuilding(c) {
					continue
				}
				if !w.Masks[LayerWalk].FreeBox(c) {
					t.Errorf("map.md ground %v (row %v) is closed on the Walk mask", [4]int32{x, y, x + 16, y + 16}, m.rect)
				}
			}
		}
	}
}

func nearBuilding(c Box) bool {
	for _, b := range mapMdBuildings {
		if c.X0 < b[2]*Sub && b[0]*Sub < c.X1 && c.Y0 < b[3]*Sub && b[1]*Sub < c.Y1 {
			return true
		}
	}
	return false
}
