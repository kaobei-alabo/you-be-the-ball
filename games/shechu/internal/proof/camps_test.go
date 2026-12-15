package proof

import (
	"math/rand/v2"
	"strings"
	"testing"
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/devdrive"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/sim"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The camps in the soak (M5): Junglers clearing them, Kiters making them
// reset, Casters and WallHugs among them, the hard rule checked on the
// host and on every picture, creatures included.

// junglers gives the seats Jungler, Kiter, Caster and WallHug drivers in
// turn, each seeded apart.
func junglers(seed uint64) func(game.SeatID) devdrive.Driver {
	return func(s game.SeatID) devdrive.Driver {
		k := seed*16 + uint64(s)
		switch s % 4 {
		case 0:
			return devdrive.Jungler(k)
		case 1:
			return devdrive.Kiter(k)
		case 2:
			return devdrive.Caster(k)
		}
		return devdrive.WallHug(k)
	}
}

// campGatherings stages a fight at a camp every 25 s: every 社畜 in play
// placed (through phys) within 70 px of a random camp's home, so the solid
// creatures and the walkers are in the middle of it.
func campGatherings(seed uint64) func(int, *sim.State) {
	r := rand.New(rand.NewPCG(seed, 0x63616d70))
	return func(_ int, s *sim.State) {
		if s.Phase != rules.PhaseFight || s.Clock%(25*sim.TPS) != 1 {
			return
		}
		home := world.Get().Camps[r.IntN(8)].Home
		foot := world.FootOf(world.KindHero)
		s.Tick++
		for i := range s.NHeroes {
			h := &s.Heroes[i]
			if !h.Body.Live() || h.Dead || h.Away || h.Meeting || h.Forced.Left > 0 {
				continue
			}
			h.Level = max(h.Level, 3)
			p := home.Add(world.PX(float64(r.IntN(141)-70), float64(r.IntN(141)-70)))
			s.Space.Place(&h.Body, p, s.Space.PlaceNear(world.LayerWalk, foot, p, home), s.Tick)
		}
	}
}

// TestCampSoak: every format from 1:00 with the camps up and played by
// the jungle drivers, all 14 社畜 over the seeds: no CheckSolid violation
// and no pictured unit in a solid (Run fails at the first), frames within
// 1.7 KB and 20 events, and the camps were fought.
func TestCampSoak(t *testing.T) {
	ticks, seeds := 5*60*sim.TPS, uint64(5)
	if testing.Short() {
		ticks, seeds = 40*sim.TPS, 2
	}
	for _, seats := range []int{2, 4, 6} {
		for seed := range seeds {
			fought := 0
			rep := Run(t, RunConfig{Seats: seats, Picks: CastOf(seed+3, seats), Seed: seed, Ticks: ticks + 400, Start: time.Minute,
				Drivers: junglers(seed + 5*uint64(seats)), Scene: campScene(campGatherings(seed), &fought)})
			t.Logf("%d seats, seed %d: %d creature-frames awake, frames mean %d B, max %d B, up to %d events",
				seats, seed, fought, rep.MeanFrameBytes, rep.MaxFrameBytes, rep.MaxEvents)
			if rep.MaxFrameBytes > 1700 || rep.MaxEvents > rules.MaxFrameEvents || fought == 0 {
				t.Errorf("a frame of %d B with %d events; %d awake creature-frames", rep.MaxFrameBytes, rep.MaxEvents, fought)
			}
		}
	}
}

// campScene is scene, counting the frames' awake camps into n.
func campScene(scene func(int, *sim.State), n *int) func(int, *sim.State) {
	return func(f int, s *sim.State) {
		scene(f, s)
		for i := range s.Camps {
			if s.Camps[i].Awake {
				*n++
			}
		}
	}
}

// TestRunCatchesACreaturePicturedInASolid: a picture that puts a mug
// inside the blue 總公司 fails Run, naming the tick and the creature.
func TestRunCatchesACreaturePicturedInASolid(t *testing.T) {
	box := world.Get().Buildings[world.HQ(world.TeamBlue)].Box
	canary.host, canary.pic = nil, func(tick int, p *rules.Picture) {
		if tick != breakAt || p.NCreatures() == 0 {
			return
		}
		var out []byte
		for i := range p.NCreatures() {
			c := p.Creature(i)
			if c.Kind == world.KindMug {
				c.X, c.Y = int16((box.X0+box.X1)/2/world.Sub), int16((box.Y0+box.Y1)/2/world.Sub)
			}
			out = rules.AppendUnit(out, c)
		}
		p.Creatures = out
	}
	defer func() { canary.host, canary.pic = nil, nil }()
	f := &failTB{TB: t}
	done := make(chan struct{})
	go func() {
		defer close(done)
		Run(f, RunConfig{Seats: 2, Picks: Cast(2), Seed: 1, Ticks: 600, Start: time.Minute})
	}()
	<-done
	if !strings.Contains(f.msg, "tick") || !strings.Contains(f.msg, "creature") {
		t.Errorf("Run did not report the creature in a solid: %q", f.msg)
	}
}
