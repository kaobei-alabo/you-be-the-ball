//go:build balance

package sim

// The balance bench (not part of the normal test run), for all 14 社畜:
// duels at levels 1, 4 and 8 with and without abilities in both seat
// orders; the time to kill a minion wave; the time to take each building
// tier with a wave; the healing and shielding each support gives in 30 s;
// and three level-6 or level-8 attackers with their waves at a 總公司
// before and after 15:00 (the wave slots of architecture question 14).
// The drivers are naive (walk at the foe, hold attack, press every ready
// ability), so the numbers are a playtest's first guess, for comparing
// one kit change with the next; the bench never changes a kit number.
// Run with
//
//	go test -tags balance -run 'TestBalance' -v -timeout 30m ./games/shechu/internal/sim
//
// (TestBalanceDuels alone takes the longest; -run 'TestBalanceHQPush'
// gives the 總公司 table by itself.)

import (
	"fmt"
	"strings"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// TestBalanceDuels is the duel table: each pair in both seat orders at
// levels 1, 4 and 8, with and without abilities. A cell is the row's
// result in each seat order: W (won), L (lost), = (both fell), - (nobody
// in 90 s), with the seconds.
func TestBalanceDuels(t *testing.T) {
	cs := allChars()
	for _, abil := range []bool{false, true} {
		for _, lvl := range []int{1, 4, 8} {
			var res [kit.NChars][kit.NChars][2]string
			wins := map[kit.CharID]int{}
			for i, a := range cs {
				for _, b := range cs[i+1:] {
					for seat := range 2 {
						w, secs := duel(t, a, b, seat, lvl, abil)
						ma, mb := "-", "-"
						switch w {
						case int(a):
							ma, mb = "W", "L"
							wins[a]++
						case int(b):
							ma, mb = "L", "W"
							wins[b]++
						case -2:
							ma, mb = "=", "="
						}
						res[a][b][seat] = fmt.Sprintf("%s%4.1f", ma, secs)
						res[b][a][1-seat] = fmt.Sprintf("%s%4.1f", mb, secs)
					}
				}
			}
			t.Log("\n" + duelTable(cs, &res, wins, abil, lvl))
		}
	}
}

// duelTable prints one duel table and each 社畜's wins out of 26.
func duelTable(cs []kit.CharID, res *[kit.NChars][kit.NChars][2]string, wins map[kit.CharID]int, abil bool, lvl int) string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "abilities=%v level %d: row against column, row in seat 0 / seat 1\n%-6s", abil, lvl, "")
	for _, b := range cs {
		fmt.Fprintf(&sb, " %-11s", kit.Get(b).Key)
	}
	sb.WriteString("\n")
	for _, a := range cs {
		fmt.Fprintf(&sb, "%-6s", kit.Get(a).Key[:min(6, len(kit.Get(a).Key))])
		for _, b := range cs {
			if a == b {
				fmt.Fprintf(&sb, " %-11s", "-")
				continue
			}
			fmt.Fprintf(&sb, " %s/%s", res[a][b][0], res[a][b][1])
		}
		sb.WriteString("\n")
	}
	for _, a := range cs {
		fmt.Fprintf(&sb, "%s %d/26  ", kit.Get(a).Name, wins[a])
	}
	split := 0
	for _, a := range cs {
		for _, b := range cs {
			if a < b && res[a][b][0] != res[a][b][1] {
				split++
				fmt.Fprintf(&sb, "\nseat order changes %s against %s: %s / %s", kit.Get(a).Name, kit.Get(b).Name, res[a][b][0], res[a][b][1])
			}
		}
	}
	fmt.Fprintf(&sb, "\n%d of 91 pairs come out differently in the two seat orders", split)
	return sb.String()
}

// clearWave is how long one 社畜 at lvl takes to kill a fresh red wave (2
// 派遣人員 + 1 工讀生 at 0:00 strength) walking at it on 中路, and the
// health it lost; -1 s if it fell or 60 s ran out first.
func clearWave(t *testing.T, c kit.CharID, lvl int, abil bool) (float64, float64) {
	s := sceneT(t, []kit.CharID{c, kit.CharSecretary}, at(-150, 0))
	if c == kit.CharSecretary {
		s = sceneT(t, []kit.CharID{c, kit.CharHR}, at(-150, 0))
	}
	levelT(s, 0, lvl)
	ids := []UnitID{
		s.AddMinion(world.TeamRed, world.LaneMid, world.KindDispatch, at(40, -20)),
		s.AddMinion(world.TeamRed, world.LaneMid, world.KindDispatch, at(40, 20)),
		s.AddMinion(world.TeamRed, world.LaneMid, world.KindTemp, at(70, 0)),
	}
	h := &s.Heroes[0]
	for tick := 0; tick < 60*TPS; tick++ {
		alive := 0
		var near world.Pt
		for _, id := range ids {
			if i := s.minionAt(id); i >= 0 {
				alive++
				near = s.Minions[i].Body.Pos()
			}
		}
		if alive == 0 {
			return float64(tick) / TPS, h.MaxHP - h.HP
		}
		if h.Dead {
			return -1, h.MaxHP
		}
		k := KeyAttack
		if world.DistPx(h.Body.Pos(), near) > s.reach(h)-4 {
			k |= keysOf(dirToward(h.Body.Pos(), near))
		}
		if abil && tick%2 == 0 {
			k |= KeyAb1 | KeyAb2 | KeyAb3
		}
		noRush(s, 0)
		stepT(t, s, [6]Keys{k})
	}
	return -1, h.MaxHP - h.HP
}

// TestBalanceWaveClear is the time each 社畜 takes to kill a minion wave
// alone, at levels 1 and 4 and 8, with and without abilities.
func TestBalanceWaveClear(t *testing.T) {
	var sb strings.Builder
	sb.WriteString("time to kill a fresh wave (s; -1 fell or over 60 s) and health lost, attacks only | with abilities\n")
	for _, c := range allChars() {
		fmt.Fprintf(&sb, "%-8s", kit.Get(c).Name)
		for _, lvl := range []int{1, 4, 8} {
			a, la := clearWave(t, c, lvl, false)
			b, lb := clearWave(t, c, lvl, true)
			fmt.Fprintf(&sb, "  L%d %5.1f s %4.0f | %5.1f s %4.0f", lvl, a, la, b, lb)
		}
		sb.WriteString("\n")
	}
	t.Log("\n" + sb.String())
}
