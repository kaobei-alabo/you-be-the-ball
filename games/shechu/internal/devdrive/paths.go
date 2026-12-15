package devdrive

import (
	"sync"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// Paths for the drivers that cross the jungle (Jungler, Kiter): a walk on
// the map needs more than "walk toward it", since the camps sit in
// clearings behind blocks. A flow field per goal is a breadth-first search
// over a coarse grid of the Walk mask (the one definition of what is
// solid): each cell knows its steps to the goal, and a driver walks toward
// the neighbouring cell with fewer. Drivers are not players and this is
// not the rules' business (the rules have no path-finding: architecture
// 4.4); it only gets scripted seats to the camps.

// flowCell is the grid's cell, px: under an alley's 64 px width, so every
// alley has a lane of open cells.
const flowCell = 16

const (
	flowW = world.WorldW / flowCell
	flowH = world.WorldH / flowCell
)

// flowOpen is whether a 社畜's foot fits at each cell's centre, clear of
// the camps' solid creatures too (the copier, the whiteboard and the clock
// stand on their spots as solid boxes while they live; a path through a
// spot would walk a driver into one and stop it there).
var flowOpen = sync.OnceValue(func() []bool {
	w := world.Get()
	f := world.FootOf(world.KindHero)
	out := make([]bool, flowW*flowH)
	for j := range flowH {
		for i := range flowW {
			b := f.Box(cellCentre(i, j))
			out[j*flowW+i] = w.Masks[world.LayerWalk].FreeBox(b) && !onSolidSpot(w, b)
		}
	}
	return out
})

// onSolidSpot is whether box b overlaps the spot of a camp's fixed
// creature.
func onSolidSpot(w *world.World, b world.Box) bool {
	for c := range w.Camps {
		for m, k := range w.Camps[c].Members {
			if !world.FixedKind(k) {
				continue
			}
			o := world.FootOf(k).Box(w.Camps[c].Spots[m])
			if b.X0 < o.X1 && o.X0 < b.X1 && b.Y0 < o.Y1 && o.Y0 < b.Y1 {
				return true
			}
		}
	}
	return false
}

// flows caches a field per goal cell; the fields never change.
var flows struct {
	sync.Mutex
	by map[int][]int32
}

// cellCentre is the centre of cell (i, j).
func cellCentre(i, j int) world.Pt {
	return world.PX(float64(i*flowCell+flowCell/2), float64(j*flowCell+flowCell/2))
}

// cellOf is the cell p is in.
func cellOf(p world.Pt) (int, int) {
	x, y := p.PxF()
	return max(0, min(int(x)/flowCell, flowW-1)), max(0, min(int(y)/flowCell, flowH-1))
}

// flowTo is the field of steps to the open cell nearest goal.
func flowTo(goal world.Pt) []int32 {
	gi, gj := nearestOpen(cellOf(goal))
	key := gj*flowW + gi
	flows.Lock()
	defer flows.Unlock()
	if f, ok := flows.by[key]; ok {
		return f
	}
	if flows.by == nil {
		flows.by = map[int][]int32{}
	}
	f := bfs(gi, gj)
	flows.by[key] = f
	return f
}

// nearestOpen is (i, j) or the nearest open cell to it on growing rings.
func nearestOpen(i, j int) (int, int) {
	open := flowOpen()
	for r := 0; r < 8; r++ {
		for dj := -r; dj <= r; dj++ {
			for di := -r; di <= r; di++ {
				x, y := i+di, j+dj
				if x >= 0 && y >= 0 && x < flowW && y < flowH && open[y*flowW+x] {
					return x, y
				}
			}
		}
	}
	return i, j
}

// steps8 are the eight neighbours; a diagonal needs both of its sides
// open, so a step never cuts a block's corner.
var steps8 = [8][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}, {1, 1}, {1, -1}, {-1, 1}, {-1, -1}}

// bfs is the field of steps from every open cell to (gi, gj), -1 where
// it cannot be reached.
func bfs(gi, gj int) []int32 {
	open := flowOpen()
	d := make([]int32, flowW*flowH)
	for k := range d {
		d[k] = -1
	}
	q := []int{gj*flowW + gi}
	d[q[0]] = 0
	for len(q) > 0 {
		c := q[0]
		q = q[1:]
		ci, cj := c%flowW, c/flowW
		for _, s := range steps8 {
			ni, nj := ci+s[0], cj+s[1]
			if !canStep(open, ci, cj, ni, nj) {
				continue
			}
			if n := nj*flowW + ni; d[n] < 0 {
				d[n] = d[c] + 1
				q = append(q, n)
			}
		}
	}
	return d
}

// canStep is whether a walk from cell (ci, cj) to its neighbour (ni, nj)
// stays on open cells.
func canStep(open []bool, ci, cj, ni, nj int) bool {
	in := func(i, j int) bool { return i >= 0 && j >= 0 && i < flowW && j < flowH && open[j*flowW+i] }
	return in(ni, nj) && in(ni, cj) && in(ci, nj)
}

// flowDir is the way to walk from at toward the goal of field f (0..7),
// or -1 when at is on the goal's cell or no way is known.
func flowDir(f []int32, at world.Pt) int {
	open := flowOpen()
	ci, cj := cellOf(at)
	here := f[cj*flowW+ci]
	if here == 0 {
		return -1
	}
	best, bi, bj := here, -1, -1
	if here < 0 {
		best = 1 << 30 // off the field (a foot between cells): step to any cell on it
	}
	for _, s := range steps8 {
		ni, nj := ci+s[0], cj+s[1]
		if ni < 0 || nj < 0 || ni >= flowW || nj >= flowH || !open[nj*flowW+ni] {
			continue
		}
		if v := f[nj*flowW+ni]; v >= 0 && v < best {
			best, bi, bj = v, ni, nj
		}
	}
	if bi < 0 {
		return -1
	}
	return dirToward(at, cellCentre(bi, bj))
}

// pathLen is the steps from at to the goal of field f, or a large number
// when at is not on it.
func pathLen(f []int32, at world.Pt) int32 {
	i, j := cellOf(at)
	if v := f[j*flowW+i]; v >= 0 {
		return v
	}
	return 1 << 20
}
