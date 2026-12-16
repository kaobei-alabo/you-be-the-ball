//go:build balance

package sim

// The short-handed bench (balance tag, with balance_test.go): three
// against two, the two with and without the short-handed bonus
// (ShortBonus per missing teammate), in a team fight at 宵夜圓環 with
// the naive duel driver. Seven fields cover all 14 社畜 three times over;
// each fight is run with the short side red and again blue (the same
// fields, the seats turned), at levels 1, 4 and 8. Run with
//
//	go test -tags balance -run TestBalanceShortHanded -v ./games/shechu/internal/sim

import (
	"fmt"
	"strings"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// shortFight is a 3v3 of picks at lvl whose seat gone is away long enough
// to count as missing; bonus sets whether the short side gets its bonus.
// It returns the team left standing (TeamNeutral: nobody won in 90 s) and
// the seconds.
func shortFight(t *testing.T, picks []kit.CharID, gone, lvl int, bonus bool) (world.Team, float64) {
	spots := []world.Pt{at(-70, -40), at(70, -40), at(-70, 0), at(70, 0), at(-70, 40), at(70, 40)}
	s := sceneT(t, picks, spots...)
	s.noShort = !bonus
	s.Away(gone)
	waitT(t, s, int(Ticks(ShortAfter))+1)
	for i := range 6 {
		levelT(s, i, lvl)
		s.Heroes[i].HP = s.Heroes[i].MaxHP
		if i != gone {
			put(t, s, i, spots[i])
		}
	}
	for tick := 0; tick < 90*TPS; tick++ {
		var in [6]Keys
		for i := range 6 {
			noRush(s, i)
			if foe := nearestFoeSeat(s, i); foe >= 0 {
				in[i] = duelKeys(s, i, foe, tick, true)
			}
		}
		stepT(t, s, in)
		for _, team := range []world.Team{world.TeamBlue, world.TeamRed} {
			if allDown(s, team) {
				return enemy(team), float64(tick+1) / TPS
			}
		}
	}
	return world.TeamNeutral, 90
}

// nearestFoeSeat is the seat of the nearest enemy 社畜 in play, or -1.
func nearestFoeSeat(s *State, i int) int {
	best, bd := -1, 0.0
	for j := range s.NHeroes {
		o := &s.Heroes[j]
		if o.Team == s.Heroes[i].Team || !o.inPlay() {
			continue
		}
		if d := world.DistPx(s.Heroes[i].Body.Pos(), o.Body.Pos()); best < 0 || d < bd {
			best, bd = j, d
		}
	}
	return best
}

// allDown is whether every 社畜 of team not away is dead at once.
func allDown(s *State, team world.Team) bool {
	for i := range s.NHeroes {
		if h := &s.Heroes[i]; h.Team == team && !h.Away && !h.Dead {
			return false
		}
	}
	return true
}

// TestBalanceShortHanded prints, for each field and level, who won the
// 3v2 without and with the bonus, and how often the two won in all.
func TestBalanceShortHanded(t *testing.T) {
	var sb strings.Builder
	var wins [2][2]int // [bonus][short side won]
	fights := 0
	for _, lvl := range []int{1, 4, 8} {
		for k := range 7 {
			picks := make([]kit.CharID, 6)
			for i := range picks {
				picks[i] = kit.CharID((k*6 + i) % kit.NChars)
			}
			for _, gone := range []int{5, 4} { // red short, then blue short
				fmt.Fprintf(&sb, "L%d field %d %-5s short:", lvl, k, teamNames[gone%2])
				for _, b := range []bool{false, true} {
					w, secs := shortFight(t, picks, gone, lvl, b)
					res := "nobody"
					switch {
					case w == world.Team(gone%2):
						res = "the two"
						wins[boolIndex(b)][1]++
					case w != world.TeamNeutral:
						res = "the three"
						wins[boolIndex(b)][0]++
					}
					fmt.Fprintf(&sb, "  bonus %-5v → %-9s %5.1f s", b, res, secs)
				}
				fights++
				sb.WriteString("   " + names(picks, gone) + "\n")
			}
		}
	}
	fmt.Fprintf(&sb, "the two won %d of %d without the bonus (the three %d), %d of %d with +%.0f%% (the three %d)",
		wins[0][1], fights, wins[0][0], wins[1][1], fights, ShortBonus*100, wins[1][0])
	t.Log("\n" + sb.String())
}

// boolIndex is 1 for true.
func boolIndex(b bool) int {
	if b {
		return 1
	}
	return 0
}

// names is the field by team, the seat away in brackets.
func names(picks []kit.CharID, gone int) string {
	var b, r []string
	for i, c := range picks {
		n := kit.Get(c).Name
		if i == gone {
			n = "(" + n + ")"
		}
		if i%2 == 0 {
			b = append(b, n)
		} else {
			r = append(r, n)
		}
	}
	return strings.Join(b, " ") + " vs " + strings.Join(r, " ")
}
