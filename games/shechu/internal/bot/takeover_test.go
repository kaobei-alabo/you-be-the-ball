package bot

import (
	"slices"
	"testing"
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/framework/gametest"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/devdrive"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/sim"
)

// dropRun is one 1v1 of two people through the wrapper in which seat 1
// (red) drops and perhaps comes back.
type dropRun struct {
	opts  []rules.Option
	me    devdrive.Driver                    // seat 0's keys
	them  devdrive.Driver                    // seat 1's keys while they are there
	drop  func(p *rules.Picture) bool        // when seat 1 drops (nil: before the first step)
	back  func(p *rules.Picture, n int) bool // when it comes back, n steps after the drop (nil: never)
	until func(p *rules.Picture) bool        // when to stop
	limit int                                // steps at most
}

// dropSeen is what a dropRun saw.
type dropSeen struct {
	hashes             []uint64
	dropAt, firstStand int // steps: the drop, the first picture with a stand-in (-1 none)
	standPhase         rules.Phase
	backAt             int  // the step of the Back, -1 none
	moved              bool // the 社畜 moved while a stand-in had it
	lockLeft           int  // seat 1's Pick lock: ticks left on the timer (-1 none)
	lockByStand        bool // … made by the stand-in
	ended              bool // the until condition was met
}

// run plays r, checking on every step that nothing stands in a solid, that
// the rules never see seat 1 away after the Gather, that the picture's mark
// is the wrapper's stand-in, that the stand-in takes over only after its
// grace, and that the person's own keys play the seat the step after Back.
func (r dropRun) run(t *testing.T) dropSeen {
	t.Helper()
	setup := gametest.Setup(rules.Info.ID, []string{"a", "b"}, 0)
	setup.Seed = 11
	g := gametest.NewRealtime[rules.Picture, rules.Input, rules.Event](t, Wrap(rules.New(r.opts...)), setup)
	s := rules.StateOf(Unwrap(g.Match))
	seen := dropSeen{dropAt: -1, firstStand: -1, backAt: -1, lockLeft: -1}
	away, wasStand := false, false
	var p *rules.Picture
	var lastX, lastY int16
	if r.drop == nil {
		g.Match.Away(1)
		away, seen.dropAt = true, 0
	}
	for step := range r.limit {
		if p != nil && r.until(p) {
			seen.ended = true
			return seen
		}
		in := map[game.SeatID]rules.Input{0: r.me.Next(p, 0)}
		if !away {
			in[1] = r.them.Next(p, 1)
		}
		g.Step(in)
		p = &g.State
		if err := s.CheckSolid(); err != nil {
			t.Fatalf("step %d: %v", step, err)
		}
		seen.hashes = append(seen.hashes, s.Hash())
		h := p.Heroes[1]
		stand := h.Flags&FlagStandIn != 0
		if stand != slices.Contains(StandIns(g.Match), 1) {
			t.Fatalf("step %d: the picture's mark %v is not the wrapper's", step, stand)
		}
		if h.Flags&rules.HeroAway != 0 && p.Phase != rules.PhaseGather {
			t.Fatalf("step %d: the rules sent seat 1 去開會 (phase %d)", step, p.Phase)
		}
		if stand && seen.firstStand < 0 {
			seen.firstStand, seen.standPhase = step, p.Phase
			if seen.dropAt > 0 && step-seen.dropAt < dropGrace {
				t.Errorf("the stand-in took over %d steps after the drop, before its grace", step-seen.dropAt)
			}
		}
		if away && !stand && p.Phase != rules.PhaseGather && seen.dropAt > 0 && g.Match.(*match).in[1] != (rules.Input{}) {
			t.Fatalf("step %d: seat 1 in its grace got %+v, want no keys (it stands still)", step, g.Match.(*match).in[1])
		}
		if stand && wasStand && (h.X != lastX || h.Y != lastY) && p.Phase == rules.PhaseFight {
			seen.moved = true
		}
		if seen.lockLeft < 0 && len(p.Pick) > 1 && p.Pick[1].Locked {
			seen.lockLeft, seen.lockByStand = int(p.PhaseLeft), stand
		}
		lastX, lastY, wasStand = h.X, h.Y, stand
		switch {
		case !away && seen.dropAt < 0 && r.drop != nil && r.drop(p):
			g.Match.Away(1)
			away, seen.dropAt = true, step
		case away && r.back != nil && r.back(p, step-seen.dropAt):
			g.Match.Back(1)
			away, seen.backAt = false, step
			r.checkOwnKeys(t, g, step)
		}
	}
	return seen
}

// checkOwnKeys steps once more after Back with seat 1 holding Left and Ab1:
// the rules get Left at once and no Ab1 (held as it came back, not a
// press), and the picture has no stand-in mark; then once with nothing
// from seat 1, which repeats those same keys.
func (r dropRun) checkOwnKeys(t *testing.T, g *gametest.Realtime[rules.Picture, rules.Input, rules.Event], step int) {
	t.Helper()
	gather := g.State.Phase == rules.PhaseGather
	g.Step(map[game.SeatID]rules.Input{0: {}, 1: {Left: true, Ab1: true}})
	got := g.Match.(*match).in[1]
	want := rules.Input{Left: true}
	switch {
	case gather:
		want = rules.Input{Left: true, Ab1: true} // the rules' own Back keeps held keys from casting
	case g.State.Phase == rules.PhasePick:
		want = rules.Input{} // every key in the Pick is a press
	}
	if got != want {
		t.Errorf("step %d, back: the rules got %+v for seat 1, want %+v", step, got, want)
	}
	if !gather {
		// A step with nothing from seat 1 repeats the person's own last
		// keys, never what the stand-in held.
		g.Step(map[game.SeatID]rules.Input{0: {}})
		if got := g.Match.(*match).in[1]; got != want {
			t.Errorf("step %d, back, nothing sent: the rules got %+v for seat 1, want %+v", step+1, got, want)
		}
	}
	if g.State.Heroes[1].Flags&FlagStandIn != 0 {
		t.Errorf("step %d: the stand-in mark is still on after Back", step)
	}
	if err := rules.StateOf(Unwrap(g.Match)).CheckSolid(); err != nil {
		t.Fatal(err)
	}
}

// in is a phase test for a dropRun.
func in(ph rules.Phase) func(p *rules.Picture) bool {
	return func(p *rules.Picture) bool { return p.Phase == ph }
}

// after is n seconds after the drop.
func after(secs float64) func(p *rules.Picture, n int) bool {
	return func(_ *rules.Picture, n int) bool { return n >= int(secs*sim.TPS) }
}

// fightFor is the fight's clock at s seconds.
func fightFor(s int) func(p *rules.Picture) bool {
	return func(p *rules.Picture) bool { return p.Phase == rules.PhaseFight && int(p.Clock) >= s*10 }
}

// TestTakeOverInEveryPhase: seat 1 drops in each phase and comes back (or
// not); a stand-in plays it in between, only through keys, and the hard
// rule holds on every step.
func TestTakeOverInEveryPhase(t *testing.T) {
	picks := rules.Picks(kit.CharSales, kit.CharIntern)
	pick := func() (devdrive.Driver, devdrive.Driver) {
		return devdrive.Picker(kit.CharSales), devdrive.Picker(kit.CharIntern)
	}
	dead := func(p *rules.Picture) bool {
		return p.Phase == rules.PhaseFight && p.Heroes[1].Flags&rules.HeroDead != 0
	}
	cases := []struct {
		name  string
		run   dropRun
		check func(t *testing.T, s dropSeen)
	}{
		{"never arrives", dropRun{until: fightFor(30), limit: 3 * 60 * sim.TPS}, func(t *testing.T, s dropSeen) {
			if s.standPhase != rules.PhasePick || s.firstStand < int(sim.GatherMax)*sim.TPS {
				t.Errorf("the stand-in came at step %d in phase %d, want the Pick after the Gather's wait", s.firstStand, s.standPhase)
			}
			if !s.lockByStand || s.lockLeft <= 0 || s.lockLeft > pickLate {
				t.Errorf("seat 1 locked with %d ticks left (by the stand-in %v): want the stand-in, near the end", s.lockLeft, s.lockByStand)
			}
			if !s.moved {
				t.Error("the stand-in never walked the 社畜")
			}
		}},
		{"arrives during the Gather", dropRun{back: after(5), until: in(rules.PhaseLineup), limit: 2 * 60 * sim.TPS}, func(t *testing.T, s dropSeen) {
			if s.firstStand >= 0 || s.lockByStand || s.lockLeft < 0 {
				t.Errorf("a late arrival was stood in for (step %d) or did not pick (lock %d ticks left)", s.firstStand, s.lockLeft)
			}
		}},
		{"drops in the Pick, back in time", dropRun{drop: in(rules.PhasePick), back: after(3), until: in(rules.PhaseLineup), limit: 2 * 60 * sim.TPS}, func(t *testing.T, s dropSeen) {
			if s.lockByStand || s.lockLeft < 0 {
				t.Errorf("the stand-in picked for a person who came back (lock %d ticks left)", s.lockLeft)
			}
		}},
		{"drops in the Pick for good", dropRun{drop: in(rules.PhasePick), until: fightFor(20), limit: 3 * 60 * sim.TPS}, func(t *testing.T, s dropSeen) {
			if !s.lockByStand || s.lockLeft <= 0 {
				t.Errorf("the stand-in did not lock before the timer (%d ticks left, by it %v)", s.lockLeft, s.lockByStand)
			}
		}},
		{"drops in the Lineup", dropRun{drop: in(rules.PhaseLineup), back: func(p *rules.Picture, _ int) bool { return fightFor(5)(p) }, until: fightFor(10), limit: 3 * 60 * sim.TPS}, nil},
		{"drops in the fight", dropRun{opts: []rules.Option{picks}, drop: fightFor(10), back: after(20), until: fightFor(40), limit: 2 * 60 * sim.TPS}, func(t *testing.T, s dropSeen) {
			if !s.moved || s.standPhase != rules.PhaseFight {
				t.Error("the stand-in did not play the fight")
			}
		}},
		{"drops while dead", dropRun{opts: []rules.Option{picks}, them: devdrive.Lane(1), drop: dead, back: after(25), until: func(p *rules.Picture) bool { return false }, limit: 6 * 60 * sim.TPS}, func(t *testing.T, s dropSeen) {
			if s.dropAt < 0 || s.backAt < 0 || !s.moved {
				t.Errorf("drop %d, back %d, moved %v: seat 1 never died, or its stand-in never respawned and walked", s.dropAt, s.backAt, s.moved)
			}
		}},
		{"drops near the end", dropRun{opts: []rules.Option{picks, rules.StartAt(19*time.Minute + 50*time.Second)}, drop: fightFor(19*60 + 52),
			back: func(p *rules.Picture, _ int) bool { return p.Phase == rules.PhaseEnding && p.PhaseLeft < 7*sim.TPS }, until: func(p *rules.Picture) bool { return false }, limit: 40 * sim.TPS}, func(t *testing.T, s dropSeen) {
			if s.backAt < 0 {
				t.Error("the Ending was not reached")
			}
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := c.run
			r.me, r.them = pick()
			if c.run.them != nil {
				r.them = c.run.them
			}
			if r.until == nil {
				r.until = func(*rules.Picture) bool { return false }
			}
			s := r.run(t)
			if r.drop != nil && s.dropAt < 0 {
				t.Fatal("seat 1 never dropped")
			}
			if r.back != nil && s.dropAt >= 0 && s.backAt < 0 {
				t.Error("seat 1 never came back")
			}
			if c.check != nil {
				c.check(t, s)
			}
		})
	}
}

// TestTakeOverIsDeterministic: the same seed and the same drops play the
// same match, step for step.
func TestTakeOverIsDeterministic(t *testing.T) {
	mk := func() dropRun {
		return dropRun{opts: []rules.Option{rules.Picks(kit.CharSales, kit.CharIntern)}, me: devdrive.Chaos(1), them: devdrive.Chaos(2),
			drop: fightFor(5), back: after(15), until: fightFor(30), limit: 2 * 60 * sim.TPS}
	}
	a, b := mk().run(t), mk().run(t)
	if !slices.Equal(a.hashes, b.hashes) || a.firstStand != b.firstStand {
		t.Fatal("the same drops played two different matches")
	}
}

// TestDropBeforeTheGraceIsNoTakeOver: a link that blinks for less than
// dropGrace never hands the seat to a stand-in; the 社畜 stands still
// meanwhile.
func TestDropBeforeTheGraceIsNoTakeOver(t *testing.T) {
	r := dropRun{opts: []rules.Option{rules.Picks(kit.CharSales, kit.CharIntern)}, me: devdrive.Stand(), them: devdrive.Lane(1),
		drop: fightFor(5), back: func(_ *rules.Picture, n int) bool { return n >= dropGrace-1 }, until: fightFor(12), limit: 2 * 60 * sim.TPS}
	if s := r.run(t); s.firstStand >= 0 {
		t.Errorf("a %d-step blink got a stand-in at step %d", dropGrace-1, s.firstStand)
	}
}

// TestComputerSeatsAreNeverStoodIn: Away and Back for a seat the room gave
// the computer change nothing (the framework never sends them; a stray
// one is ignored).
func TestComputerSeatsAreNeverStoodIn(t *testing.T) {
	setup := gametest.Setup(rules.Info.ID, []string{"me"}, 1)
	m, err := Wrap(rules.New(rules.Picks(kit.CharSales, kit.CharIntern))).NewMatch(setup)
	if err != nil {
		t.Fatal(err)
	}
	m.Away(1)
	for range 20 * sim.TPS {
		p, _ := m.Step(map[game.SeatID]rules.Input{0: {}})
		if p.Heroes[1].Flags&(FlagStandIn|rules.HeroAway) != 0 {
			t.Fatalf("the computer seat's flags became %08b", p.Heroes[1].Flags)
		}
	}
	m.Back(1)
	if !slices.Equal(CrewOf(m).Seats(), []game.SeatID{1}) {
		t.Errorf("the crew plays %v", CrewOf(m).Seats())
	}
}
