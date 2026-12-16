package sim

import (
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// Helpers of the ability tests: scenes on the free east-west street
// through 宵夜圓環 (free 344 px either way of the centre, far from every
// building's range), casts by key presses as a player makes them.

// at is the point dx px east and dy px south of the centre.
func at(dx, dy float64) world.Pt { return px(centre, dx, dy) }

// sceneT is fightT with seat i put at spots[i] (seats beyond spots stay
// at their respawn, far away). An odd cast gets a 秘書 to make the seats
// even; she stands at her respawn and presses nothing (she has no aura).
func sceneT(t testing.TB, picks []kit.CharID, spots ...world.Pt) *State {
	t.Helper()
	if len(picks)%2 == 1 {
		picks = append(append([]kit.CharID(nil), picks...), kit.CharSecretary)
	}
	s := fightT(t, 0, picks...)
	for i, p := range spots {
		put(t, s, i, p)
	}
	return s
}

// levelT raises seat's 社畜 to lvl as XP would (its health grows too).
func levelT(s *State, seat, lvl int) {
	h := &s.Heroes[seat]
	if need := float64(kit.XPCum[lvl-1]); h.XP < need {
		s.giveXP(h, need-h.XP)
	}
	s.takeEvents()
}

// castT presses seat's ability slot for one tick (the others hold hold)
// and returns the tick's events; the key is let go on the next step.
func castT(t testing.TB, s *State, seat int, slot int8, hold [6]Keys) []Event {
	t.Helper()
	in := hold
	in[seat] |= abKeys[slot]
	return stepT(t, s, in)
}

// cast0 is castT with nobody holding anything else.
func cast0(t testing.TB, s *State, seat int, slot int8) []Event {
	t.Helper()
	return castT(t, s, seat, slot, [6]Keys{})
}

// waitT steps n ticks holding nothing and returns the events.
func waitT(t testing.TB, s *State, n int) []Event {
	t.Helper()
	return hold(t, s, [6]Keys{}, n)
}

// statusT is the first status of kind k on c, failing t if there is none.
func statusT(t testing.TB, c *Core, k SK) Status {
	t.Helper()
	i := c.St.find(k)
	if i < 0 {
		t.Fatalf("unit %d has no status %d (has %v)", c.ID, k, c.St.A[:c.St.N])
	}
	return c.St.A[i]
}

// wantPos fails t unless seat stands exactly at p.
func wantPos(t testing.TB, s *State, seat int, p world.Pt) {
	t.Helper()
	if got := s.Heroes[seat].Body.Pos(); got != p {
		gx, gy := got.PxF()
		wx, wy := p.PxF()
		t.Fatalf("tick %d: seat %d at (%.2f, %.2f), want (%.2f, %.2f)", s.Tick, seat, gx, gy, wx, wy)
	}
}

// wantHP fails t unless the unit's health is hp.
func wantHP(t testing.TB, c *Core, hp float64) {
	t.Helper()
	if !near(c.HP, hp) {
		t.Fatalf("unit %d: HP %v, want %v", c.ID, c.HP, hp)
	}
}

// wantCD fails t unless seat's slot cooldown is n ticks.
func wantCD(t testing.TB, s *State, seat int, slot int8, n int32) {
	t.Helper()
	if got := s.Heroes[seat].CD[slot]; got != n {
		t.Fatalf("tick %d: seat %d slot %d cooldown %d, want %d", s.Tick, seat, slot, got, n)
	}
}

// casts is the EvCast events of evs.
func casts(evs []Event) []Event { return of(evs, EvCast) }

// Short names of the 社畜 for the scenes.
const (
	mgr = kit.CharManager
	svc = kit.CharService
	sal = kit.CharSales
	gen = kit.CharGeneral
	itn = kit.CharIntern
	aud = kit.CharAuditor
	eng = kit.CharEngineer
	acc = kit.CharAccount
	dsg = kit.CharDesigner
	hr  = kit.CharHR
	pm  = kit.CharPM
	lgl = kit.CharLegal
	mkt = kit.CharMarketing
	sec = kit.CharSecretary
)

// noRush keeps 趕打卡 off seat's 社畜 (as if it had just been hurt), so a
// speed test reads the ability alone. East of the centre is red's half,
// west of it blue's.
func noRush(s *State, seat int) { s.Heroes[seat].Hurt = 1 << 30 }
