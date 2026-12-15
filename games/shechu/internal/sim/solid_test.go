package sim

import (
	"strings"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/phys"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// TestLongRandomPlay: 6 seats holding random keys (long walks, direction
// changes, Attack and every ability key) for minutes of play, over many
// seeds, with standing waves on every lane, so 社畜 fight minions, each
// other and the buildings, die and respawn; CheckSolid and the map edge
// are checked after every tick by stepT, and every unit's health and the
// minion ids by checkUnits. Budgets of architecture 8.2 (at least): 2
// seeds of 2 minutes under -short, 20 seeds of 20 minutes otherwise.
func TestLongRandomPlay(t *testing.T) {
	seeds, minutes := 20, 20.0
	if testing.Short() {
		seeds, minutes = 2, 2
	}
	for seed := range uint64(seeds) {
		s := newT(6, seed)
		k := newRandomKeys(seed)
		toFight(t, s)
		var far float64
		hits, deaths := 0, 0
		for range int(minutes * 60 * TPS) {
			if s.Phase != PhaseFight {
				break
			}
			evs := stepT(t, s, k.next(6))
			hits += len(of(evs, EvHit))
			deaths += len(of(evs, EvDeath))
			checkUnits(t, s)
			checkBands(t, s)
			for i := range 6 {
				h := &s.Heroes[i]
				far = max(far, world.DistPx(h.Body.Pos(), world.Get().Respawn[h.Team]))
			}
		}
		t.Logf("seed %d: farthest from home %.0f px, %d hits, %d deaths, %d minions standing", seed, far, hits, deaths, len(s.Minions))
		if hits == 0 || deaths == 0 {
			t.Errorf("seed %d: %d hits and %d deaths: nothing fought", seed, hits, deaths)
		}
	}
}

// assault is one scripted attempt to walk into a solid: start at the free
// point nearest from, hold dir for ticks.
type assault struct {
	name  string
	from  world.Pt
	dir   int8
	ticks int
}

// assaultsOn is the attempts on box b (centre c): from the free point
// nearest each of 8 spots 40 px outside its sides and corners, walk
// straight at c and slanted 45° either side of that, for 3 s. A lane
// building or a block is reachable only from its street sides, so many
// starts land on the same street; the walks then press against it from
// there, straight and diagonally into its corners.
func assaultsOn(s *State, name string, b world.Box, c world.Pt) []assault {
	f := world.FootOf(world.KindHero)
	out := 40 * int32(world.Sub)
	xs := [3]int32{b.X0 - out - f.HW, c.X, b.X1 + out + f.HW}
	ys := [3]int32{b.Y0 - out - f.HH, c.Y, b.Y1 + out + f.HH}
	var as []assault
	for _, y := range ys {
		for _, x := range xs {
			if x == c.X && y == c.Y {
				continue
			}
			p := s.Space.PlaceNear(world.LayerWalk, f, world.Pt{X: x, Y: y}, world.Pt{X: x, Y: y})
			d := dirToward(p, c)
			for _, k := range []int8{0, 1, 7} {
				as = append(as, assault{name: name, from: p, dir: (d + k) % 8, ticks: 3 * TPS})
			}
		}
	}
	return as
}

// centroid is the mean of a convex polygon's corners: a point inside it.
func centroid(ps []world.Pt) world.Pt {
	var x, y int64
	for _, p := range ps {
		x, y = x+int64(p.X), y+int64(p.Y)
	}
	return world.Pt{X: int32(x / int64(len(ps))), Y: int32(y / int64(len(ps)))}
}

// TestNoWayIntoBuildings: every building box, attacked from every side and
// corner at walking speed, straight and diagonally; the 社畜 slides along
// it and never overlaps it.
func TestNoWayIntoBuildings(t *testing.T) {
	w := world.Get()
	for i := range w.Buildings {
		b := &w.Buildings[i]
		pressed := 0
		c := world.Pt{X: (b.Box.X0 + b.Box.X1) / 2, Y: (b.Box.Y0 + b.Box.Y1) / 2}
		for _, a := range assaultsOn(newT(2, 1), b.Name, b.Box, c) {
			if attack(t, a, b.Box, func(foot world.Box) bool { return overlap(foot, b.Box) }) {
				pressed++
			}
		}
		t.Logf("%s (%d): %d of 24 walks touched it", b.Name, i, pressed)
		if pressed < 6 {
			t.Errorf("%s (%d): only %d of 24 walks reached it", b.Name, i, pressed)
		}
	}
}

// TestNoWayIntoBlocks: a spread of city blocks (every 7th lot, every 23rd
// under -short), attacked the same way; no foot or path ever covers a
// point inside the block, and CheckSolid holds every tick.
func TestNoWayIntoBlocks(t *testing.T) {
	w := world.Get()
	step := 7
	if testing.Short() {
		step = 23
	}
	n, pressed := 0, 0
	for i := 0; i < len(w.Lots); i += step {
		l := &w.Lots[i]
		c := centroid(l.Poly)
		for _, a := range assaultsOn(newT(2, 1), "lot", l.Bounds, c) {
			if attack(t, a, l.Bounds, func(foot world.Box) bool { return foot.Contains(c) }) {
				pressed++
			}
		}
		n++
	}
	t.Logf("%d blocks attacked; %d of %d walks touched them", n, pressed, 24*n)
	if pressed < 6*n {
		t.Errorf("only %d of %d walks reached their block", pressed, 24*n)
	}
}

// TestNobodyLeavesTheMap: from each respawn, walk 40 s each way into the
// map's edges and corners; stepT fails on any foot past the border.
func TestNobodyLeavesTheMap(t *testing.T) {
	for d := range int8(8) {
		s := newT(2, 1)
		toFight(t, s)
		for range 40 * TPS {
			stepT(t, s, [6]Keys{keysOf(d), mirrorKeys(keysOf(d))})
		}
	}
}

// attack runs one assault in a 2-seat match: seat 0 is put near a.from
// (phys finds the nearest free point) and holds a.dir; inside reports a
// foot that breaks the rule for this target.
// It reports whether the foot came within 4 px of target at some tick: the
// walk really pressed against it or slid along it.
func attack(t *testing.T, a assault, target world.Box, inside func(foot world.Box) bool) bool {
	t.Helper()
	s := newT(2, 1)
	toFight(t, s)
	start := teleport(s, 0, a.from)
	h := &s.Heroes[0]
	f := world.FootOf(world.KindHero)
	reach := 4 * int32(world.Sub)
	near := world.Box{X0: target.X0 - reach, Y0: target.Y0 - reach, X1: target.X1 + reach, Y1: target.Y1 + reach}
	touched := false
	for range a.ticks {
		stepT(t, s, [6]Keys{keysOf(a.dir)})
		if fb := f.Box(h.Body.Pos()); inside(fb) {
			t.Fatalf("%s: from %v walking %d, tick %d: foot %v is inside", a.name, start, a.dir, s.Tick, fb)
		}
		// The swept box of the tick must not touch it either.
		lo, hi := h.Body.Last(), h.Body.Pos()
		hull := world.Box{X0: min(lo.X, hi.X) - f.HW, Y0: min(lo.Y, hi.Y) - f.HH, X1: max(lo.X, hi.X) + f.HW, Y1: max(lo.Y, hi.Y) + f.HH}
		if inside(hull) {
			t.Fatalf("%s: from %v walking %d, tick %d: path %v→%v crosses it", a.name, start, a.dir, s.Tick, lo, hi)
		}
		touched = touched || overlap(f.Box(h.Body.Pos()), near)
	}
	return touched
}

// overlap is whether two half-open boxes share area (touching is not).
func overlap(a, b world.Box) bool {
	return a.X0 < b.X1 && b.X0 < a.X1 && a.Y0 < b.Y1 && b.Y0 < a.Y1
}

// TestCheckSolidCatchesABodyInASolid: the check is not vacuous. A dynamic
// box turned on over a standing 社畜 (the copier's box, say) makes it fail
// and name the unit.
func TestCheckSolidCatchesABodyInASolid(t *testing.T) {
	s := newT(2, 1)
	toFight(t, s)
	p := s.Heroes[1].Body.Pos()
	s.Space.SetDynamic(0, world.FootOf(world.KindCopier).Box(p), true)
	err := s.CheckSolid()
	if err == nil || !strings.Contains(err.Error(), "unit 2 ") {
		t.Fatalf("CheckSolid = %v, want unit 2 inside a box", err)
	}
	s.Space.SetDynamic(0, world.Box{}, false)
	if err := s.CheckSolid(); err != nil {
		t.Fatal(err)
	}
}

// TestCheckSolidCatchesAWrongLayer: a minion on the Walk layer is free in
// every sense phys can check, yet free to leave its band for the alleys;
// CheckSolid must name it (the ghost hunter's canary: minions spawned on
// LayerWalk passed every -short test). A 社畜 on the minions' layer is
// caught the same way.
func TestCheckSolidCatchesAWrongLayer(t *testing.T) {
	for _, c := range []struct {
		name string
		kind world.BodyKind
		hero bool
		bad  world.Layer
	}{
		{"派遣人員 on Walk", world.KindDispatch, false, world.LayerWalk},
		{"工讀生 on Walk", world.KindTemp, false, world.LayerWalk},
		{"社畜 on MinionLane", world.KindHero, true, world.LayerMinionLane},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := newT(2, 1)
			toFight(t, s)
			var b *phys.Body
			if c.hero {
				b = &s.Heroes[0].Body
			} else {
				at := world.Get().WaveSlots[world.TeamBlue][world.LaneMid][0]
				s.AddMinion(world.TeamBlue, world.LaneMid, c.kind, at)
				b = &s.Minions[len(s.Minions)-1].Body
			}
			if err := s.CheckSolid(); err != nil {
				t.Fatalf("before: %v", err)
			}
			s.Space.Spawn(b, c.kind, c.bad, b.Pos(), s.Tick)
			if err := s.CheckSolid(); err == nil || !strings.Contains(err.Error(), "layer") {
				t.Fatalf("CheckSolid = %v, want the wrong layer named", err)
			}
		})
	}
}
