package phys

import (
	"math"
	"math/rand/v2"
	"sync"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// grid is a hand-made ground for tests: the same 640 x 360 cells of 4 px
// as the real masks, one bool per cell, set when open. Its FreeBox follows
// the documented rule of world.Mask.FreeBox: no closed cell overlaps the
// box. It is written plainly, with no bits, so it can serve as an oracle.
type grid struct {
	open [2][world.MaskH][world.MaskW]bool
	once [2]sync.Once
	sat  [2]*[world.MaskH + 1][world.MaskW + 1]int32
}

const cellSub = world.MaskCell * world.Sub // one cell in 1/16 px

// FreeBox is whether no closed cell of layer l overlaps b. Cells off the
// map are closed. It counts closed cells with the summed-area table, so a
// hull of any size costs the same.
func (g *grid) FreeBox(l world.Layer, b world.Box) bool {
	if b.X1 <= b.X0 || b.Y1 <= b.Y0 {
		return true
	}
	i0, i1 := floorDiv(b.X0, cellSub), floorDiv(b.X1-1, cellSub)
	j0, j1 := floorDiv(b.Y0, cellSub), floorDiv(b.Y1-1, cellSub)
	if i0 < 0 || j0 < 0 || i1 >= world.MaskW || j1 >= world.MaskH {
		return false
	}
	t := g.table(l)
	return t[j1+1][i1+1]-t[j0][i1+1]-t[j1+1][i0]+t[j0][i0] == 0
}

// slowFreeBox is FreeBox cell by cell, to test the table against.
func (g *grid) slowFreeBox(l world.Layer, b world.Box) bool {
	if b.X1 <= b.X0 || b.Y1 <= b.Y0 {
		return true
	}
	i0, i1 := floorDiv(b.X0, cellSub), floorDiv(b.X1-1, cellSub)
	j0, j1 := floorDiv(b.Y0, cellSub), floorDiv(b.Y1-1, cellSub)
	if i0 < 0 || j0 < 0 || i1 >= world.MaskW || j1 >= world.MaskH {
		return false
	}
	for j := j0; j <= j1; j++ {
		for i := i0; i <= i1; i++ {
			if !g.open[l][j][i] {
				return false
			}
		}
	}
	return true
}

func floorDiv(a, b int32) int32 {
	q := a / b
	if a%b != 0 && (a < 0) != (b < 0) {
		q--
	}
	return q
}

// bruteFree is a second, independent oracle: it counts the closed cells
// under the box with a summed-area table, finding the cell range with float
// pixel geometry rather than integer cell indexes. Property tests judge
// phys with it, so a slip in the index maths of grid.FreeBox (or of phys)
// cannot hide a ghost, and a 1000 px hull costs four lookups.
func (g *grid) bruteFree(l world.Layer, b world.Box) bool {
	x0, y0 := float64(b.X0)/world.Sub, float64(b.Y0)/world.Sub
	x1, y1 := float64(b.X1)/world.Sub, float64(b.Y1)/world.Sub
	if x1 <= x0 || y1 <= y0 {
		return true
	}
	if x0 < 0 || y0 < 0 || x1 > world.WorldW || y1 > world.WorldH {
		return false
	}
	// Cells [4i, 4i+4) overlapping [x0, x1): from floor(x0/4) to ceil(x1/4)-1.
	i0, i1 := int(math.Floor(x0/4)), int(math.Ceil(x1/4))
	j0, j1 := int(math.Floor(y0/4)), int(math.Ceil(y1/4))
	t := g.table(l)
	return t[j1][i1]-t[j0][i1]-t[j1][i0]+t[j0][i0] == 0
}

// footFree is bruteFree for foot f standing at p. A p far off the map
// would overflow the foot's box into nonsense, so it is closed first, as
// everything off the map is.
func (g *grid) footFree(l world.Layer, f world.Foot, p world.Pt) bool {
	if p.X < 0 || p.Y < 0 || p.X > world.WorldW*world.Sub || p.Y > world.WorldH*world.Sub {
		return false
	}
	return g.bruteFree(l, f.Box(p))
}

// table is the summed-area table of closed cells of layer l: t[j][i] is
// the count in rows < j and columns < i. It is built on first use, so a
// grid must not change after its first query.
func (g *grid) table(l world.Layer) *[world.MaskH + 1][world.MaskW + 1]int32 {
	g.once[l].Do(func() {
		t := new([world.MaskH + 1][world.MaskW + 1]int32)
		for j := range world.MaskH {
			for i := range world.MaskW {
				c := int32(0)
				if !g.open[l][j][i] {
					c = 1
				}
				t[j+1][i+1] = t[j][i+1] + t[j+1][i] - t[j][i] + c
			}
		}
		g.sat[l] = t
	})
	return g.sat[l]
}

// openPx opens, on both layers, every cell lying wholly in the pixel
// rectangle [x0, x1) x [y0, y1).
func (g *grid) openPx(x0, y0, x1, y1 float64) {
	g.cells(x0, y0, x1, y1, true)
}

// closePx closes, on both layers, every cell the rectangle touches at all.
func (g *grid) closePx(x0, y0, x1, y1 float64) {
	g.cells(x0, y0, x1, y1, false)
}

func (g *grid) cells(x0, y0, x1, y1 float64, open bool) {
	for j := range world.MaskH {
		cy := float64(j * 4)
		for i := range world.MaskW {
			cx := float64(i * 4)
			inside := cx >= x0 && cx+4 <= x1 && cy >= y0 && cy+4 <= y1
			touch := cx < x1 && x0 < cx+4 && cy < y1 && y0 < cy+4
			if open && inside {
				g.open[0][j][i], g.open[1][j][i] = true, true
			}
			if !open && touch {
				g.open[0][j][i], g.open[1][j][i] = false, false
			}
		}
	}
}

// openBand opens every cell whose four corners lie within hw px of the
// segment a-b: a diagonal street with a stair-stepped kerb, like the
// real map's 宵夜街 and ramps.
func (g *grid) openBand(ax, ay, bx, by, hw float64) {
	for j := range world.MaskH {
		for i := range world.MaskW {
			ok := true
			for _, c := range [4][2]float64{{0, 0}, {4, 0}, {0, 4}, {4, 4}} {
				if segDist(float64(i*4)+c[0], float64(j*4)+c[1], ax, ay, bx, by) > hw {
					ok = false
					break
				}
			}
			if ok {
				g.open[0][j][i], g.open[1][j][i] = true, true
			}
		}
	}
}

func segDist(x, y, ax, ay, bx, by float64) float64 {
	dx, dy := bx-ax, by-ay
	t := ((x-ax)*dx + (y-ay)*dy) / (dx*dx + dy*dy)
	t = max(0, min(1, t))
	return math.Hypot(x-ax-t*dx, y-ay-t*dy)
}

// symmetrize closes every cell whose mirror twin is closed, so the grid is
// exactly point-symmetric about the map's centre, as the real map is.
func (g *grid) symmetrize() {
	for l := range 2 {
		for j := range world.MaskH {
			for i := range world.MaskW {
				t := g.open[l][world.MaskH-1-j][world.MaskW-1-i]
				g.open[l][j][i] = g.open[l][j][i] && t
			}
		}
	}
}

// narrowLane closes MinionLane outside the given horizontal corridors
// (pixel rows [y0, y1)), so the two layers differ and MinionLane ⊂ Walk, as
// in the real map.
func (g *grid) narrowLane(bands ...[2]int) {
	for j := range world.MaskH {
		keep := false
		for _, b := range bands {
			keep = keep || (j*4 >= b[0] && (j+1)*4 <= b[1])
		}
		if keep {
			continue
		}
		for i := range world.MaskW {
			g.open[1][j][i] = false
		}
	}
}

// randGrid is a random world: the open map inside the 96 px border, then
// blocks of every size, thin walls one cell and one pixel wide, diagonal
// streets cut through solid blocks, and a lane corridor. Positions are
// not aligned to cells, so the conservative rounding of the masks is
// exercised. With mirror set it is made point-symmetric.
func randGrid(seed uint64, mirror bool) *grid {
	r := rand.New(rand.NewPCG(seed, 0x9e3779b9))
	g := &grid{}
	g.openPx(world.Border, world.Border, world.WorldW-world.Border, world.WorldH-world.Border)
	for range 6 + r.IntN(10) { // blocks
		x, y := 96+r.Float64()*2300, 96+r.Float64()*1250
		g.closePx(x, y, x+4+r.Float64()*300, y+4+r.Float64()*200)
	}
	for range 10 + r.IntN(10) { // thin walls: 1 px to 4 px thick, up to 400 px long
		x, y, w, n := 96+r.Float64()*2300, 96+r.Float64()*1250, 1+r.Float64()*3, 20+r.Float64()*400
		if r.IntN(2) == 0 {
			g.closePx(x, y, x+w, y+n)
		} else {
			g.closePx(x, y, x+n, y+w)
		}
	}
	for range 2 { // a solid block with a diagonal street through it
		x, y := 200+r.Float64()*1900, 200+r.Float64()*900
		g.closePx(x, y, x+300, y+300)
		g.openBand(x, y+300*r.Float64(), x+300, y+300*r.Float64(), 20+r.Float64()*30)
	}
	for range 3 { // a few free-standing small posts
		x, y := 96+r.Float64()*2300, 96+r.Float64()*1250
		g.closePx(x, y, x+r.Float64()*12, y+r.Float64()*12)
	}
	ly, lh := 100+r.IntN(900), 120+r.IntN(80) // a corridor and its mirror twin
	g.narrowLane([2]int{ly, ly + lh}, [2]int{world.WorldH - ly - lh, world.WorldH - ly})
	if mirror {
		g.symmetrize()
	}
	return g
}

var (
	gridMu    sync.Mutex
	gridCache = map[uint64]*grid{}
)

// cachedGrid is randGrid(seed, true) kept for reuse: fuzz inputs pick one
// of a few worlds, and building one takes milliseconds.
func cachedGrid(seed uint64) *grid {
	gridMu.Lock()
	defer gridMu.Unlock()
	if g, ok := gridCache[seed]; ok {
		return g
	}
	g := randGrid(seed, true)
	gridCache[seed] = g
	return g
}

// nearWall is a random point within 32 px of a closed cell next to an open
// one, at 1/16 px precision: where the hard rule is most at risk.
func (g *grid) nearWall(r *rand.Rand, l world.Layer) world.Pt {
	for range 10_000_000 {
		i, j := 1+r.IntN(world.MaskW-2), 1+r.IntN(world.MaskH-2)
		if g.open[l][j][i] && (!g.open[l][j][i-1] || !g.open[l][j][i+1] || !g.open[l][j-1][i] || !g.open[l][j+1][i]) {
			x := int32(i*cellSub) + r.Int32N(64*world.Sub) - 32*world.Sub
			y := int32(j*cellSub) + r.Int32N(64*world.Sub) - 32*world.Sub
			return world.Pt{X: x, Y: y}
		}
	}
	panic("test grid: no wall next to open ground")
}

// freeNearWall is nearWall retried until the foot there is free.
func (g *grid) freeNearWall(r *rand.Rand, l world.Layer, f world.Foot) world.Pt {
	for range 1_000_000 {
		if p := g.nearWall(r, l); g.footFree(l, f, p) {
			return p
		}
	}
	panic("test grid: no free spot near a wall")
}

// feetUnderTest are the distinct feet of the one table.
var feetUnderTest = []world.Foot{
	world.FootOf(world.KindHero), world.FootOf(world.KindNote),
	world.FootOf(world.KindBoard), world.FootOf(world.KindCopier), world.FootOf(world.KindClock),
}

// TestTheFakeAgreesWithItself: the grid's table, its plain cell loop and
// its float oracle give the same answer for random boxes of every size,
// so the oracle the property tests trust is itself checked.
func TestTheFakeAgreesWithItself(t *testing.T) {
	g := cachedGrid(0)
	r := rand.New(rand.NewPCG(13, 14))
	for range 20000 {
		x, y := r.Int32N((world.WorldW+40)*world.Sub)-20*world.Sub, r.Int32N((world.WorldH+40)*world.Sub)-20*world.Sub
		w, h := r.Int32N(300*world.Sub), r.Int32N(100*world.Sub)
		if r.IntN(2) == 0 {
			w, h = r.Int32N(30*world.Sub), r.Int32N(30*world.Sub)
		}
		b := world.Box{X0: x, Y0: y, X1: x + w, Y1: y + h}
		l := world.Layer(r.IntN(2))
		if a, s, o := g.FreeBox(l, b), g.slowFreeBox(l, b), g.bruteFree(l, b); a != s || a != o {
			t.Fatalf("box %v layer %d: table %v, loop %v, oracle %v", b, l, a, s, o)
		}
	}
}
