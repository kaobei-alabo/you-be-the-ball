package view

import (
	"os"
	"slices"
	"testing"
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/worldgen"
)

// frameBudget is architecture 8.5's budget for one Frame (76 units).
const frameBudget = 300 * time.Microsecond

// BenchmarkFrameModel is the view model's cost per Frame in the busiest
// stretch of a recorded 6-seat match with real waves: one picture pushed
// and two Frames per 60 Hz Update, as a guest at 120 Hz draws. With
// SHECHU_BUDGET=1 it fails when the p99 Frame is over 0.3 ms (architecture
// 8.5). M2 has no creatures, so the busiest frames hold the 社畜 and up to
// about 50 minions, not yet the 76 units the budget is set for.
func BenchmarkFrameModel(b *testing.B) {
	setup, run := recordMatch(b, 1, 150*int(tps))
	busy := busiest(run, 240)
	m := NewModel(0, rules.TeamsOf(setup), world.Get(), worldgen.HeightGrid{}, Config{Detail: 2})
	const frame = time.Second / 60
	took := make([]time.Duration, 0, b.N)
	units := 0
	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		k := busy + i%240
		now := time.Duration(i) * frame
		if i%2 == 0 {
			m.Push(run[k].pic, run[k].evs, now)
		}
		t0 := time.Now()
		f := m.Frame(now + time.Duration(i%2)*frame/2)
		took = append(took, time.Since(t0))
		units = max(units, len(f.Units))
	}
	b.StopTimer()
	p99 := p99Of(took)
	b.ReportMetric(float64(p99.Microseconds()), "p99-µs/frame")
	b.ReportMetric(float64(units), "units")
	if os.Getenv("SHECHU_BUDGET") == "1" && p99 > frameBudget {
		b.Fatalf("Frame p99 %v with %d units, budget %v", p99, units, frameBudget)
	}
}

// busiest is the start of the n recorded ticks with the most minions.
func busiest(run []recorded, n int) int {
	best, most := 0, -1
	for i := 0; i+n <= len(run); i += 30 {
		if c := run[i].pic.NMinions(); c > most {
			best, most = i, c
		}
	}
	return best
}

// p99Of is the 99th percentile of ds.
func p99Of(ds []time.Duration) time.Duration {
	if len(ds) == 0 {
		return 0
	}
	s := slices.Clone(ds)
	slices.Sort(s)
	return s[min(len(s)-1, len(s)*99/100)]
}
