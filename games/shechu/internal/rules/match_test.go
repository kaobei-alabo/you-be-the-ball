package rules

import (
	"slices"
	"testing"
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/framework/gametest"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/sim"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// players is gametest's setup of n players.
func players(n int) game.MatchSetup {
	names := make([]string, n)
	for i := range names {
		names[i] = string(rune('a' + i))
	}
	return gametest.Setup(Info.ID, names, 0)
}

// start runs a match of n players through gametest, as the framework runs it.
func start(t *testing.T, g Game, setup game.MatchSetup) *gametest.Realtime[Picture, Input, Event] {
	t.Helper()
	return gametest.NewRealtime[Picture, Input, Event](t, g, setup)
}

// stepSolid steps r once and fails on any body inside a solid.
func stepSolid(t *testing.T, r *gametest.Realtime[Picture, Input, Event], in map[game.SeatID]Input) []Event {
	t.Helper()
	evs := r.Step(in)
	if err := StateOf(r.Match).CheckSolid(); err != nil {
		t.Fatal(err)
	}
	return evs
}

// toFight steps r with no input until the fight has started.
func toFight(t *testing.T, r *gametest.Realtime[Picture, Input, Event]) {
	t.Helper()
	for r.State.Phase != PhaseFight {
		if r.Frame > 2000 {
			t.Fatal("the fight never started")
		}
		stepSolid(t, r, nil)
	}
}

func TestTeamsOf(t *testing.T) {
	B, R := world.TeamBlue, world.TeamRed
	for _, tc := range []struct {
		n, opt int
		want   []world.Team
	}{
		{2, TeamsAlternate, []world.Team{B, R}},
		{4, TeamsAlternate, []world.Team{B, R, B, R}},
		{6, TeamsAlternate, []world.Team{B, R, B, R, B, R}},
		{2, TeamsHalves, []world.Team{B, R}},
		{4, TeamsHalves, []world.Team{B, B, R, R}},
		{6, TeamsHalves, []world.Team{B, B, B, R, R, R}},
	} {
		s := players(tc.n)
		s.Options = game.Options{OptTeams: tc.opt}
		if got := TeamsOf(s); !slices.Equal(got, tc.want) {
			t.Errorf("%d seats, option %d: %v, want %v", tc.n, tc.opt, got, tc.want)
		}
	}
	if got := TeamsOf(players(4)); !slices.Equal(got, []world.Team{B, R, B, R}) {
		t.Errorf("no option: %v, want 輪流", got)
	}
	for _, n := range []int{2, 4, 6} {
		differs := false
		for seed := range uint64(20) {
			s := players(n)
			s.Seed, s.Options = seed, game.Options{OptTeams: TeamsRandom}
			got := TeamsOf(s)
			blue := 0
			for _, tm := range got {
				if tm == B {
					blue++
				}
			}
			if blue != n/2 || !slices.Equal(got, TeamsOf(s)) {
				t.Errorf("隨機, %d seats, seed %d: %v (not balanced or not stable)", n, seed, got)
			}
			differs = differs || !slices.Equal(got, TeamsOf(players(n)))
		}
		if !differs {
			t.Errorf("隨機 with %d seats never differs from 輪流", n)
		}
	}
}

// TestShortMatches: the framework's own test helper runs a short match of
// 2, 4 and 6 players: Gather, the Pick (nobody presses, so its whole 20 s
// and then the timeout picks), the Lineup, the 3-2-1, then everyone
// walking.
func TestShortMatches(t *testing.T) {
	for _, n := range []int{2, 4, 6} {
		r := start(t, New(), players(n))
		toFight(t, r)
		if r.Frame != 1+int(sim.Ticks(pickTimes[0])+sim.Ticks(sim.LineupTime)+sim.Ticks(sim.CountdownTime)) {
			t.Errorf("%d players: the fight started at frame %d", n, r.Frame)
		}
		from := slices.Clone(r.State.Heroes)
		in := map[game.SeatID]Input{}
		for i := range n {
			in[game.SeatID(i)] = Input{Up: true, Right: i%2 == 0, Left: i%2 == 1, Down: false}
		}
		for range 3 * sim.TPS {
			stepSolid(t, r, in)
		}
		p := r.State
		if len(p.Heroes) != n || p.Phase != PhaseFight || p.V != PictureV {
			t.Fatalf("%d players: picture %+v", n, p)
		}
		for i, h := range p.Heroes {
			if h.Char < 0 || h.Flags != 0 || h.Speed == 0 || h.HP <= 0 || h.HP != h.MaxHP {
				t.Errorf("%d players, seat %d: %+v", n, i, h)
			}
			if h.X == from[i].X && h.Y == from[i].Y {
				t.Errorf("%d players, seat %d did not walk", n, i)
			}
		}
		if done, _ := r.Match.Over(); done {
			t.Errorf("%d players: over after %d frames", n, r.Frame)
		}
	}
}

// TestPicturedPointsAreFree: every pictured whole-pixel point is free for
// the 社畜's foot, and two pictures in a row with the same warp have a free
// hull: exactly what a guest draws and lerps (architecture 3.3, 8.2).
func TestPicturedPointsAreFree(t *testing.T) {
	r := start(t, New(), players(6))
	toFight(t, r)
	sp := StateOf(r.Match).Space
	f := world.FootOf(world.KindHero)
	prev := slices.Clone(r.State.Heroes)
	for frame := range 40 * sim.TPS {
		in := map[game.SeatID]Input{}
		for i := range 6 {
			d := (frame/90 + i*3) % 8
			in[game.SeatID(i)] = dirInput(d)
		}
		stepSolid(t, r, in)
		for i, h := range r.State.Heroes {
			p := world.Pt{X: int32(h.X) * world.Sub, Y: int32(h.Y) * world.Sub}
			q := world.Pt{X: int32(prev[i].X) * world.Sub, Y: int32(prev[i].Y) * world.Sub}
			if !sp.Free(world.LayerWalk, f, p) {
				t.Fatalf("frame %d seat %d: pictured (%d,%d) is not free", frame, i, h.X, h.Y)
			}
			if h.Warp == prev[i].Warp && !sp.FreeHull(world.LayerWalk, f, q, p) {
				t.Fatalf("frame %d seat %d: lerp (%d,%d)→(%d,%d) is not free", frame, i, prev[i].X, prev[i].Y, h.X, h.Y)
			}
		}
		prev = slices.Clone(r.State.Heroes)
	}
}

// dirInput is the arrow keys of direction d (0..7 from east, counter-clockwise).
func dirInput(d int) Input {
	return [8]Input{
		{Right: true}, {Up: true, Right: true}, {Up: true}, {Up: true, Left: true},
		{Left: true}, {Down: true, Left: true}, {Down: true}, {Down: true, Right: true},
	}[d]
}

func TestAwayGoesToAMeeting(t *testing.T) {
	r := start(t, New(), players(2))
	toFight(t, r)
	for range sim.TPS {
		stepSolid(t, r, map[game.SeatID]Input{0: {Right: true}, 1: {Left: true}})
	}
	warp := r.State.Heroes[1].Warp
	r.Match.Away(1)
	evs := stepSolid(t, r, map[game.SeatID]Input{0: {Right: true}})
	h := r.State.Heroes[1]
	rx, ry := world.Get().Respawn[1].PxF()
	if h.Flags&HeroAway == 0 || h.Warp != warp+1 || float64(h.X) != rx || float64(h.Y) != ry {
		t.Errorf("away: %+v", h)
	}
	if len(evs) != 1 || evs[0].K != EvMeeting {
		t.Errorf("events %+v", evs)
	}
	r.Match.Back(1)
	// Keys already held when coming back never cast: holding Ab1 for 100
	// frames is no press at all, and a press after that is one.
	for range 100 {
		stepSolid(t, r, map[game.SeatID]Input{1: {Ab1: true, Left: true}})
	}
	if r.State.Heroes[1].Flags&HeroAway != 0 {
		t.Error("still away after Back")
	}
	if r.State.Heroes[1].X >= h.X {
		t.Error("back, but not walking")
	}
}

// TestRunUntilOver: a match started at 19:59 reaches 20:00, ends in a
// draw and gives valid JSON.
func TestRunUntilOver(t *testing.T) {
	r := start(t, New(StartAt(19*time.Minute+59*time.Second)), players(4))
	res := r.RunUntilOver(5000, func(frame int) map[game.SeatID]Input {
		return map[game.SeatID]Input{0: dirInput(frame / 60 % 8), 3: {Attack: true}}
	})
	got, err := DecodeResult(res)
	if err != nil {
		t.Fatal(err)
	}
	if got.Reason != "draw" || got.Winner != "" || got.Seconds != 1200 || len(got.Seats) != 4 ||
		!slices.Equal(got.Teams, []string{"blue", "red", "blue", "red"}) {
		t.Errorf("result %+v", got)
	}
	if r.State.Phase != PhaseEnding || r.State.End>>2 != EndDraw || r.State.End&3 != uint8(world.TeamNeutral) {
		t.Errorf("last picture: phase %d end %d", r.State.Phase, r.State.End)
	}
	var sawEnd bool
	for _, e := range r.Seen {
		sawEnd = sawEnd || e.K == EvEnd
	}
	if !sawEnd {
		t.Error("no EvEnd")
	}
}

// TestPictureDoesNotAlias: a picture is not changed by the steps after it.
func TestPictureDoesNotAlias(t *testing.T) {
	r := start(t, New(), players(6))
	toFight(t, r)
	stepSolid(t, r, map[game.SeatID]Input{0: {Right: true}})
	p := r.State
	keep := slices.Clone(p.Heroes)
	for range 120 {
		stepSolid(t, r, map[game.SeatID]Input{0: {Up: true}, 1: {Down: true}})
	}
	if !slices.Equal(p.Heroes, keep) {
		t.Error("a later Step changed an earlier picture")
	}
	s := StateOf(r.Match)
	s.Heroes[0].HP = 1
	if keep[0].HP == 1 || p.Heroes[0].HP == 1 {
		t.Error("the picture follows the state")
	}
}

// TestInputsInAnyOrder: the same inputs built in different map orders
// give the same match.
func TestInputsInAnyOrder(t *testing.T) {
	var hashes [2][]uint64
	for run := range 2 {
		r := start(t, New(), players(6))
		for frame := range 30 * sim.TPS {
			in := map[game.SeatID]Input{}
			for k := range 6 {
				i := k
				if run == 1 {
					i = 5 - k
				}
				in[game.SeatID(i)] = dirInput((frame/45 + i) % 8)
			}
			stepSolid(t, r, in)
			hashes[run] = append(hashes[run], StateOf(r.Match).Hash())
		}
	}
	if !slices.Equal(hashes[0], hashes[1]) {
		t.Error("the order inputs were put in the map changed the match")
	}
}

func TestStepAllocs(t *testing.T) {
	r := start(t, New(), players(6))
	toFight(t, r)
	in := map[game.SeatID]Input{0: {Up: true}, 1: {Down: true}, 2: {Left: true}, 3: {Right: true}, 4: {Up: true, Left: true}, 5: {}}
	if n := testing.AllocsPerRun(300, func() { r.Match.Step(in) }); n > 32 {
		t.Errorf("Step and Picture make %.0f allocations, want at most 32", n)
	}
}

func TestStateOfOtherMatches(t *testing.T) {
	if StateOf(nil) != nil {
		t.Error("StateOf(nil) is not nil")
	}
}

func TestComputerSeatsAreRefused(t *testing.T) {
	if _, err := New().NewMatch(gametest.Setup(Info.ID, []string{"a"}, 1)); err == nil {
		t.Error("a computer seat was accepted")
	}
}
