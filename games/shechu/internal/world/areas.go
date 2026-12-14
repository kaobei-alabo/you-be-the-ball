package world

// NamedArea is a named part of the map for the area plate (「爆肝大道 二段」,
// 「抽菸弄」 …). Areas are tried in order; the first that holds a point names
// it. A point is in an area when it is in Box and, if Shape is not -1, also
// in that shape: that is how a 段 of a diagonal ramp or the 宵夜街 band is
// named without a box stealing the blocks around it.
type NamedArea struct {
	Name   string
	Kind   ShapeKind
	Box    Box
	Anchor Pt
	Shape  int // the shape a point must also be in, or -1
}

// Holds is whether p is in the area.
func (a *NamedArea) holds(ss []Shape, p Pt) bool {
	return a.Box.Contains(p) && (a.Shape < 0 || ss[a.Shape].Contains(p))
}

// AreaAt is the index and name of the named area holding p, or -1 and "".
func (w *World) AreaAt(p Pt) (int, string) {
	if w.ShapeAt(p) < 0 {
		return -1, ""
	}
	for i := range w.Areas {
		if w.Areas[i].holds(w.Shapes, p) {
			return i, w.Areas[i].Name
		}
	}
	return -1, ""
}

// laneSpan is one 段 of a lane on one street shape: the shape's name, the
// 段 and the part of the shape it covers (px; 0 0 0 0 means all of it).
type laneSpan struct {
	shape          string
	lane           int
	duan           string
	x0, y0, x1, y1 int32
}

// laneSpans cut the lane streets at the 段 boundaries of Duan, rounded to
// whole pixels so that blue's and red's cuts are mirror images.
var laneSpans = []laneSpan{
	{"責任制路 西段", 0, "一段", 96, 304, 256, 1056},
	{"責任制路 西段", 0, "二段", 96, 96, 256, 304},
	{"責任制路 北段", 0, "二段", 96, 96, 736, 256},
	{"責任制路 北段", 0, "三段", 736, 96, 1384, 256},
	{"責任制路 北段", 0, "四段", 1384, 96, 2176, 256},
	{"共體時艱路 南段", 2, "一段", 384, 1184, 1176, 1344},
	{"共體時艱路 南段", 2, "二段", 1176, 1184, 1824, 1344},
	{"共體時艱路 南段", 2, "三段", 1824, 1184, 2464, 1344},
	{"共體時艱路 東段", 2, "三段", 2304, 1136, 2464, 1184},
	{"共體時艱路 東段", 2, "四段", 2304, 384, 2464, 1136},
	{"爆肝大道 H1", 1, "一段", 0, 0, 0, 0},
	{"爆肝大道 V1", 1, "一段", 928, 848, 1088, 1056},
	{"爆肝大道 V1", 1, "二段", 928, 640, 1088, 848},
	{"爆肝大道 H2", 1, "二段", 928, 640, 1280, 800},
	{"爆肝大道 H2", 1, "三段", 1280, 640, 1632, 800},
	{"爆肝大道 V2", 1, "三段", 1472, 592, 1632, 800},
	{"爆肝大道 V2", 1, "四段", 1472, 384, 1632, 592},
	{"爆肝大道 H3", 1, "四段", 0, 0, 0, 0},
}

// areas is the named-area table. Order is priority: the arches, the
// roundabout and the night-market plazas first (they sit on lanes and on
// 宵夜街), then 宵夜街, the base plazas, the clearings and alleys, and the
// lane 段 last. The ramps are named as 中路 一段 and 四段.
func areas(w *World) []NamedArea {
	ss := w.Shapes
	var out []NamedArea
	add := func(name string, k ShapeKind, b Box, at Pt, shape int) {
		out = append(out, NamedArea{Name: name, Kind: k, Box: b, Anchor: at, Shape: shape})
	}
	arch := pxBox(656, 96, 880, 256)
	add("宵夜街 北口", ShapeMarket, arch, pxPt(736, 176), -1)
	add("宵夜街 南口", ShapeMarket, arch.Mirror(), pxPt(736, 176).Mirror(), -1)
	for i := range ss {
		if ss[i].Kind == ShapeRoundabout || ss[i].Kind == ShapeMarketPlaza {
			add(ss[i].Name, ss[i].Kind, ss[i].Bounds(), ss[i].C, i)
		}
	}
	if i := shapeIndex(ss, "宵夜街"); i >= 0 {
		add("宵夜街", ShapeMarket, ss[i].Bounds(), pxPt(1144, 584), i)
	}
	for _, k := range []ShapeKind{ShapePlaza, ShapeClearing, ShapeAlley} {
		for i := range ss {
			if ss[i].Kind == k {
				add(ss[i].Name, k, ss[i].Rect, boxCentre(ss[i].Rect), i)
			}
		}
	}
	for _, sp := range laneSpans {
		i := shapeIndex(ss, sp.shape)
		if i < 0 {
			continue
		}
		b := ss[i].Rect
		if sp.x1 > sp.x0 {
			b = pxBox(sp.x0, sp.y0, sp.x1, sp.y1)
		}
		add(w.Lanes[sp.lane].Street+" "+sp.duan, ShapeStreet, b, boxCentre(b), i)
	}
	for i := range ss {
		if ss[i].Kind == ShapeRamp {
			name := "爆肝大道 一段"
			if w.HalfOf(ss[i].A) == TeamRed {
				name = "爆肝大道 四段"
			}
			// The anchor is on the part of the ramp that crosses block
			// ground, so no plaza or street names it first.
			at := pxPt(340, 1040)
			if w.HalfOf(ss[i].A) == TeamRed {
				at = at.Mirror()
			}
			add(name, ShapeRamp, ss[i].Bounds(), at, i)
		}
	}
	return out
}

// boxCentre is the middle of b.
func boxCentre(b Box) Pt { return Pt{(b.X0 + b.X1) / 2, (b.Y0 + b.Y1) / 2} }
