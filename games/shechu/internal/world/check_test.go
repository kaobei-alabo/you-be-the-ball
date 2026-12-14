package world

import (
	"strings"
	"testing"
)

// clone is a copy of w whose tables can be changed without touching Get's.
func clone(w *World) *World {
	c := *w
	c.Shapes = append([]Shape(nil), w.Shapes...)
	c.Obstacles = append([]Obstacle(nil), w.Obstacles...)
	c.Lots = append([]Lot(nil), w.Lots...)
	c.Props = append([]Prop(nil), w.Props...)
	c.Areas = append([]NamedArea(nil), w.Areas...)
	c.Landmarks = append([]Landmark(nil), w.Landmarks...)
	for l := range c.Lanes {
		c.Lanes[l].Points = append([]Pt(nil), w.Lanes[l].Points...)
	}
	for k := range c.Camps {
		c.Camps[k].Area = append([]int(nil), w.Camps[k].Area...)
	}
	return &c
}

// addShapePair adds a walkable rectangle and its twin and re-rasters.
func addShapePair(w *World, b Box) {
	s := Shape{Name: "測試", Kind: ShapeAlley, Lane: -1, Rect: b}
	w.Shapes = append(w.Shapes, s, s.mirrorOf("測試", -1))
	linkTwins(w.Shapes)
	w.raster()
}

// lotAt is the index of the lot holding p, or -1.
func lotAt(w *World, p Pt) int {
	x, y := p.PxF()
	for i := range w.Lots {
		if polyOf(w.Lots[i].Poly).inside(fvec{x, y}) {
			return i
		}
	}
	return -1
}

// propOf is the index of the first prop of kind k and class c.
func propOf(w *World, k PropKind, c PropClass) int {
	for i := range w.Props {
		if w.Props[i].Kind == k && w.Props[i].Class == c {
			return i
		}
	}
	return -1
}

// moveProp puts prop i's foot at p, keeping its size.
func moveProp(w *World, i int, p Pt) {
	f := w.Props[i].Foot
	hw, hh := (f.X1-f.X0)/2, (f.Y1-f.Y0)/2
	w.Props[i].At, w.Props[i].Foot = p, Box{p.X - hw, p.Y - hh, p.X + hw, p.Y + hh}
}

// TestCheckCatchesMistakes builds, for every kind of mistake Check is meant
// to catch, a world with that mistake, and proves Check reports it.
func TestCheckCatchesMistakes(t *testing.T) {
	for _, tc := range []struct {
		name   string
		break_ func(w *World)
		want   string
	}{
		{"a shape on one half only", func(w *World) {
			w.Shapes = append(w.Shapes, Shape{Name: "歪", Kind: ShapeAlley, Lane: -1, Rect: pxBox(480, 512, 528, 560)})
			linkTwins(w.Shapes)
			w.raster()
		}, "not symmetric"},
		{"a shape without its twin", func(w *World) {
			w.Shapes[1].Rect = pxBox(2176, 96, 2464, 380)
		}, "has no mirror twin"},
		{"MinionLane open where Walk is closed", func(w *World) {
			i, j := cellOf(px(500, 500))
			w.Masks[LayerMinionLane].set(i, j, true)
			w.Masks[LayerMinionLane].set(MaskW-1-i, MaskH-1-j, true)
		}, "open but closed in Walk"},
		{"a mask that is not map.md's grid", func(w *World) {
			i, j := cellOf(px(176, 600))
			w.ground.set(i, j, false)
		}, "16 px grid"},
		{"a lane building on the street", func(w *World) {
			w.Buildings[0].Box = pxBox(160, 256, 224, 352)
			w.Buildings[7].Box = w.Buildings[0].Box.Mirror()
			w.raster()
		}, "stands on walkable ground"},
		{"a building box off the 4 px cells", func(w *World) {
			w.Buildings[2].Box.X0 += 2 * Sub
			w.Buildings[9].Box.X1 -= 2 * Sub
		}, "not on a 4 px cell edge"},
		{"buildings that are not twins", func(w *World) {
			w.Buildings[10].Tier = TierOffice
		}, "are not twins"},
		{"an obstacle the masks do not close", func(w *World) {
			w.Obstacles = append(w.Obstacles, Obstacle{Name: "雞排立柱", Box: pxBox(1260, 700, 1300, 740)})
		}, "open cell lies under it"},
		{"a lot on the street", func(w *World) {
			l := w.Lots[0]
			l.ID, l.Poly, l.Bounds = uint16(len(w.Lots)), []Pt{px(120, 500), px(120, 540), px(160, 540), px(160, 500)}, pxBox(120, 500, 160, 540)
			w.Lots = append(w.Lots, l)
		}, "overlaps open cell"},
		{"two lots on one spot", func(w *World) {
			l := w.Lots[3]
			l.ID = uint16(len(w.Lots))
			w.Lots = append(w.Lots, l)
		}, "lots 3 and"},
		{"a lot inside a building", func(w *World) {
			l := w.Lots[0]
			b := w.Buildings[4].Box
			l.ID, l.Poly, l.Bounds = uint16(len(w.Lots)), []Pt{{b.X0, b.Y0}, {b.X0, b.Y1}, {b.X1, b.Y1}, {b.X1, b.Y0}}, b
			w.Lots = append(w.Lots, l)
		}, "overlaps building"},
		{"a kerb with no lot behind it", func(w *World) {
			i := lotAt(w, px(300, 500))
			w.Lots = append(w.Lots[:i], w.Lots[i+1:]...)
		}, "has no lot within"},
		{"a lamp on the street", func(w *World) {
			moveProp(w, propOf(w, PropKindLamp, PropOnSolid), px(176, 600))
		}, "a solid prop on an open cell"},
		{"a stall inside a building", func(w *World) {
			moveProp(w, propOf(w, PropKindStall, PropOnSolid), px(288, 304))
		}, "inside a building box"},
		{"an overhead with no posts", func(w *World) {
			w.Props[propOf(w, PropKindArch, PropOverhead)].Posts = nil
		}, "no posts listed"},
		{"an overhead held up by a light pool", func(w *World) {
			i := propOf(w, PropKindArch, PropOverhead)
			w.Props[i].Posts = []uint16{uint16(propOf(w, PropKindLightPool, PropFlat))}
		}, "not a solid prop"},
		{"a PropObstacle in version 1", func(w *World) {
			w.Props[propOf(w, PropKindTree, PropOnSolid)].Class = PropObstacle
		}, "version 1 has no PropObstacle"},
		{"a landmark with nothing solid", func(w *World) {
			lm := &w.Landmarks[0]
			var flat []uint16
			for _, id := range lm.Props {
				if w.Props[id].Class == PropFlat {
					flat = append(flat, id)
				}
			}
			lm.Props = flat
		}, "has no solid prop"},
		{"a landmark standing on the street", func(w *World) {
			lm := &w.Landmarks[2]
			moveProp(w, int(lm.Props[0]), lm.At)
		}, "landmark 機車海: prop"},
		{"a landmark whose lot is far away", func(w *World) {
			w.Landmarks[0].Lot = uint16(lotAt(w, px(2500, 1400)))
		}, "from the anchor"},
		{"a respawn inside a block", func(w *World) {
			w.Respawn = [2]Pt{px(500, 500), px(500, 500).Mirror()}
		}, "respawn 0 at"},
		{"a wave slot in the 總公司", func(w *World) {
			w.WaveSlots[TeamBlue][LaneMid][SlotTemp] = px(200, 1240)
			w.WaveSlots[TeamRed][LaneMid][SlotTemp] = px(200, 1240).Mirror()
		}, "wave slot team 0 lane 1 slot 2"},
		{"a camp home in a wall", func(w *World) {
			w.Camps[0].Home = px(580, 330) // the copier's 40x32 foot pokes out of its clearing
			w.Camps[1].Home = w.Camps[0].Home.Mirror()
		}, "camp 0 home"},
		{"an area anchor in a block", func(w *World) {
			w.Areas[5].Anchor = px(500, 500)
		}, "anchor"},
		{"a walkable pocket nobody can reach", func(w *World) {
			addShapePair(w, pxBox(480, 512, 528, 560))
		}, "cannot reach"},
		{"a 中路 that is much longer to walk", func(w *World) {
			w.Obstacles = append(w.Obstacles, Obstacle{Name: "封路", Box: pxBox(360, 900, 580, 1100)})
			w.Obstacles = append(w.Obstacles, Obstacle{Name: "封路", Box: pxBox(360, 900, 580, 1100).Mirror()})
			w.raster()
		}, "more than 5% off"},
		{"something solid in a lane", func(w *World) {
			w.Obstacles = append(w.Obstacles, Obstacle{Name: "攤車", Circle: true, C: px(1200, 200), R: 20 * Sub})
			w.Obstacles = append(w.Obstacles, Obstacle{Name: "攤車", Circle: true, C: px(1200, 200).Mirror(), R: 20 * Sub})
			w.raster()
		}, "off the line"},
		{"a lane walled off", func(w *World) {
			w.Obstacles = append(w.Obstacles, Obstacle{Name: "圍籬", Box: pxBox(1200, 96, 1208, 256)})
			w.Obstacles = append(w.Obstacles, Obstacle{Name: "圍籬", Box: pxBox(1200, 96, 1208, 256).Mirror()})
			w.raster()
		}, "stuck at"},
		{"a lane of the wrong length", func(w *World) {
			w.Lanes[0].Len, w.Lanes[2].Len = 3000, 3000
		}, "px long"},
		{"lanes that are not twins", func(w *World) {
			w.Lanes[2].Points[1] = px(2380, 1264)
		}, "is not the twin"},
		{"camps that are not twins", func(w *World) {
			w.Camps[3].Home = px(1300, 470)
		}, "are not twins"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			w := clone(Get())
			tc.break_(w)
			errs := w.Check()
			for _, e := range errs {
				if strings.Contains(e.Error(), tc.want) {
					return
				}
			}
			t.Errorf("Check did not report %q; it said %d things: %v", tc.want, len(errs), errs)
		})
	}
}
