package sim

import (
	"os"
	"slices"
	"testing"
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// stepBudget is architecture 8.5's p99 budget for one Step in the worst
// fight.
const stepBudget = time.Millisecond

// benchCasts are the sixes BenchmarkStepWorst fields: M3's melee six, six
// of M4's eight (decoys, chains, areas that land later, held-back 爆肝, the
// second target of 對帳中勿擾), and a mix of melee and ranged.
var benchCasts = []struct {
	name string
	cast []kit.CharID
}{
	{"melee", meleeSix},
	{"m4", []kit.CharID{eng, acc, dsg, lgl, mkt, sec}},
	{"mixed", []kit.CharID{mgr, mkt, dsg, sec, lgl, sal}},
}

// BenchmarkStepWorst is one Step of the worst fight so far, for each of
// benchCasts: the six 社畜 at level 8 holding Attack and pressing every
// ability as soon as it is ready (every other tick a fresh press), in one
// melee with the whole map's 54 minions (27 a team) before blue's 中路
// 營業所, which fires into it; minions are topped up, the buildings made
// whole and the living 社畜 brought back into the melee every half second
// (outside the timer), so the match never ends (a fallen 總公司 would make
// every later Step return at once); it fails if the fight phase ends. With
// SHECHU_BUDGET=1 it fails when the p99 Step is over 1 ms (architecture
// 8.5). The "camps" case is the same at 1:00 with the 16 creatures up and
// six of the eight camps awake, a 社畜 at each (benchCamps).
func BenchmarkStepWorst(b *testing.B) {
	for _, bc := range benchCasts {
		b.Run(bc.name, func(b *testing.B) { benchStep(b, bc.cast, false) })
	}
	b.Run("camps", func(b *testing.B) { benchStep(b, benchCasts[2].cast, true) })
}

// benchCampOf is the camps each team's seats fight in the camps case, in
// seat order: blue's copier, meeting and clock, red's mugs, meeting and
// clock.
var benchCampOf = [2][3]int{{0, 4, 6}, {3, 5, 7}}

// benchCamps readies s for the camps case: every creature made unkillable
// (so the camps stay up between timed steps) and each seat put by its
// camp; returns the step that puts them back every half second.
func benchCamps(b *testing.B, s *State) func() {
	for i := range s.Creatures {
		if cr := &s.Creatures[i]; cr.Body.Live() {
			cr.MaxHP, cr.HP = 1e12, 1e12
		}
	}
	at := make([]world.Pt, s.NHeroes)
	var n [2]int
	for i := range s.NHeroes {
		t := s.Heroes[i].Team
		c := benchCampOf[t][n[t]]
		n[t]++
		w := world.Get()
		at[i] = ringPt(b, w.Camps[c].Home, 40, 90, func(p world.Pt) bool {
			return w.InCampArea(c, p) && !s.footOn(heroFoot.Box(p))
		})
	}
	return func() {
		for i := range s.NHeroes {
			if s.Heroes[i].Body.Live() {
				teleport(s, i, at[i])
			}
			s.Heroes[i].HP = s.Heroes[i].MaxHP
		}
	}
}

// benchStep is BenchmarkStepWorst for one cast.
func benchStep(b *testing.B, cast []kit.CharID, camps bool) {
	start := kit.Sec(0)
	if camps {
		start = 60
	}
	s := fightT(b, start, cast...)
	if camps {
		s.Step(&[6]Keys{}, &allPresent) // the camps appear
	}
	for i := range s.NHeroes {
		levelT(s, i, 8)
	}
	atCamps := func() {}
	if camps {
		atCamps = benchCamps(b, s)
	}
	w := world.Get()
	ln := &w.Lanes[world.LaneMid]
	var office world.Box
	for i := range world.NBuildings {
		if bd := &w.Buildings[i]; bd.Lane == world.LaneMid && bd.Tier == world.TierOffice {
			office = bd.Box
		}
	}
	d0, _ := ln.Project(world.Pt{X: (office.X0 + office.X1) / 2, Y: (office.Y0 + office.Y1) / 2})
	melee := func(i int) world.Pt { return ln.Offset(d0+90+float64(i%9)*12, float64(i%5-2)*8) }
	pack := func() {
		for i := 0; len(s.Minions) < 2*27; i++ {
			k := world.KindDispatch
			if i%3 == 2 {
				k = world.KindTemp
			}
			s.AddMinion(world.Team(i%2), world.LaneMid, k, melee(i))
		}
		for i := range s.NHeroes {
			if s.Heroes[i].Body.Live() {
				teleport(s, i, melee(3*i))
			}
		}
		atCamps()
		for i := range s.Bldg {
			if bd := &s.Bldg[i]; !bd.Fallen {
				bd.HP = bd.MaxHP
			}
		}
		if s.Phase != PhaseFight {
			b.Fatalf("the fight ended (phase %d): the benchmark would time nothing", s.Phase)
		}
		if err := s.CheckSolid(); err != nil {
			b.Fatal(err)
		}
	}
	press := [2][6]Keys{}
	for i := range 6 {
		press[0][i], press[1][i] = KeyAttack|KeyAb1|KeyAb2|KeyAb3, KeyAttack
	}
	took := make([]time.Duration, 0, b.N)
	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		if i%(TPS/2) == 0 {
			b.StopTimer()
			pack()
			b.StartTimer()
		}
		t0 := time.Now()
		s.Step(&press[i%2], &allPresent)
		took = append(took, time.Since(t0))
	}
	b.StopTimer()
	if err := s.CheckSolid(); err != nil {
		b.Fatal(err)
	}
	slices.Sort(took)
	p99 := took[min(len(took)-1, len(took)*99/100)]
	b.ReportMetric(float64(p99.Microseconds()), "p99-µs/step")
	b.ReportMetric(float64(len(s.Minions)), "minions")
	if camps {
		awake := 0
		for c := range s.Camps {
			if s.Camps[c].Awake {
				awake++
			}
		}
		b.ReportMetric(float64(awake), "camps-awake")
		if b.N >= 2*TPS && awake < 5 {
			b.Fatalf("only %d camps awake at the end: the camps case would time no camp fight", awake)
		}
	}
	if os.Getenv("SHECHU_BUDGET") == "1" && p99 > stepBudget {
		b.Fatalf("Step p99 %v, budget %v", p99, stepBudget)
	}
}
