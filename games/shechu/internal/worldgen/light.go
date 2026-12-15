package worldgen

import (
	"image/color"
	"math"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The night, painted into the ground: a light level per 4 px cell (ambient
// by kind, alleys darkest) plus soft pools from every light world lists or
// the art implies: the lamps' pools (their lane's colour, map.md: only in
// small pools, never a tint over the whole street), the landmarks' glow,
// shop light spilling from the blocks' street sides, the lanterns of
// 宵夜街 and the neon of 巨無霸雞排. Sampled bilinearly per texel.

// lightMap is the light per mask cell, RGB multipliers.
type lightMap struct{ v [][3]float32 }

// ambient light per kind of ground.
var ambientOf = map[world.ShapeKind]float32{
	world.ShapePlaza: 0.85, world.ShapeStreet: 0.8, world.ShapeRamp: 0.8, world.ShapeClearing: 0.7,
	world.ShapeAlley: 0.5, world.ShapeMarket: 0.8, world.ShapeMarketPlaza: 0.82, world.ShapeRoundabout: 0.84,
}

// newLightMap lays the ambient and adds every light.
func newLightMap(w *world.World, c *cellLooks) *lightMap {
	l := &lightMap{v: make([][3]float32, world.MaskW*world.MaskH)}
	for k, lk := range c.look {
		a := float32(0.7)
		if lk >= lookOpen {
			a = ambientOf[world.ShapeKind(lk-lookOpen)]
		}
		l.v[k] = [3]float32{a * 0.92, a * 0.95, a}
	}
	for i := range w.Props {
		p := &w.Props[i]
		if p.Kind != world.PropKindLightPool {
			continue
		}
		x, y := p.At.PxF()
		if p.Lane >= 0 {
			l.add(x, y, LampPoolR, lampGlow[laneIdx(p.Lane)], LampPoolI)
			continue
		}
		x0, y0, x1, y1 := footPx(p.Foot)
		l.add(x, y, math.Max(x1-x0, y1-y0)*0.7, shopGlow[p.Variant%2], LandmarkPoolI)
	}
	l.shopSpill(w)
	l.market(w)
	l.add(1280, 720, 120, neonGlow, 0.35)
	l.add(1380, 610, 90, neonGlow, 0.3)
	return l
}

// add adds a soft pool of colour col and strength k, radius r px, at
// (x, y).
func (l *lightMap) add(x, y, r float64, col [3]float32, k float64) {
	i0, i1 := int((x-2*r)/world.MaskCell), int((x+2*r)/world.MaskCell)
	j0, j1 := int((y-2*r)/world.MaskCell), int((y+2*r)/world.MaskCell)
	for j := max(j0, 0); j <= min(j1, world.MaskH-1); j++ {
		for i := max(i0, 0); i <= min(i1, world.MaskW-1); i++ {
			dx := float64(i*world.MaskCell+2) - x
			dy := float64(j*world.MaskCell+2) - y
			f := float32(k * math.Exp(-(dx*dx+dy*dy)/(r*r)))
			if f < 0.004 {
				continue
			}
			v := &l.v[j*world.MaskW+i]
			v[0] += col[0] * f
			v[1] += col[1] * f
			v[2] += col[2] * f
		}
	}
}

// shopSpill is light from the shops along the blocks' street sides: a
// pool every so often just off a lot edge that faces a street, warm or
// cold by half, some shops dark.
func (l *lightMap) shopSpill(w *world.World) {
	for li := range w.Lots {
		lot := &w.Lots[li]
		h := lotHalf(w, polyOfLot(lot))
		for _, e := range lot.Edges {
			if !facesStreet(e.Beside) {
				continue
			}
			a, b := fvOf(e.A), fvOf(e.B)
			ln := math.Hypot(b.x-a.x, b.y-a.y)
			if ln < 16 {
				continue
			}
			nx, ny := (a.y-b.y)/ln, (b.x-a.x)/ln
			cx, cy := centroid(polyOfLot(lot))
			if nx*(a.x-cx)+ny*(a.y-cy) < 0 {
				nx, ny = -nx, -ny
			}
			for s := 12.0; s < ln-6; s += ShopSpillGapPx {
				if hash4(lot.Seed, uint32(s), 41, 3)%10 < 4 {
					continue
				}
				x, y := a.x+(b.x-a.x)*s/ln+nx*10, a.y+(b.y-a.y)*s/ln+ny*10
				l.add(x, y, ShopSpillR, shopGlow[min(h, 1)], ShopSpillI)
			}
		}
	}
}

// polyOfLot is a lot's polygon in px.
func polyOfLot(l *world.Lot) []fv {
	p := make([]fv, len(l.Poly))
	for k, v := range l.Poly {
		p[k] = fvOf(v)
	}
	return p
}

// market is the lanterns' warm light all along 宵夜街.
func (l *lightMap) market(w *world.World) {
	for i := range w.Shapes {
		s := &w.Shapes[i]
		if s.Kind != world.ShapeMarket {
			continue
		}
		ax, ay := s.A.PxF()
		bx, by := s.B.PxF()
		n := int(math.Hypot(bx-ax, by-ay) / 40)
		for k := 0; k <= n; k++ {
			f := float64(k) / float64(n)
			l.add(ax+(bx-ax)*f, ay+(by-ay)*f, 46, lanternGlow, 0.32)
		}
	}
}

// at is the light at map point (x, y), bilinear between cell middles.
func (l *lightMap) at(x, y float64) [3]float64 {
	fx, fy := x/world.MaskCell-0.5, y/world.MaskCell-0.5
	i, j := int(math.Floor(fx)), int(math.Floor(fy))
	tx, ty := fx-float64(i), fy-float64(j)
	get := func(i, j int) [3]float32 {
		i, j = min(max(i, 0), world.MaskW-1), min(max(j, 0), world.MaskH-1)
		return l.v[j*world.MaskW+i]
	}
	a, b, c, d := get(i, j), get(i+1, j), get(i, j+1), get(i+1, j+1)
	var out [3]float64
	for k := range 3 {
		top := float64(a[k])*(1-tx) + float64(b[k])*tx
		bot := float64(c[k])*(1-tx) + float64(d[k])*tx
		out[k] = math.Min(LightMax, top*(1-ty)+bot*ty)
	}
	return out
}

// Light colours (multipliers of the paint).
var (
	lampGlow    = [3][3]float32{{0.95, 1, 1.1}, {0.95, 0.75, 1.15}, {1.2, 0.85, 0.45}}
	shopGlow    = [2][3]float32{{0.9, 1, 1.15}, {1.2, 0.95, 0.65}}
	lanternGlow = [3]float32{1.2, 0.7, 0.45}
	neonGlow    = [3]float32{1.2, 0.95, 0.4}
)

// mark is a painted road mark: a code per map pixel (marks.go codes).
type mark = uint8

const (
	markNone mark = iota
	markLane
	markEdge
	markZebra
	markBay
)

// roadMarks paints every road mark into a code per map pixel: the lanes'
// dashed centre lines, solid edge lines a little inside the kerbs of the
// lane streets, zebra crossings over the alley mouths and the bays of
// 機車海.
func roadMarks(w *world.World, c *cellLooks) []mark {
	ms := make([]mark, world.WorldW*world.WorldH)
	street := func(x, y int) bool {
		if x < 0 || y < 0 || x >= world.WorldW || y >= world.WorldH {
			return false
		}
		lk := c.at(x/world.MaskCell, y/world.MaskCell)
		return lk == lookOpen+uint8(world.ShapeStreet) || lk == lookOpen+uint8(world.ShapeRamp)
	}
	edgeLines(ms, c, street)
	for li := range w.Lanes {
		ln := &w.Lanes[li]
		for d := 0.0; d <= ln.Len; d += 0.5 {
			if math.Mod(d, 40) >= 22 {
				continue
			}
			p, _ := ln.At(d)
			px, py := p.PxF()
			for y := int(py - 1.5); y < int(py+1.5); y++ {
				for x := int(px - 1.5); x < int(px+1.5); x++ {
					if street(x, y) {
						ms[y*world.WorldW+x] = markLane
					}
				}
			}
		}
	}
	zebras(w, ms, c)
	bays(w, ms)
	return ms
}

// edgeLines marks the solid line EdgeLinePx inside a lane street's kerb:
// where the distance to closed ground along a row or a column is about
// EdgeLinePx. The distances come from runs of open cells counted once in
// each direction.
func edgeLines(ms []mark, c *cellLooks, street func(x, y int) bool) {
	W := world.MaskW
	run := openRuns(c)
	d := EdgeLinePx
	for y := range world.WorldH {
		for x := range world.WorldW {
			if !street(x, y) {
				continue
			}
			i, j := x/world.MaskCell, y/world.MaskCell
			fx, fy := x-i*world.MaskCell, y-j*world.MaskCell
			k := j*W + i
			dist := [4]int{int(run[0][k])*4 - fx, int(run[1][k])*4 - (3 - fx), int(run[2][k])*4 - fy, int(run[3][k])*4 - (3 - fy)}
			if min(dist[0], dist[1], dist[2], dist[3]) >= 2*(d+2) { // along a diagonal a row counts up to √2 times the distance
				continue
			}
			// Measured straight to the nearest closed cell, not along the
			// row or column: along a diagonal kerb the row and column
			// counts step with every cell and drew the line as a white
			// sawtooth; the true distance runs smoothly beside it.
			if e := closedDist(c, x, y, d+2); e >= float64(d)-0.5 && e < float64(d)+1.5 {
				ms[y*world.WorldW+x] = markEdge
			}
		}
	}
}

// closedDist is the distance from map pixel (x, y)'s centre to the
// nearest closed cell, looked for within reach px (reach+1 if none).
func closedDist(c *cellLooks, x, y, reach int) float64 {
	px, py := float64(x)+0.5, float64(y)+0.5
	best := float64(reach + 1)
	r := reach/world.MaskCell + 1
	i0, j0 := x/world.MaskCell, y/world.MaskCell
	for j := j0 - r; j <= j0+r; j++ {
		for i := i0 - r; i <= i0+r; i++ {
			if c.open(i, j) {
				continue
			}
			bx0, by0 := float64(i*world.MaskCell), float64(j*world.MaskCell)
			dx := max(bx0-px, 0, px-bx0-world.MaskCell)
			dy := max(by0-py, 0, py-by0-world.MaskCell)
			best = min(best, math.Hypot(dx, dy))
		}
	}
	return best
}

// openRuns counts, for every cell, the open cells from it to the first
// closed one: rightward, leftward, downward and upward, itself included.
func openRuns(c *cellLooks) [4][]int16 {
	W, H := world.MaskW, world.MaskH
	run := [4][]int16{make([]int16, W*H), make([]int16, W*H), make([]int16, W*H), make([]int16, W*H)} // right, left, down, up
	for j := range H {
		for i := W - 1; i >= 0; i-- {
			if c.open(i, j) {
				run[0][j*W+i] = 1
				if i+1 < W {
					run[0][j*W+i] += run[0][j*W+i+1]
				}
			}
		}
		for i := range W {
			if c.open(i, j) {
				run[1][j*W+i] = 1
				if i > 0 {
					run[1][j*W+i] += run[1][j*W+i-1]
				}
			}
		}
	}
	for i := range W {
		for j := H - 1; j >= 0; j-- {
			if c.open(i, j) {
				run[2][j*W+i] = 1
				if j+1 < H {
					run[2][j*W+i] += run[2][(j+1)*W+i]
				}
			}
		}
		for j := range H {
			if c.open(i, j) {
				run[3][j*W+i] = 1
				if j > 0 {
					run[3][j*W+i] += run[3][(j-1)*W+i]
				}
			}
		}
	}
	return run
}

// zebras marks a crossing over each alley's mouths where it meets a lane
// street: bars along the alley, across its whole width.
func zebras(w *world.World, ms []mark, c *cellLooks) {
	for i := range w.Shapes {
		s := &w.Shapes[i]
		if s.Kind != world.ShapeAlley {
			continue
		}
		x0, y0 := world.Pt{X: s.Rect.X0, Y: s.Rect.Y0}.PxF()
		x1, y1 := world.Pt{X: s.Rect.X1, Y: s.Rect.Y1}.PxF()
		ix0, iy0, ix1, iy1 := int(x0), int(y0), int(x1), int(y1)
		horiz := ix1-ix0 > iy1-iy0
		for _, end := range [2]int{0, 1} {
			var bx0, by0, bx1, by1 int
			switch {
			case horiz && end == 0:
				bx0, by0, bx1, by1 = ix0+2, iy0, ix0+2+ZebraPx, iy1
			case horiz:
				bx0, by0, bx1, by1 = ix1-2-ZebraPx, iy0, ix1-2, iy1
			case end == 0:
				bx0, by0, bx1, by1 = ix0, iy0+2, ix1, iy0+2+ZebraPx
			default:
				bx0, by0, bx1, by1 = ix0, iy1-2-ZebraPx, ix1, iy1-2
			}
			for y := by0; y < by1; y++ {
				for x := bx0; x < bx1; x++ {
					along := y
					if !horiz {
						along = x
					}
					if (along/5)%2 == 0 && c.at(x/world.MaskCell, y/world.MaskCell) == lookOpen+uint8(world.ShapeAlley) && !edgeCell(c, x, y) {
						ms[y*world.WorldW+x] = markZebra
					}
				}
			}
		}
	}
}

// edgeCell is whether map pixel (x, y) is within a px of closed ground.
func edgeCell(c *cellLooks, x, y int) bool {
	return !c.open((x-2)/world.MaskCell, y/world.MaskCell) || !c.open((x+2)/world.MaskCell, y/world.MaskCell) ||
		!c.open(x/world.MaskCell, (y-2)/world.MaskCell) || !c.open(x/world.MaskCell, (y+2)/world.MaskCell)
}

// bays marks the painted parking bays (PropKindBays): their outline and a
// line every 16 px.
func bays(w *world.World, ms []mark) {
	for i := range w.Props {
		p := &w.Props[i]
		if p.Kind != world.PropKindBays {
			continue
		}
		x0, y0, x1, y1 := footPx(p.Foot)
		for y := int(y0); y < int(y1); y++ {
			for x := int(x0); x < int(x1); x++ {
				if x < 0 || y < 0 || x >= world.WorldW || y >= world.WorldH {
					continue
				}
				if y == int(y0) || y == int(y1)-1 || (x-int(x0))%16 == 0 {
					ms[y*world.WorldW+x] = markBay
				}
			}
		}
	}
}

// markAt is the mark's paint at (x, y), if any.
func (g *ground) markAt(k world.ShapeKind, x, y int) (color.NRGBA, bool) {
	switch g.marks[y*world.WorldW+x] {
	case markLane:
		return laneLine, true
	case markEdge:
		return edgeLine, true
	case markZebra:
		return zebraCol, true
	case markBay:
		return bayLine, true
	}
	return color.NRGBA{}, false
}
