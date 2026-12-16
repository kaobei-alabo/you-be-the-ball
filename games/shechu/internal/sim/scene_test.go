package sim

import (
	"math"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// Fight scenes for the rule tests: a match with chosen 社畜 (seat 0 blue,
// seat 1 red, and so on), stepped into the fight, with units put where a
// test wants them through phys, as every move.

// fightT is a match of len(picks) seats under 輪流 with these picks, in
// the fight, its clock at start. It is a scene: no waves leave (a test
// places the minions it wants; wavesT turns the waves back on), and no
// 社畜 regenerates, so a rule's health numbers are exact (the
// regeneration tests turn it back on).
func fightT(t testing.TB, start kit.Sec, picks ...kit.CharID) *State {
	t.Helper()
	s := New(Config{Seats: len(picks), Team: alternate(len(picks)), Seed: 1, Picks: picks, StartAt: start})
	s.noWaves, s.noRegen = true, true
	toFight(t, s)
	return s
}

// centre is the middle of 宵夜圓環, far from every building's range.
var centre = world.PX(1280, 720)

// px is a point d px east and e px south of p.
func px(p world.Pt, d, e float64) world.Pt { return p.Add(world.PX(d, e)) }

// put places seat's 社畜 at p (which must be free: the test fails if phys
// moved it).
func put(t testing.TB, s *State, seat int, p world.Pt) {
	t.Helper()
	if got := teleport(s, seat, p); got != p {
		t.Fatalf("seat %d: placed at %v, want %v", seat, got, p)
	}
}

// hold steps s n ticks with the same keys and returns every event.
func hold(t testing.TB, s *State, in [6]Keys, n int) []Event {
	t.Helper()
	var evs []Event
	for range n {
		evs = append(evs, stepT(t, s, in)...)
	}
	return evs
}

// stepTo steps with in until cond holds, at most n ticks; it fails t if
// cond never does, and returns the events.
func stepTo(t testing.TB, s *State, in [6]Keys, n int, cond func() bool) []Event {
	t.Helper()
	var evs []Event
	for range n {
		if cond() {
			return evs
		}
		evs = append(evs, stepT(t, s, in)...)
	}
	if !cond() {
		t.Fatalf("tick %d: still not there after %d ticks", s.Tick, n)
	}
	return evs
}

// of is the events of kind k in evs.
func of(evs []Event, k EvKind) []Event {
	var out []Event
	for _, e := range evs {
		if e.K == k {
			out = append(out, e)
		}
	}
	return out
}

// near is whether a and b differ by at most 1e-6.
func near(a, b float64) bool { return math.Abs(a-b) <= 1e-6 }

// bldgOf is the index of team t's building of tier on lane (lane -1 for
// the 總公司).
func bldgOf(t testing.TB, team world.Team, tier world.Tier, lane int8) int {
	t.Helper()
	for i, b := range world.Get().Buildings {
		if b.Team == team && b.Tier == tier && (tier == world.TierHQ || b.Lane == lane) {
			return i
		}
	}
	t.Fatalf("no building of team %d tier %d lane %d", team, tier, lane)
	return -1
}

// beside is a free point for a 社畜 gap px outside building i's box, on
// the side that faces its lane, half way along it.
func beside(t testing.TB, s *State, i int, gap float64) world.Pt {
	t.Helper()
	b := world.Get().Buildings[i]
	c := boxCentre(b.Box)
	f := world.FootOf(world.KindHero)
	g := int32(gap*world.Sub) + f.HW
	var p world.Pt
	switch b.Face {
	case world.FaceNorth:
		p = world.Pt{X: c.X, Y: b.Box.Y0 - g}
	case world.FaceSouth:
		p = world.Pt{X: c.X, Y: b.Box.Y1 + g}
	case world.FaceEast:
		p = world.Pt{X: b.Box.X1 + g, Y: c.Y}
	default:
		p = world.Pt{X: b.Box.X0 - g, Y: c.Y}
	}
	if !s.Space.Free(world.LayerWalk, f, p) {
		t.Fatalf("building %d: %v beside it is not free", i, p)
	}
	return p
}

// addMinionT adds a minion of team t at p (on the lane nearest p), with
// its target set; p must be free on the MinionLane layer.
func addMinionT(t testing.TB, s *State, team world.Team, k world.BodyKind, p world.Pt, target UnitID) *Minion {
	t.Helper()
	if !s.Space.Free(world.LayerMinionLane, world.FootOf(k), p) {
		t.Fatalf("%v is not free for a minion", p)
	}
	id := s.AddMinion(team, nearestLane(p), k, p)
	m := &s.Minions[s.minionAt(id)]
	m.Target = target
	return m
}

// nearestLane is the lane whose line passes nearest p.
func nearestLane(p world.Pt) int8 {
	best, bd := int8(0), math.Inf(1)
	for i := range world.Get().Lanes {
		if _, off := world.Get().Lanes[i].Project(p); math.Abs(off) < bd {
			best, bd = int8(i), math.Abs(off)
		}
	}
	return best
}

// hitNow queues a hit and resolves it at once, as an area or a test of the
// pipeline would land one.
func hitNow(s *State, h Hit) []Event {
	s.queueHit(h)
	s.resolveHits()
	s.deaths()
	return s.takeEvents()
}

// checkUnits fails t on any unit with health out of [0, max] or NaN, and
// on minions out of id order (ids must be unique).
func checkUnits(t testing.TB, s *State) {
	t.Helper()
	for i := range s.NHeroes {
		h := &s.Heroes[i]
		if math.IsNaN(h.HP) || h.HP < 0 || h.HP > h.MaxHP || math.IsNaN(h.XP) {
			t.Fatalf("tick %d: seat %d HP %v of %v, XP %v", s.Tick, i, h.HP, h.MaxHP, h.XP)
		}
	}
	for i := range s.Minions {
		m := &s.Minions[i]
		if math.IsNaN(m.HP) || m.HP <= 0 || m.HP > m.MaxHP || i > 0 && s.Minions[i-1].ID >= m.ID {
			t.Fatalf("tick %d: minion %d (id %d) HP %v of %v", s.Tick, i, m.ID, m.HP, m.MaxHP)
		}
	}
	for i := range s.Bldg {
		if b := &s.Bldg[i]; math.IsNaN(b.HP) || b.HP < 0 || b.HP > b.MaxHP || b.Fallen != (b.HP == 0) {
			t.Fatalf("tick %d: building %d HP %v of %v, fallen %v", s.Tick, i, b.HP, b.MaxHP, b.Fallen)
		}
	}
	var seats [2]int // the top bar's kills are the result card's
	for i := range s.NHeroes {
		seats[s.Heroes[i].Team] += int(s.Heroes[i].Stats.Kills)
	}
	if seats != s.Kills {
		t.Fatalf("tick %d: team kills %v, but the seats' kills add up to %v", s.Tick, s.Kills, seats)
	}
}
