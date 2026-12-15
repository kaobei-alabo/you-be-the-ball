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
// 8.5). The 16 creatures join with M5.
func BenchmarkStepWorst(b *testing.B) {
	for _, bc := range benchCasts {
		b.Run(bc.name, func(b *testing.B) { benchStep(b, bc.cast) })
	}
}

// benchStep is BenchmarkStepWorst for one cast.
func benchStep(b *testing.B, cast []kit.CharID) {
	s := fightT(b, 0, cast...)
	for i := range s.NHeroes {
		levelT(s, i, 8)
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
	if os.Getenv("SHECHU_BUDGET") == "1" && p99 > stepBudget {
		b.Fatalf("Step p99 %v, budget %v", p99, stepBudget)
	}
}
