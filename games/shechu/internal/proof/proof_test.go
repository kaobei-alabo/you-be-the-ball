package proof

import (
	"slices"
	"testing"
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/devdrive"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/sim"
)

// mixed gives even seats a WallHug and odd seats Chaos, each seeded apart.
func mixed(seed uint64) func(game.SeatID) devdrive.Driver {
	return func(s game.SeatID) devdrive.Driver {
		if s%2 == 0 {
			return devdrive.WallHug(seed*16 + uint64(s))
		}
		return devdrive.Chaos(seed*16 + uint64(s))
	}
}

// TestSoakEveryFormat: 1v1, 2v2 and 3v3 with WallHug and Chaos drivers,
// the hard rule checked on the host state and on every picture after
// every frame. 30 s of play per format under -short, 20 minutes (the
// whole match) otherwise (architecture 8.2).
func TestSoakEveryFormat(t *testing.T) {
	ticks := 20 * 60 * sim.TPS
	if testing.Short() {
		ticks = 30 * sim.TPS
	}
	for _, seats := range []int{2, 4, 6} {
		rep := Run(t, RunConfig{Seats: seats, Seed: uint64(seats), Ticks: ticks + 200, Drivers: mixed(uint64(seats))})
		t.Logf("%d seats: %d ticks, frames mean %d B, max %d B", seats, len(rep.Hashes), rep.MeanFrameBytes, rep.MaxFrameBytes)
		if len(rep.Hashes) < ticks {
			t.Errorf("%d seats: only %d ticks ran", seats, len(rep.Hashes))
		}
	}
}

// TestRunsAreDeterministic: the same run twice gives the same hashes; a
// seed of the drivers changes them.
func TestRunsAreDeterministic(t *testing.T) {
	c := RunConfig{Seats: 4, Seed: 9, Ticks: 20 * sim.TPS, Drivers: mixed(9)}
	a, b := Run(t, c), Run(t, c)
	if !slices.Equal(a.Hashes, b.Hashes) {
		t.Fatal("one config, two matches")
	}
	c.Drivers = mixed(10)
	if d := Run(t, c); slices.Equal(a.Hashes, d.Hashes) {
		t.Error("other drivers, the same match")
	}
}

// TestRunReachesTheEnd: a run started at 19:50 with lane drivers ends in
// the 20:00 draw and reports the result.
func TestRunReachesTheEnd(t *testing.T) {
	rep := Run(t, RunConfig{Seats: 2, Seed: 1, Ticks: 60 * sim.TPS, Start: 19*time.Minute + 50*time.Second,
		Drivers: func(s game.SeatID) devdrive.Driver { return devdrive.Lane(int(s)) }})
	r, err := rules.DecodeResult(rep.Result)
	if err != nil || r.Reason != "draw" {
		t.Fatalf("result %q: %+v %v", rep.Result, r, err)
	}
}

// TestFrameBudgets: the worst picture (every cap full, an event burst)
// and a typical one (a few events) fit the budgets of architecture 5.5
// through one persistent encoder, as the host sends them.
func TestFrameBudgets(t *testing.T) {
	for _, tc := range []struct {
		name   string
		pic    func(uint64) rules.Picture
		events int
		budget int
	}{
		{"worst", Worst, 16, 1700},
		{"typical", Typical, 5, 1250},
	} {
		var frames []rules.Picture
		var evs [][]rules.Event
		for seed := range uint64(30) {
			frames = append(frames, tc.pic(seed))
			evs = append(evs, BurstEvents(seed, tc.events))
		}
		sizes := FrameBytes(t, frames, evs)[1:] // the first carries the type descriptions
		mx, sum := 0, 0
		for _, n := range sizes {
			mx, sum = max(mx, n), sum+n
		}
		t.Logf("%s: mean %d B, max %d B; %.2f Mbit/s to 5 guests at %d TPS", tc.name, sum/len(sizes), mx,
			float64(sum/len(sizes)*8*5*sim.TPS)/1e6, sim.TPS)
		if mx > tc.budget {
			t.Errorf("%s: a frame is %d B, over the %d B budget", tc.name, mx, tc.budget)
		}
	}
}

// FuzzNoGhosts turns bytes into per-seat key changes for a 6-seat match:
// each byte is a seat (low 3 bits mod 6), a key set and a hold. Any body
// inside a solid fails it. The seed corpus runs in every go test.
func FuzzNoGhosts(f *testing.F) {
	for _, s := range []string{"", "\x00\xff\x13\x37", "wallhugwallhug", "\x01\x11\x21\x31\x41\x51\x61\x71\x81\x91\xa1\xb1\xc1\xd1\xe1\xf1"} {
		f.Add([]byte(s))
	}
	f.Fuzz(func(t *testing.T, b []byte) {
		if len(b) > 512 {
			b = b[:512]
		}
		Run(t, RunConfig{Seats: 6, Seed: 1, Ticks: 20 * sim.TPS, Drivers: func(s game.SeatID) devdrive.Driver {
			return fuzzKeys(b, int(s))
		}})
	})
}

// fuzzKeys is a Script of seat's share of b: each byte for seat gives the
// keys (all 8 bits) held for 10 + 4·(index) frames.
func fuzzKeys(b []byte, seat int) devdrive.Driver {
	var steps []devdrive.Step
	steps = append(steps, devdrive.Step{Ticks: 200}) // through Gather and the 3-2-1
	for i, c := range b {
		if i%6 != seat {
			continue
		}
		in := rules.Input{Up: c&1 != 0, Down: c&2 != 0, Left: c&4 != 0, Right: c&8 != 0,
			Attack: c&16 != 0, Ab1: c&32 != 0, Ab2: c&64 != 0, Ab3: c&128 != 0}
		steps = append(steps, devdrive.Step{Ticks: 10 + 4*(i%32), In: in})
	}
	return devdrive.Script(steps...)
}
