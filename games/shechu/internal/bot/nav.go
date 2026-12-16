package bot

import (
	"math"
	"sync"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// Getting around. Along a lane a computer seat steers to a point a little
// ahead on the lane line, which stays inside the lane street (the minion
// corridor, free of every solid by world's own check). Off the lanes, near
// its base, it follows a flow field: a breadth-first search over a coarse
// grid of the Walk mask (the one definition of what is solid) toward its
// respawn point or a lane's gate, worked out once per process. Every step
// is still only an arrow key: the sim walks it, sliding along walls, and
// cannot let it into a solid; the search only keeps it from pushing into
// one for ever.

// flowCell is the grid's cell, px: under an alley's 64 px, so every alley
// has a lane of open cells.
const flowCell = 16

const (
	flowW = world.WorldW / flowCell
	flowH = world.WorldH / flowCell
)

// field is the steps from every cell to a goal, -1 where it cannot be
// reached.
type field []int16

// fields are the flow fields: home[t] toward team t's respawn point,
// gate[t][l] toward lane l's gate on t's side.
type fields struct {
	open []bool
	home [2]field
	gate [2][3]field
}

var theFields = sync.OnceValue(buildFields)

// Warm works out the map's paths and lane tables now (they are built once
// per process), so the first match step pays nothing for them.
func Warm() { theFields(); theGeo() }

func buildFields() *fields {
	w := world.Get()
	f := &fields{open: openCells(w)}
	q := make([]int32, 0, flowW*flowH)
	for t := range world.Team(2) {
		f.home[t] = f.bfs(w.Respawn[t], q)
		for l := range 3 {
			p, _ := w.Lanes[l].At(dOf(t, l, gateProg))
			f.gate[t][l] = f.bfs(p, q)
		}
	}
	return f
}

// openCells is whether a 社畜's foot fits at each cell's centre on the
// Walk mask, kept off the camps' fixed creatures (solid while they live)
// by their foot and a cell more.
func openCells(w *world.World) []bool {
	foot := world.FootOf(world.KindHero)
	out := make([]bool, flowW*flowH)
	for j := range flowH {
		for i := range flowW {
			b := foot.Box(cellCentre(i, j))
			out[j*flowW+i] = w.Masks[world.LayerWalk].FreeBox(b) && !nearSolidCreature(w, b)
		}
	}
	return out
}

// nearSolidCreature is whether box b comes within a cell of a camp's
// fixed creature's spot.
func nearSolidCreature(w *world.World, b world.Box) bool {
	const pad = flowCell * world.Sub
	for c := range w.Camps {
		for m, k := range w.Camps[c].Members {
			if !world.FixedKind(k) {
				continue
			}
			o := world.FootOf(k).Box(w.Camps[c].Spots[m])
			if b.X0 < o.X1+pad && o.X0-pad < b.X1 && b.Y0 < o.Y1+pad && o.Y0-pad < b.Y1 {
				return true
			}
		}
	}
	return false
}

// bfs is the field of steps to the open cell nearest goal; q is scratch.
func (f *fields) bfs(goal world.Pt, q []int32) field {
	d := make(field, flowW*flowH)
	for k := range d {
		d[k] = -1
	}
	gi, gj := f.nearestOpen(cellOf(goal))
	q = append(q[:0], int32(gj*flowW+gi))
	d[q[0]] = 0
	for h := 0; h < len(q); h++ {
		c := int(q[h])
		ci, cj := c%flowW, c/flowW
		for _, s := range steps8 {
			ni, nj := ci+s[0], cj+s[1]
			if n := nj*flowW + ni; f.canStep(ci, cj, ni, nj) && d[n] < 0 {
				d[n] = d[c] + 1
				q = append(q, int32(n))
			}
		}
	}
	return d
}

// steps8 are the eight neighbours, in dir order (east, counter-clockwise).
var steps8 = [8][2]int{{1, 0}, {1, -1}, {0, -1}, {-1, -1}, {-1, 0}, {-1, 1}, {0, 1}, {1, 1}}

// canStep is whether (ni, nj) is open and, for a diagonal, both sides too,
// so a path never cuts a block's corner.
func (f *fields) canStep(ci, cj, ni, nj int) bool {
	return f.isOpen(ni, nj) && f.isOpen(ni, cj) && f.isOpen(ci, nj)
}

func (f *fields) isOpen(i, j int) bool {
	return i >= 0 && j >= 0 && i < flowW && j < flowH && f.open[j*flowW+i]
}

// nearestOpen is (i, j) or the nearest open cell to it on growing rings.
func (f *fields) nearestOpen(i, j int) (int, int) {
	for r := range 8 {
		for dj := -r; dj <= r; dj++ {
			for di := -r; di <= r; di++ {
				if f.isOpen(i+di, j+dj) {
					return i + di, j + dj
				}
			}
		}
	}
	return i, j
}

// flowDir is the way (0..7) from at toward the goal of field d, or -1 on
// the goal's cell or off the field with no way on.
func (f *fields) flowDir(d field, at world.Pt) int {
	ci, cj := cellOf(at)
	here := d[cj*flowW+ci]
	if here == 0 {
		return -1
	}
	best, bk := int16(math.MaxInt16), -1
	if here > 0 {
		best = here
	}
	for k, s := range steps8 {
		ni, nj := ci+s[0], cj+s[1]
		if !f.isOpen(ni, nj) {
			continue
		}
		if v := d[nj*flowW+ni]; v >= 0 && v < best {
			best, bk = v, k
		}
	}
	if bk < 0 {
		return -1
	}
	return dirToward(at, cellCentre(ci+steps8[bk][0], cj+steps8[bk][1]))
}

// cellCentre is the centre of cell (i, j).
func cellCentre(i, j int) world.Pt {
	return world.PX(float64(i*flowCell+flowCell/2), float64(j*flowCell+flowCell/2))
}

// cellOf is the cell p is in, clamped to the map.
func cellOf(p world.Pt) (int, int) {
	return max(0, min(int(p.X/world.Sub)/flowCell, flowW-1)), max(0, min(int(p.Y/world.Sub)/flowCell, flowH-1))
}

// dirToward is the one of the 8 directions nearest the way from a to b
// (0 east, counter-clockwise as seen on screen), or -1 when a is b.
func dirToward(a, b world.Pt) int {
	if a == b {
		return -1
	}
	ang := math.Atan2(-float64(b.Y-a.Y), float64(b.X-a.X))
	return (int(math.Round(ang/(math.Pi/4))) + 8) % 8
}

// unit is direction d's step of n px.
func unit(d int, n float64) world.Pt {
	ang := float64(d) * math.Pi / 4
	return world.PX(math.Cos(ang)*n, -math.Sin(ang)*n)
}

// freeStep is whether a 社畜's foot fits probePx along d from at on the
// Walk mask (the static solids; the sim decides the rest).
func freeStep(at world.Pt, d int) bool {
	foot := world.FootOf(world.KindHero)
	return world.Get().Masks[world.LayerWalk].FreeBox(foot.Box(at.Add(unit(d, probePx))))
}

// slideOrder is how far from the wanted way a blocked step is tried, in
// turn: straight on, then a little and more to either side.
var slideOrder = [...]int{0, 1, -1, 2, -2, 3, -3}

// steer is the way from at toward goal that the walk mask lets it take:
// the nearest of the 8 ways, else the nearest free one beside it (sliding
// along a wall). -1 when at is the goal.
func steer(at, goal world.Pt) int {
	want := dirToward(at, goal)
	if want < 0 {
		return -1
	}
	for _, k := range slideOrder {
		if d := (want + k + 8) % 8; freeStep(at, d) {
			return d
		}
	}
	return want
}

// lineClear is whether a 社畜's foot can go straight from a to b on the
// Walk mask, sampled every 8 px: the abilities that carry their caster to
// the target need it (Ability.Line).
func lineClear(a, b world.Pt) bool {
	m := &world.Get().Masks[world.LayerWalk]
	foot := world.FootOf(world.KindHero)
	n := int(world.DistPx(a, b)/8) + 1
	for k := 1; k <= n; k++ {
		t := float64(k) / float64(n)
		p := world.Pt{X: a.X + int32(float64(b.X-a.X)*t), Y: a.Y + int32(float64(b.Y-a.Y)*t)}
		if !m.FreeBox(foot.Box(p)) {
			return false
		}
	}
	return true
}
