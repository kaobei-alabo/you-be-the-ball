package devdrive

import (
	"testing"
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/framework/gametest"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// runFrom is runWith with the fight clock starting at start (1:00, so the
// camps are up at once).
func runFrom(t *testing.T, start time.Duration, picks []kit.CharID, ds []Driver, n int, look func(p *rules.Picture, evs []rules.Event)) {
	t.Helper()
	names := make([]string, len(ds))
	for i := range names {
		names[i] = string(rune('a' + i))
	}
	r := gametest.NewRealtime[rules.Picture, rules.Input, rules.Event](t, rules.New(rules.Picks(picks...), rules.StartAt(start)),
		gametest.Setup(rules.Info.ID, names, 0))
	m := map[game.SeatID]Driver{}
	for i, d := range ds {
		m[game.SeatID(i)] = d
	}
	var p *rules.Picture
	for range n {
		evs := r.Step(Inputs(m, p))
		if err := rules.StateOf(r.Match).CheckSolid(); err != nil {
			t.Fatal(err)
		}
		pic := r.State
		p = &pic
		look(p, evs)
	}
}

// TestFlowReachesEveryCamp: from both respawns the flow field of every
// camp home is reachable, and walking it cell by cell gets there.
func TestFlowReachesEveryCamp(t *testing.T) {
	w := world.Get()
	for c := range w.Camps {
		f := flowTo(w.Camps[c].Home)
		for _, from := range w.Respawn {
			if n := pathLen(f, from); n <= 0 || n >= 1<<20 {
				t.Errorf("camp %d: %d steps from %v", c, n, from)
			}
		}
	}
}

// TestJunglerClearsCamps: a 會計 Jungler from 1:00 against a seat that
// stands at home walks into its half's camps and fells creatures there,
// clearing at least one camp, and the hard rule holds every frame.
func TestJunglerClearsCamps(t *testing.T) {
	kills, cleared := 0, 0
	runFrom(t, time.Minute, []kit.CharID{kit.CharAccount, kit.CharIntern}, []Driver{Jungler(1), Stand()}, 150*60,
		func(p *rules.Picture, evs []rules.Event) {
			for _, e := range evs {
				if e.K == rules.EvDeath && e.T == 2 && e.B == 1 { // a creature (sim.UnitCreature) felled by seat 0
					kills++
				}
				if e.K == rules.EvCamp && e.T == rules.CampCleared && e.A == 1 {
					cleared++
				}
			}
		})
	t.Logf("creatures felled %d, camps cleared %d", kills, cleared)
	if kills < 2 || cleared == 0 {
		t.Errorf("creatures felled %d, camps cleared %d", kills, cleared)
	}
}

// TestKiterResetsCamps: a Kiter opens a camp that chases and walks out of
// its leash, and the camp resets, more than once.
func TestKiterResetsCamps(t *testing.T) {
	resets, wakes := 0, 0
	runFrom(t, time.Minute, []kit.CharID{kit.CharMarketing, kit.CharIntern}, []Driver{Kiter(2), Stand()}, 90*60,
		func(p *rules.Picture, evs []rules.Event) {
			for _, e := range evs {
				if e.K == rules.EvCamp && e.T == rules.CampWake && e.A == 1 {
					wakes++
				}
				if e.K == rules.EvCamp && e.T == rules.CampReset {
					resets++
				}
			}
		})
	t.Logf("wakes %d, resets %d", wakes, resets)
	if wakes < 2 || resets < 2 {
		t.Errorf("wakes %d, resets %d: want the camp opened and kited into a reset twice", wakes, resets)
	}
}

// TestEveryJunglerClearsItsCopierAndClock: each of the 14 as a Jungler
// from 1:00, alone in the jungle, clears its half's copier, and every one
// but a support its clock too, within jungleClearMin minutes. It holds Attack against their boxes,
// whose reach is to the box edge, and its line abilities lock onto them,
// so no 社畜 stands beside a camp doing nothing (the M5 rules review).
func TestEveryJunglerClearsItsCopierAndClock(t *testing.T) {
	const jungleClearMin = 8
	for c := range kit.All() {
		ch := kit.CharID(c)
		if testing.Short() && c%4 != 1 {
			continue
		}
		t.Run(kit.Get(ch).Name, func(t *testing.T) {
			t.Parallel()
			cleared := map[int]bool{}
			other := kit.CharIntern
			if ch == other {
				other = kit.CharSecretary
			}
			wakes, resets := 0, 0
			runFrom(t, time.Minute, []kit.CharID{ch, other}, []Driver{Jungler(3), Stand()}, jungleClearMin*60*60,
				func(p *rules.Picture, evs []rules.Event) {
					for _, e := range evs {
						if e.K == rules.EvCamp && e.T == rules.CampCleared && e.A == 1 && !cleared[int(e.N)] {
							cleared[int(e.N)] = true
							t.Logf("camp %d cleared at %d s", e.N, p.Tick/60)
						}
						if e.K == rules.EvCamp && e.T == rules.CampWake && e.N == 6 {
							wakes++
						}
						if e.K == rules.EvCamp && (e.T == rules.CampReset || e.T == rules.CampSleep) && e.N == 6 {
							resets++
						}
					}
				})
			t.Logf("clock woken %d, reset or asleep %d", wakes, resets)
			// A support alone cannot outlast the clock's ring (秘書: 60 every
			// 4 s against her own small damage); map.md has the clock favour
			// whoever holds the plaza, not one 社畜 on its own.
			if !cleared[0] || !cleared[6] && kit.Get(ch).Role != kit.RoleSupport {
				t.Errorf("camps cleared %v: want the copier (0) and the clock (6)", cleared)
			}
		})
	}
}
