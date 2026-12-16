package world

// ShapeKind is what a walkable shape of map.md section 2 is. The ground art
// is painted by kind, and areas are named by it.
type ShapeKind uint8

const (
	ShapePlaza ShapeKind = iota
	ShapeStreet
	ShapeRamp // 公司大門車道: a band
	ShapeClearing
	ShapeAlley
	ShapeMarket // 宵夜街: a band
	ShapeMarketPlaza
	ShapeRoundabout // a circle
	// ShapeNone is closed ground: a block, a building or the border. It is
	// never the kind of a Shape; LotEdge.Beside uses it for an edge that
	// faces no walkable ground.
	ShapeNone
)

// Shape is one walkable piece: a rectangle, a band (every point within HalfW
// of segment AB) or a circle, depending on Kind. The walkable ground is the
// union of the shapes minus the 96 px border.
type Shape struct {
	Name  string
	Kind  ShapeKind
	Lane  int8  // -1 if none
	Rect  Box   // when Kind is a rectangle kind
	A, B  Pt    // a band: within HalfW of segment AB
	HalfW int32 //
	C     Pt    // a circle
	R     int32 //
	Twin  int   // index of the mirror twin, or itself
}

// IsBand and IsCircle tell a shape's geometry from its kind; every other
// kind is a rectangle.
func (k ShapeKind) IsBand() bool   { return k == ShapeRamp || k == ShapeMarket }
func (k ShapeKind) IsCircle() bool { return k == ShapeMarketPlaza || k == ShapeRoundabout }

// Contains is whether p lies in the shape: rectangles are half-open, bands
// and circles closed. The masks do not use it (they test whole cells, see
// raster.go); painting, areas and camps do.
func (s *Shape) Contains(p Pt) bool {
	switch {
	case s.Kind.IsBand():
		return segDist2(p, s.A, s.B) <= float64(s.HalfW)*float64(s.HalfW)
	case s.Kind.IsCircle():
		dx, dy := int64(p.X-s.C.X), int64(p.Y-s.C.Y)
		return dx*dx+dy*dy <= int64(s.R)*int64(s.R)
	}
	return s.Rect.Contains(p)
}

// Bounds is the smallest box holding the shape (closed at its far edge for
// bands and circles, which is harmless for the uses: candidate tests).
func (s *Shape) Bounds() Box {
	switch {
	case s.Kind.IsBand():
		return Box{min(s.A.X, s.B.X) - s.HalfW, min(s.A.Y, s.B.Y) - s.HalfW,
			max(s.A.X, s.B.X) + s.HalfW, max(s.A.Y, s.B.Y) + s.HalfW}
	case s.Kind.IsCircle():
		return Box{s.C.X - s.R, s.C.Y - s.R, s.C.X + s.R, s.C.Y + s.R}
	}
	return s.Rect
}

// mirrorOf is the shape turned half a turn about the map's centre, with a
// new name.
func (s Shape) mirrorOf(name string, lane int8) Shape {
	t := s
	t.Name, t.Lane = name, lane
	t.Rect = s.Rect.Mirror()
	t.A, t.B, t.C = s.A.Mirror(), s.B.Mirror(), s.C.Mirror()
	return t
}

// segDist2 is the squared distance from p to segment ab, in Sub units.
func segDist2(p, a, b Pt) float64 {
	ax, ay := float64(a.X), float64(a.Y)
	dx, dy := float64(b.X)-ax, float64(b.Y)-ay
	px, py := float64(p.X)-ax, float64(p.Y)-ay
	t := (px*dx + py*dy) / (dx*dx + dy*dy)
	t = max(0, min(1, t))
	ex, ey := px-t*dx, py-t*dy
	return ex*ex + ey*ey
}

// pxBox is a box given in whole map pixels.
func pxBox(x0, y0, x1, y1 int32) Box { return Box{x0 * Sub, y0 * Sub, x1 * Sub, y1 * Sub} }

// pxPt is a point given in whole map pixels.
func pxPt(x, y int32) Pt { return Pt{x * Sub, y * Sub} }

// Lane ids, in World.Lanes order.
const (
	LaneTop int8 = iota // 上路 責任制路
	LaneMid             // 中路 爆肝大道
	LaneBot             // 下路 共體時艱路
)

// shapes is the shape table of map.md section 2, lifted from the checked
// mock (shechu-mock/world/geom.go). The order is the painting priority, so
// ShapeAt's first match is the ground's look where shapes overlap: plazas,
// the roundabout, lane streets, night-market plazas, 宵夜街, clearings,
// alleys. Twins are adjacent (blue first); shared shapes appear once.
func shapes() []Shape {
	var s []Shape
	pair := func(blue, red string, k ShapeKind, lb, lr int8, x0, y0, x1, y1 int32) {
		b := Shape{Name: blue, Kind: k, Lane: lb, Rect: pxBox(x0, y0, x1, y1)}
		s = append(s, b, b.mirrorOf(red, lr))
	}
	one := func(sh Shape) { s = append(s, sh) }
	pair("員工廣場", "員工廣場", ShapePlaza, -1, -1, 96, 1056, 384, 1344)
	one(Shape{Name: "宵夜圓環", Kind: ShapeRoundabout, Lane: -1, C: pxPt(1280, 720), R: 128 * Sub})
	pair("責任制路 西段", "共體時艱路 東段", ShapeStreet, LaneTop, LaneBot, 96, 256, 256, 1056)
	pair("責任制路 北段", "共體時艱路 南段", ShapeStreet, LaneTop, LaneBot, 96, 96, 2176, 256)
	pair("爆肝大道 H1", "爆肝大道 H3", ShapeStreet, LaneMid, LaneMid, 384, 896, 1088, 1056)
	pair("爆肝大道 V1", "爆肝大道 V2", ShapeStreet, LaneMid, LaneMid, 928, 640, 1088, 1056)
	one(Shape{Name: "爆肝大道 H2", Kind: ShapeStreet, Lane: LaneMid, Rect: pxBox(928, 640, 1632, 800)})
	ramp := Shape{Name: "公司大門車道", Kind: ShapeRamp, Lane: LaneMid, A: pxPt(176, 1264), B: pxPt(464, 976), HalfW: LaneHalfW * Sub}
	s = append(s, ramp, ramp.mirrorOf("公司大門車道", LaneMid))
	south := Shape{Name: "南夜市廣場", Kind: ShapeMarketPlaza, Lane: -1, C: pxPt(1552, 992), R: 120 * Sub}
	s = append(s, south, south.mirrorOf("北夜市廣場", -1))
	one(Shape{Name: "宵夜街", Kind: ShapeMarket, Lane: -1, A: pxPt(800, 240), B: pxPt(1760, 1200), HalfW: 48 * Sub})
	pair("大會議室", "提案室", ShapeClearing, -1, -1, 432, 608, 656, 816)
	pair("通宵影印室", "打樣室", ShapeClearing, -1, -1, 576, 320, 768, 480)
	pair("慣老闆茶水間", "大餅茶水間", ShapeClearing, -1, -1, 1152, 896, 1344, 1056)
	pair("便當弄", "業配弄", ShapeAlley, -1, -1, 256, 736, 432, 800)
	pair("外送弄", "公關弄", ShapeAlley, -1, -1, 512, 816, 576, 896)
	pair("抽菸弄", "熬夜弄", ShapeAlley, -1, -1, 640, 256, 704, 320)
	pair("影印巷", "改稿巷", ShapeAlley, -1, -1, 592, 480, 656, 608)
	pair("打卡弄", "截稿弄", ShapeAlley, -1, -1, 768, 368, 896, 432)
	pair("零食弄", "茶包弄", ShapeAlley, -1, -1, 1088, 944, 1152, 1008)
	pair("插座巷", "八卦巷", ShapeAlley, -1, -1, 1248, 1056, 1312, 1184)
	pair("請假弄", "摸魚弄", ShapeAlley, -1, -1, 1344, 944, 1488, 1008)
	linkTwins(s)
	return s
}

// linkTwins sets every shape's Twin to the shape with the mirrored
// geometry. A shape with none keeps -1, which Check reports.
func linkTwins(s []Shape) {
	for i := range s {
		s[i].Twin = -1
		for j := range s {
			if sameGeometry(s[j], s[i].mirrorOf("", 0)) {
				s[i].Twin = j
				break
			}
		}
	}
}

// sameGeometry is whether two shapes cover the same ground. A band is the
// same band read from either end.
func sameGeometry(a, b Shape) bool {
	if a.Kind != b.Kind {
		return false
	}
	switch {
	case a.Kind.IsBand():
		return a.HalfW == b.HalfW && (a.A == b.A && a.B == b.B || a.A == b.B && a.B == b.A)
	case a.Kind.IsCircle():
		return a.C == b.C && a.R == b.R
	}
	return a.Rect == b.Rect
}

// shapeIndex is the index of the first shape called name, or -1.
func shapeIndex(s []Shape, name string) int {
	for i := range s {
		if s[i].Name == name {
			return i
		}
	}
	return -1
}
