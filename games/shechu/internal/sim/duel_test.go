package sim

import (
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// Duels of two 社畜 with a naive driver, for the balance bench
// (balance_test.go, under its build tag) and for the seat-order test
// below, which runs with every test.

// allChars is the 14 社畜 in kit order.
func allChars() []kit.CharID {
	out := make([]kit.CharID, kit.NChars)
	for i := range out {
		out[i] = kit.CharID(i)
	}
	return out
}

// duelKeys is what a duelist holds: walk at the foe until in reach, attack
// held, and (if abil) every ability key on even ticks so each ready one is
// pressed (a 限時動態 marker is returned to at once: the driver is naive).
func duelKeys(s *State, i, foe int, tick int, abil bool) Keys {
	h, o := &s.Heroes[i], &s.Heroes[foe]
	k := KeyAttack
	if h.inPlay() && o.inPlay() && world.DistPx(h.Body.Pos(), o.Body.Pos()) > s.reach(h)-4 {
		k |= keysOf(dirToward(h.Body.Pos(), o.Body.Pos()))
	}
	if abil && tick%2 == 0 {
		k |= KeyAb1 | KeyAb2 | KeyAb3
	}
	return k
}

// duel runs a vs b (a on seat aSeat) at lvl, 140 px apart on the street
// through the centre; it returns the winner (-1 for none in 90 s, -2 for
// both falling on one tick) and the seconds it took.
func duel(t *testing.T, a, b kit.CharID, aSeat, lvl int, abil bool) (int, float64) {
	picks := []kit.CharID{a, b}
	if aSeat == 1 {
		picks = []kit.CharID{b, a}
	}
	s := sceneT(t, picks, at(-70, 0), at(70, 0))
	s.noRegen = false
	levelT(s, 0, lvl)
	levelT(s, 1, lvl)
	for tick := 0; tick < 90*TPS; tick++ {
		noRush(s, 0)
		noRush(s, 1)
		in := [6]Keys{duelKeys(s, 0, 1, tick, abil), duelKeys(s, 1, 0, tick, abil)}
		stepT(t, s, in)
		d0, d1 := s.Heroes[0].Dead, s.Heroes[1].Dead
		if d0 || d1 {
			secs := float64(tick+1) / TPS
			switch {
			case d0 && d1:
				return -2, secs
			case d0:
				return int(picks[1]), secs
			default:
				return int(picks[0]), secs
			}
		}
	}
	return -1, 90
}

// TestDuelsIgnoreTheSeat: every pair of the 14 at level 8, abilities on,
// comes out the same (winner and tick) in both seat orders: nothing of the
// same tick (strips, cleanses, decoys, chain halving, displacements)
// depends on which seat went first. Under -short, every fifth pair.
func TestDuelsIgnoreTheSeat(t *testing.T) {
	cs := allChars()
	n := 0
	for i, a := range cs {
		for _, b := range cs[i+1:] {
			if n++; testing.Short() && n%5 != 0 {
				continue
			}
			w0, s0 := duel(t, a, b, 0, 8, true)
			w1, s1 := duel(t, a, b, 1, 8, true)
			if w0 != w1 || s0 != s1 {
				t.Errorf("%s against %s: %d at %.2f s in one seat order, %d at %.2f s in the other",
					kit.Get(a).Name, kit.Get(b).Name, w0, s0, w1, s1)
			}
		}
	}
}
