package proof

import (
	"math/rand/v2"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/devdrive"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/sim"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// bullies gives the seats Bully, Caster, WallHug and Chaos drivers in
// turn, each seeded apart, so the soak pushes, pulls, dashes and swaps
// units into walls, casts everything on cooldown and mashes keys at once.
func bullies(seed uint64) func(game.SeatID) devdrive.Driver {
	return func(s game.SeatID) devdrive.Driver {
		k := seed*16 + uint64(s)
		switch s % 4 {
		case 0:
			return devdrive.Bully(k)
		case 1:
			return devdrive.Caster(k)
		case 2:
			return devdrive.WallHug(k)
		}
		return devdrive.Chaos(k)
	}
}

// gatherings stages a fight every 20 s of the fight: every 社畜 in play
// is placed (through phys) within 80 px of a spot that takes turns
// between 宵夜圓環 and the faces of the buildings, and the 社畜 below
// level 3 are raised to it, so ability 3 is in the soak from the start.
func gatherings(seed uint64) func(int, *sim.State) {
	r := rand.New(rand.NewPCG(seed, 0x736f616b))
	n := 0
	return func(_ int, s *sim.State) {
		if s.Phase != rules.PhaseFight || s.Clock%(20*sim.TPS) != 1 {
			return
		}
		w := world.Get()
		spot := world.PX(1280, 720)
		if n++; n%2 == 0 {
			b := w.Buildings[r.IntN(len(w.Buildings))].Box
			spot = world.Pt{X: (b.X0 + b.X1) / 2, Y: b.Y1 + 40*world.Sub}
		}
		foot := world.FootOf(world.KindHero)
		s.Tick++
		for i := range s.NHeroes {
			h := &s.Heroes[i]
			if !h.Body.Live() || h.Dead || h.Away || h.Meeting || h.Forced.Left > 0 {
				continue
			}
			h.Level = max(h.Level, 3)
			p := spot.Add(world.PX(float64(r.IntN(161)-80), float64(r.IntN(161)-80)))
			s.Space.Place(&h.Body, p, s.Space.PlaceNear(world.LayerWalk, foot, spot, spot), s.Tick)
		}
	}
}

// TestMeleeSoak: 1v1, 2v2 and 3v3 of the six melee 社畜 (every ability
// written) with Bully, Caster, WallHug and Chaos drivers, through the
// framework, gathered into a fight every 20 s (gatherings): the hard rule
// checked on the host state (CheckSolid after every step) and on every
// picture as a guest draws it. 40 s per format
// under -short, 8 minutes otherwise, so levels reach ability 3.
func TestMeleeSoak(t *testing.T) {
	ticks := 8 * 60 * sim.TPS
	if testing.Short() {
		ticks = 40 * sim.TPS
	}
	for _, seats := range []int{2, 4, 6} {
		for seed := range uint64(2) {
			rep := Run(t, RunConfig{Seats: seats, Picks: MeleeCast(seats), Seed: seed, Ticks: ticks + 400,
				Drivers: bullies(seed + uint64(seats)), Scene: gatherings(seed)})
			t.Logf("%d seats, seed %d: %d ticks, %d casts, %d forced, frames mean %d B, max %d B, up to %d events", seats, seed,
				len(rep.Hashes), rep.Casts, rep.Forced, rep.MeanFrameBytes, rep.MaxFrameBytes, rep.MaxEvents)
			if rep.MaxFrameBytes > 1700 || rep.Casts == 0 || rep.MaxEvents > rules.MaxFrameEvents {
				t.Errorf("a frame of %d B with %d events; %d casts", rep.MaxFrameBytes, rep.MaxEvents, rep.Casts)
			}
		}
	}
}

// TestAllFourteenSoak: every 社畜 of the 14 (CastOf rotates the cast with
// the seed) in 1v1, 2v2 and 3v3 with Bully, Caster, WallHug and Chaos
// drivers, through the framework, gathered into a fight every 20 s: the
// hard rule on the host and on every picture as a guest draws it, frames
// within 1.7 KB and the events a frame within rules.MaxFrameEvents. 30 s a
// run under -short (seeds 0..2), 6 minutes otherwise (seeds 0..6).
func TestAllFourteenSoak(t *testing.T) {
	ticks, seeds := 6*60*sim.TPS, uint64(7)
	if testing.Short() {
		ticks, seeds = 30*sim.TPS, 3
	}
	for _, seats := range []int{2, 4, 6} {
		for seed := range seeds {
			rep := Run(t, RunConfig{Seats: seats, Picks: CastOf(seed, seats), Seed: seed, Ticks: ticks + 400,
				Drivers: bullies(seed + 7*uint64(seats)), Scene: gatherings(seed)})
			t.Logf("%d seats, seed %d %v: %d casts, %d forced, frames mean %d B, max %d B, up to %d events", seats, seed,
				CastOf(seed, seats), rep.Casts, rep.Forced, rep.MeanFrameBytes, rep.MaxFrameBytes, rep.MaxEvents)
			if rep.MaxFrameBytes > 1700 || rep.Casts == 0 || rep.MaxEvents > rules.MaxFrameEvents {
				t.Errorf("a frame of %d B with %d events; %d casts", rep.MaxFrameBytes, rep.MaxEvents, rep.Casts)
			}
		}
	}
}
