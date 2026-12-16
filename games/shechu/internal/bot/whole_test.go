package bot

import (
	"fmt"
	"sync"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/sim"
)

// Whole practice matches through the proof harness, measured by the
// survey's watcher (survey_test.go): what a person would notice of the
// computer seats over a match.

// TestNoSeatStuckNoLaneEmpty plays practice 3v3s to 15:00 (a person
// standing at 簡單, and computer seats only at 簡單 and 普通): no
// computer seat spends more than 20 s near its own 總公司 at full health
// with nothing near, and no team of three has a lane empty while two
// share another for more than 20 s in a match. -short plays the first
// two and a half minutes of one computer-only match at 簡單, the Pick
// included (TestEasyWalksOutOfItsBase is the quick check of the walk out
// of the base).
func TestNoSeatStuckNoLaneEmpty(t *testing.T) {
	type c struct {
		kind  string
		str   int
		seed  uint64
		ticks int
	}
	cases := []c{{"none", StrengthEasy, 101, 150 * sim.TPS}}
	if !testing.Short() {
		cases[0].ticks = 0
		for seed := uint64(101); seed <= 106; seed++ {
			cases = append(cases, c{"stand", StrengthEasy, seed, 0}, c{"none", StrengthNormal, seed, 0})
		}
	}
	for _, k := range cases {
		t.Run(fmt.Sprintf("%s/%d/%d", k.kind, k.str, k.seed), func(t *testing.T) {
			t.Parallel()
			ticks := k.ticks
			if ticks == 0 {
				ticks = 16*60*sim.TPS + 45*sim.TPS // the Pick, then the fight to 15:00
			}
			sv := surveyOf(t, k.kind, k.str, k.seed, ticks, nil)
			for i := range sim.MaxSeats {
				if sv.r.computer[i] && sv.r.baseStuck[i] > maxBaseStuck {
					t.Errorf("seat %d spent %d s in its base at full health with nothing near", i, sv.r.baseStuck[i]/sim.TPS)
				}
			}
			for team, n := range sv.r.emptyLane {
				if n > maxEmptyLane {
					t.Errorf("team %d had a lane empty while two shared another for %d s", team, n/sim.TPS)
				}
			}
		})
	}
}

// The limits of TestNoSeatStuckNoLaneEmpty, ticks.
const (
	maxBaseStuck = 20 * sim.TPS
	maxEmptyLane = 20 * sim.TPS
)

// TestEveryRowIsUsed: in three computer-only 3v3s at 普通 that between
// them field all 14 社畜, every one of the 42 abilities is used at least
// minRowUses times in a match, and 人資's heals a healer's share.
func TestEveryRowIsUsed(t *testing.T) {
	if testing.Short() {
		t.Skip("whole matches")
	}
	groups := [][]kit.CharID{
		{kit.CharManager, kit.CharService, kit.CharSales, kit.CharGeneral, kit.CharIntern, kit.CharEngineer},
		{kit.CharAccount, kit.CharDesigner, kit.CharHR, kit.CharPM, kit.CharLegal, kit.CharMarketing},
		{kit.CharSecretary, kit.CharAuditor, kit.CharManager, kit.CharService, kit.CharGeneral, kit.CharSales},
	}
	for g, picks := range groups {
		t.Run(fmt.Sprint(g), func(t *testing.T) {
			t.Parallel()
			sv := surveyOf(t, "none", StrengthNormal, uint64(30+g), 0, picks)
			for i, ch := range picks {
				for k := range 3 {
					if n := sv.r.casts[i][k]; n < minRowUses {
						t.Errorf("%s's %s used %d times", kit.Get(ch).Name, kit.Get(ch).Ab[k].Name, n)
					}
				}
				if ch == kit.CharHR && (sv.r.casts[i][0] < minCare || sv.r.casts[i][2] < minEnvelopes) {
					t.Errorf("人資 used 員工關懷 %d times and 尾牙紅包 %d", sv.r.casts[i][0], sv.r.casts[i][2])
				}
			}
			t.Logf("casts %v", sv.r.casts)
		})
	}
}

// TestAHealingTeammateHeals: a 人資 teammate of a person (here a computer
// seat of a crew of its own) heals as a healer would at either room
// strength, over four seeds: 員工關懷 minCare times a match and 尾牙紅包
// minEnvelopes times on average. Alone on its lane it has only itself to
// heal, so one match alone says little.
func TestAHealingTeammateHeals(t *testing.T) {
	if testing.Short() {
		t.Skip("whole matches")
	}
	picks := []kit.CharID{kit.CharEngineer, kit.CharService, kit.CharHR, kit.CharSales, kit.CharDesigner, kit.CharGeneral}
	for _, str := range []int{StrengthEasy, StrengthNormal} {
		t.Run(fmt.Sprint(str), func(t *testing.T) {
			t.Parallel()
			var mu sync.Mutex
			var sum [3]int
			t.Run("seeds", func(t *testing.T) {
				for seed := uint64(41); seed <= 44; seed++ {
					t.Run(fmt.Sprint(seed), func(t *testing.T) {
						t.Parallel()
						sv := surveyOf(t, "botlike", str, seed, 0, picks)
						mu.Lock()
						defer mu.Unlock()
						for k := range 3 {
							sum[k] += sv.r.casts[2][k]
						}
					})
				}
			})
			if sum[0] < 4*minCare || sum[2] < 4*minEnvelopes {
				t.Errorf("人資 used 員工關懷 %.1f times a match and 尾牙紅包 %.1f", float64(sum[0])/4, float64(sum[2])/4)
			}
			t.Logf("人資's abilities, a match: %.1f / %.1f / %.1f", float64(sum[0])/4, float64(sum[1])/4, float64(sum[2])/4)
		})
	}
}

// How often an ability is used in a whole match at least: every row, and
// 人資's two heals.
const (
	minRowUses   = 3
	minCare      = 15
	minEnvelopes = 3
)
