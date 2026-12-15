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

// BenchmarkStepWorst is one Step of M2's worst fight: six 社畜 holding
// Attack in one melee with the whole map's 54 minions (27 a team) before
// blue's 中路 營業所, which fires into it; minions are topped up and the
// living 社畜 brought back into the melee every half second (outside the
// timer). With SHECHU_BUDGET=1 it fails when the p99 Step is over 1 ms
// (architecture 8.5). Casting and the 16 creatures join in later
// milestones.
func BenchmarkStepWorst(b *testing.B) {
	s := fightT(b, 0, kit.CharSales, kit.CharEngineer, kit.CharIntern, kit.CharService, kit.CharGeneral, kit.CharMarketing)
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
		if err := s.CheckSolid(); err != nil {
			b.Fatal(err)
		}
	}
	in := [6]Keys{KeyAttack, KeyAttack, KeyAttack, KeyAttack, KeyAttack, KeyAttack}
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
		s.Step(&in, &allPresent)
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
