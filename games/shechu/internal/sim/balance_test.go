//go:build balance

package sim

// The balance bench (not part of the normal test run): duels of the six
// melee 社畜 at levels 1, 3 and 8, with and without abilities, in both
// seat orders, and three level-8 attackers pushing the red 總公司 before
// and after 15:00. The drivers are naive (walk at the foe, hold attack,
// press every ready ability), so the numbers are a playtest's first
// guess, for comparing one kit change with the next. Run with
//
//	go test -tags balance -run 'TestBalance' -v ./games/shechu/internal/sim
//
// (the rules review of M3 wrote the first version as a probe.)

import (
	"fmt"
	"strings"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

var duelSix = []kit.CharID{mgr, svc, sal, gen, itn, aud}

// duelKeys is what a duelist holds: walk at the foe until in reach, attack
// held, and (if abil) every ability key on even ticks so each ready one is
// pressed.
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

// duel runs a vs b (a on seat aSeat) at lvl; returns the winner char
// (or -1 for none in limit) and seconds.
func duel(t *testing.T, a, b kit.CharID, aSeat, lvl int, abil bool) (int, float64) {
	picks := []kit.CharID{a, b}
	if aSeat == 1 {
		picks = []kit.CharID{b, a}
	}
	s := sceneT(t, picks, at(-70, 0), at(70, 0))
	s.noRegen = false
	noRush(s, 0)
	noRush(s, 1)
	levelT(s, 0, lvl)
	levelT(s, 1, lvl)
	for tick := 0; tick < 90*TPS; tick++ {
		in := [6]Keys{duelKeys(s, 0, 1, tick, abil), duelKeys(s, 1, 0, tick, abil)}
		stepT(t, s, in)
		noRush(s, 0)
		noRush(s, 1)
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

func TestBalanceDuels(t *testing.T) {
	for _, abil := range []bool{false, true} {
		for _, lvl := range []int{1, 3, 8} {
			var sb strings.Builder
			wins := map[kit.CharID]int{}
			fmt.Fprintf(&sb, "abilities=%v level %d (row beats column? time s, two seat orders)\n", abil, lvl)
			for _, a := range duelSix {
				fmt.Fprintf(&sb, "%-4s", kit.Get(a).Name)
				for _, b := range duelSix {
					if a == b {
						fmt.Fprintf(&sb, " %14s", "-")
						continue
					}
					cell := ""
					for seat := 0; seat < 2; seat++ {
						w, secs := duel(t, a, b, seat, lvl, abil)
						mark := "L"
						switch w {
						case int(a):
							mark = "W"
							wins[a]++
						case -1:
							mark = "-"
						case -2:
							mark = "="
						}
						cell += fmt.Sprintf("%s%4.1f ", mark, secs)
					}
					fmt.Fprintf(&sb, " %14s", cell)
				}
				sb.WriteString("\n")
			}
			for _, a := range duelSix {
				fmt.Fprintf(&sb, "%s wins %d/10  ", kit.Get(a).Name, wins[a])
			}
			t.Log("\n" + sb.String())
		}
	}
}

// pushHQ: three blue level-8 社畜 at the red 總公司 door with both teams'
// waves running; red 社畜 are kept off the map. Blue respawns are put back
// at the door at once (generous to the attackers). Returns HQ HP left
// after secs, or the second it fell.
func pushHQ(t *testing.T, start kit.Sec, picks []kit.CharID, abil bool, secs int) (float64, float64) {
	all := []kit.CharID{picks[0], kit.CharEngineer, picks[1], kit.CharAccount, picks[2], kit.CharDesigner}
	s := fightT(t, start, all...)
	s.noWaves, s.noRegen = false, false
	hq := world.HQ(world.TeamRed)
	// open the 總公司 before 15:00: the mid lane's 營業所 and 分公司 have fallen.
	if start < LastTrain {
		for i, b := range world.Get().Buildings {
			if b.Team == world.TeamRed && b.Lane == 1 {
				s.Bldg[i].Fallen, s.Bldg[i].HP = true, 0
			}
		}
		s.unlocks()
	}
	for i := 1; i < 6; i += 2 {
		h := &s.Heroes[i]
		s.leavePlay(h)
		s.Space.Despawn(&h.Body)
		h.Dead, h.Respawn = true, 1<<30
	}
	door := beside(t, s, hq, 20)
	spots := []world.Pt{door, px(door, -30, 0), px(door, 30, 0)}
	for k := 0; k < 3; k++ {
		levelT(s, 2*k, 8)
		teleport(s, 2*k, spots[k])
	}
	box := world.Get().Buildings[hq].Box
	c := boxCentre(box)
	for tick := 0; tick < secs*TPS; tick++ {
		var in [6]Keys
		for k := 0; k < 3; k++ {
			h := &s.Heroes[2*k]
			if !h.inPlay() {
				continue
			}
			key := KeyAttack
			if boxDist(h.Body.Pos(), box) > s.reach(h)-2 {
				key |= keysOf(dirToward(h.Body.Pos(), c))
			}
			if abil && tick%2 == 0 {
				key |= KeyAb1 | KeyAb2 | KeyAb3
			}
			in[2*k] = key
		}
		stepT(t, s, in)
		if s.Bldg[hq].Fallen || s.Phase != PhaseFight {
			return 0, float64(tick) / TPS
		}
		for k := 0; k < 3; k++ {
			h := &s.Heroes[2*k]
			if h.inPlay() && boxDist(h.Body.Pos(), box) > 400 {
				teleport(s, 2*k, s.Space.PlaceNear(world.LayerWalk, heroFoot, spots[k], spots[k]))
			}
		}
	}
	return s.Bldg[hq].HP, -1
}

func TestBalanceHQPush(t *testing.T) {
	teams := map[string][]kit.CharID{
		"總務 實習生 業務": {gen, itn, sal},
		"主管 客服 稽核":  {mgr, svc, aud},
	}
	for name, picks := range teams {
		for _, start := range []kit.Sec{10 * 60, LastTrain} {
			for _, abil := range []bool{false, true} {
				hp, fell := pushHQ(t, start, picks, abil, 360)
				t.Logf("%s from %v s, abilities %v: HQ HP left %.0f, fell at %.1f s", name, start, abil, hp, fell)
			}
		}
	}
}
