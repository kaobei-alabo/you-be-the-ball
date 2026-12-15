package proof

import (
	"slices"
	"testing"
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/devdrive"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/sim"
)

// mixed gives the seats WallHug, Chaos and Lane drivers in turn (seat 0
// a WallHug, 1 Chaos, 2 Lane on 中路 …), each seeded apart, so the soak
// walks into walls, mashes keys and fights at the towers at once.
func mixed(seed uint64) func(game.SeatID) devdrive.Driver {
	return func(s game.SeatID) devdrive.Driver {
		switch s % 3 {
		case 0:
			return devdrive.WallHug(seed*16 + uint64(s))
		case 1:
			return devdrive.Chaos(seed*16 + uint64(s))
		}
		return devdrive.Lane(int(seed+uint64(s)) % 3)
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
		rep := Run(t, RunConfig{Seats: seats, Picks: Cast(seats), Seed: uint64(seats), Ticks: ticks + 200, Drivers: mixed(uint64(seats))})
		t.Logf("%d seats: %d ticks, frames mean %d B, max %d B", seats, len(rep.Hashes), rep.MeanFrameBytes, rep.MaxFrameBytes)
		if len(rep.Hashes) < ticks {
			t.Errorf("%d seats: only %d ticks ran", seats, len(rep.Hashes))
		}
	}
}

// TestRunsAreDeterministic: the same run twice gives the same hashes; a
// seed of the drivers changes them.
func TestRunsAreDeterministic(t *testing.T) {
	c := RunConfig{Seats: 4, Picks: Cast(4), Seed: 9, Ticks: 20 * sim.TPS, Drivers: mixed(9)}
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
	rep := Run(t, RunConfig{Seats: 2, Picks: Cast(2), Seed: 1, Ticks: 60 * sim.TPS, Start: 19*time.Minute + 50*time.Second,
		Drivers: func(s game.SeatID) devdrive.Driver { return devdrive.Lane(int(s)) }})
	r, err := rules.DecodeResult(rep.Result)
	if err != nil || r.Reason != "draw" {
		t.Fatalf("result %q: %+v %v", rep.Result, r, err)
	}
}

// TestADuelEndsAtLights: a 1v1 from 19:00 of two Duel drivers on 中路
// (業務 against 實習生): they walk out among the waves, meet, fight, die and
// come back, and at 20:00 大樓熄燈 ends the match on building health or
// the kill count (every 社畜 death counts, the minions' and towers' too),
// or in a draw. Through the framework helper, the hard rule checked every
// frame.
func TestADuelEndsAtLights(t *testing.T) {
	rep := Run(t, RunConfig{Seats: 2, Picks: Cast(2), Seed: 3, Ticks: 80 * sim.TPS, Start: 19 * time.Minute,
		Drivers: func(s game.SeatID) devdrive.Driver { return devdrive.Duel(1, 1-s) }})
	r, err := rules.DecodeResult(rep.Result)
	if err != nil {
		t.Fatalf("result %q: %v", rep.Result, err)
	}
	kills := r.Seats[0].Kills + r.Seats[1].Kills
	deaths := r.Seats[0].Deaths + r.Seats[1].Deaths
	if r.Reason != "lights" && r.Reason != "draw" || r.Seconds != 1200 || kills == 0 {
		t.Errorf("result %+v", r)
	}
	if w := map[string]int{"blue": 0, "red": 1}[r.Winner]; r.Winner != "" && r.Reason == "lights" &&
		r.Seats[1-w].Deaths < r.Seats[w].Deaths && r.Seats[w].BuildingDamage == 0 {
		t.Errorf("%s won with more deaths and no building damage: %+v", r.Winner, r)
	}
	t.Logf("result %s (%d deaths)", rep.Result, deaths)
}

// TestLaneDriversSiege: 1v1 of Lane drivers holding Attack down 上路
// from 0:00: they meet, fight, walk on into the enemy towers and their
// fire, die and respawn; the hard rule holds throughout (Run checks it
// on the host state and on every picture).
func TestLaneDriversSiege(t *testing.T) {
	rep := Run(t, RunConfig{Seats: 2, Picks: Cast(2), Seed: 5, Ticks: 90 * sim.TPS,
		Drivers: func(s game.SeatID) devdrive.Driver { return devdrive.Lane(0) }})
	if rep.Result != nil {
		t.Fatalf("the match ended: %s", rep.Result)
	}
	t.Logf("frames mean %d B, max %d B", rep.MeanFrameBytes, rep.MaxFrameBytes)
}

// TestFramesWithWaves: a 3v3 of Lane drivers, two a lane, holding Attack
// among the real waves (towers firing, minions trading, 社畜 dying): every
// frame through one persistent encoder fits the worst-frame budget, and
// the busiest frame has no more events than the burst the size budget
// counts on (architecture 5.5: rules.MaxFrameEvents). 90 s of play under -short, 6 minutes
// otherwise.
func TestFramesWithWaves(t *testing.T) {
	ticks := 6 * 60 * sim.TPS
	if testing.Short() {
		ticks = 90 * sim.TPS
	}
	rep := Run(t, RunConfig{Seats: 6, Picks: Cast(6), Seed: 3, Ticks: ticks,
		Drivers: func(s game.SeatID) devdrive.Driver { return devdrive.Lane(int(s) / 2) }})
	t.Logf("%d ticks: frames mean %d B, max %d B; up to %d events a frame and %d minions", len(rep.Hashes), rep.MeanFrameBytes, rep.MaxFrameBytes, rep.MaxEvents, rep.MaxMinions)
	if rep.MaxFrameBytes > 1700 || rep.MaxMinions < 18 {
		t.Errorf("a frame of %d B (budget 1700) with up to %d minions", rep.MaxFrameBytes, rep.MaxMinions)
	}
	if rep.MaxEvents > rules.MaxFrameEvents {
		t.Errorf("a frame with %d events", rep.MaxEvents)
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
		{"worst", Worst, rules.MaxFrameEvents, 1700},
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
		Run(t, RunConfig{Seats: 6, Picks: Cast(6), Seed: 1, Ticks: 20 * sim.TPS, Drivers: func(s game.SeatID) devdrive.Driver {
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

// pickThen is a driver that picks char in the Pick phase (devdrive.Picker)
// and then plays as then.
func pickThen(char kit.CharID, then devdrive.Driver) devdrive.Driver {
	return &picking{pick: devdrive.Picker(char), then: then}
}

type picking struct{ pick, then devdrive.Driver }

func (p *picking) Next(pic *rules.Picture, me game.SeatID) rules.Input {
	if pic != nil && pic.Phase == rules.PhasePick {
		return p.pick.Next(pic, me)
	}
	return p.then.Next(pic, me)
}

// TestA2v2FromPicksToResult: a whole 2v2 through the framework helper.
// Gather; the Pick, three seats walking their cursors to their 社畜 and
// locking, the fourth (wanting 人資, a second support for red after the
// 專案經理 locked) never pressing and given a random non-support at the
// timeout; the Lineup; the 3-2-1; the fight from 19:30 with Lane drivers
// among the waves; 大樓熄燈 at 20:00; the Ending; the result with the
// picked 社畜.
func TestA2v2FromPicksToResult(t *testing.T) {
	want := []kit.CharID{kit.CharEngineer, kit.CharPM, kit.CharService, kit.CharHR}
	ds := func(s game.SeatID) devdrive.Driver {
		if s == 3 {
			return pickThen(255, devdrive.Lane(1)) // never finds its card: no lock by hand
		}
		return pickThen(want[s], devdrive.Lane(int(s)%3))
	}
	rep := Run(t, RunConfig{Seats: 4, Seed: 11, Ticks: 90 * sim.TPS, Start: 19*time.Minute + 30*time.Second, Drivers: ds})
	r, err := rules.DecodeResult(rep.Result)
	if err != nil {
		t.Fatalf("result %q: %v", rep.Result, err)
	}
	if r.Seconds != 1200 || r.Reason != "lights" && r.Reason != "draw" || len(r.Seats) != 4 {
		t.Fatalf("result %+v", r)
	}
	for s := range 3 {
		if r.Seats[s].Char != int(want[s]) {
			t.Errorf("seat %d played %d, want %d", s, r.Seats[s].Char, want[s])
		}
	}
	if c := kit.Get(kit.CharID(r.Seats[3].Char)); c.Support || slices.Contains(want[:3], c.ID) {
		t.Errorf("the timeout gave seat 3 %s", c.Name)
	}
	t.Logf("result %s", rep.Result)
}
