package bot

import (
	"os"
	"runtime"
	"testing"
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/framework/gametest"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/sim"
)

// The budget of the computer players on the host (architecture 5.5):
// five seats worked out every step, from one person's practice match.
const (
	// maxWork is the most records the crew may look at in one step: the
	// picture once, then every seat's look at the 社畜 and the minions
	// (maxMinions caps those), whatever the match has come to.
	maxWork = 6 * (sim.MaxSeats + maxMinions + 32)
	// budgetMicros is the mean time of the five seats' step, µs, asserted
	// only under SHECHU_BUDGET=1 (a loaded machine must not fail CI).
	budgetMicros = 30
)

// TestFiveSeatsBudget plays the fight of a practice match (one person
// standing, five computer seats) for six minutes (-short: two, so CI's
// race step stays short), and from the second on measures the wrapper's
// own part of every step: fewer allocations than steps (counted as
// testing.AllocsPerRun counts), the work count within maxWork, and, under
// SHECHU_BUDGET=1, the mean time within budgetMicros and a handful of
// allocations at most in the whole run.
func TestFiveSeatsBudget(t *testing.T) {
	setup := gametest.Setup(rules.Info.ID, []string{"me"}, 5)
	setup.Seed, setup.Options = 4, game.Options{OptStrength: StrengthNormal}
	g := Wrap(rules.New(rules.Picks(kit.CharSales, kit.CharEngineer, kit.CharHR, kit.CharService, kit.CharMarketing, kit.CharLegal)))
	m0, err := g.NewMatch(setup)
	if err != nil {
		t.Fatal(err)
	}
	m := m0.(*match)
	people := map[game.SeatID]rules.Input{0: {}}
	var ms runtime.MemStats
	var allocs uint64
	var spent, worst time.Duration
	maxW, steps := 0, 0
	total := 6 * 60 * sim.TPS
	if testing.Short() {
		total = 2 * 60 * sim.TPS
	}
	for tick := range total {
		if tick < 60*sim.TPS {
			m.Step(people)
			continue
		}
		runtime.ReadMemStats(&ms)
		before, w0 := ms.Mallocs, m.crew.Work
		t0 := time.Now()
		in := m.inputs(people)
		d := time.Since(t0)
		spent, worst = spent+d, max(worst, d)
		runtime.ReadMemStats(&ms)
		allocs += ms.Mallocs - before
		maxW, steps = max(maxW, m.crew.Work-w0), steps+1
		p, _ := m.inner.Step(in)
		m.last, m.have = p, true
	}
	// MemStats counts the whole process: the runtime's own goroutines (and
	// the race detector's) allocate now and then too, more on a loaded
	// machine, so a handful in thousands of steps is not the computer
	// seats'. Everywhere the count must stay under one a step (as
	// testing.AllocsPerRun rounds), which any allocation in the seats' step
	// breaks; the near-zero bound only under SHECHU_BUDGET=1.
	budget := os.Getenv("SHECHU_BUDGET") == "1"
	if allocs/uint64(steps) != 0 || budget && allocs > uint64(steps)/1000 {
		t.Errorf("the computer seats allocated %d times in %d steps", allocs, steps)
	}
	if maxW > maxWork {
		t.Errorf("a step looked at %d records, more than %d", maxW, maxWork)
	}
	mean := float64(spent.Microseconds()) / float64(steps)
	t.Logf("five computer seats: %.1f µs a step on average (the slowest %v), at most %d records a step, %d allocations in %d steps",
		mean, worst, maxW, allocs, steps)
	if budget && mean > budgetMicros {
		t.Errorf("five computer seats take %.1f µs a step, more than %d", mean, budgetMicros)
	}
}
