package bot

import (
	"slices"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/framework/gametest"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/devdrive"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/sim"
)

// hashes runs a match of g for setup with every person's keys from a
// Chaos driver for ticks, and returns sim's hash after each step, checking
// the hard rule on the host state after every step too.
func hashes(t *testing.T, g Rules, setup game.MatchSetup, ticks int) []uint64 {
	t.Helper()
	r := gametest.NewRealtime[rules.Picture, rules.Input, rules.Event](t, g, setup)
	s := rules.StateOf(Unwrap(r.Match))
	if s == nil {
		t.Fatal("no host state behind the match")
	}
	ds := map[game.SeatID]devdrive.Driver{}
	for _, seat := range setup.Humans() {
		ds[seat.ID] = devdrive.Chaos(uint64(seat.ID) + 1)
	}
	var p *rules.Picture
	out := make([]uint64, 0, ticks)
	for range ticks {
		r.Step(devdrive.Inputs(ds, p))
		p = &r.State
		if err := s.CheckSolid(); err != nil {
			t.Fatalf("tick %d: %v", p.Tick, err)
		}
		out = append(out, s.Hash())
	}
	return out
}

// TestNoComputerSeatsNoChange: with no seat marked Bot and nobody leaving,
// the wrapped match plays exactly as the rules' own, step for step (the
// wrapper is always there, so it can stand in for anyone who drops).
func TestNoComputerSeatsNoChange(t *testing.T) {
	setup := gametest.Setup(rules.Info.ID, []string{"a", "b", "c", "d"}, 0)
	setup.Seed = 5
	opts := []rules.Option{rules.Picks(proofCast(4)...)}
	plain := hashes(t, rules.New(opts...), setup, 40*sim.TPS)
	wrapped := hashes(t, Wrap(rules.New(opts...)), setup, 40*sim.TPS)
	if !slices.Equal(plain, wrapped) {
		t.Fatal("the wrapper changed a match with no computer seats")
	}
	m, err := Wrap(rules.New()).NewMatch(setup)
	if err != nil {
		t.Fatal(err)
	}
	if rules.StateOf(Unwrap(m)) == nil || CrewOf(m) == nil || len(CrewOf(m).Seats()) != 0 {
		t.Error("a match with no computer seats is not the rules' own behind an idle crew")
	}
}

// proofCast is n different 社畜 (melee and ranged).
func proofCast(n int) []kit.CharID {
	return []kit.CharID{kit.CharSales, kit.CharIntern, kit.CharService, kit.CharGeneral, kit.CharMarketing, kit.CharLegal}[:n]
}

// TestPracticeMatch: one person and five computer seats through the
// wrapper, from Gather to the result, the hard rule checked on every
// step; the same seed plays the same match; a person away is stood in
// for and gets the seat back.
func TestPracticeMatch(t *testing.T) {
	if testing.Short() {
		t.Skip("a whole match")
	}
	setup := gametest.Setup(rules.Info.ID, []string{"me"}, 5)
	setup.Seed = 3
	setup.Options = game.Options{OptStrength: StrengthNormal}
	a := practice(t, setup)
	b := practice(t, setup)
	if !slices.Equal(a, b) {
		t.Fatal("the same seed played two different practice matches")
	}
}

// TestPracticeStart is the practice match's start through the wrapper,
// short enough for CI's -race -short run: one person (who locks 工程師)
// and five computer seats from Gather through the Pick to 2:10 of the
// fight. Every seat locks a different 社畜 before the Pick's timer runs
// out, the hard rule holds on every step, and the person away at 2:00 is
// stood in for, then gets the seat back.
func TestPracticeStart(t *testing.T) {
	setup := gametest.Setup(rules.Info.ID, []string{"me"}, 5)
	setup.Seed = 8
	r := gametest.NewRealtime[rules.Picture, rules.Input, rules.Event](t, Wrap(rules.New()), setup)
	s := rules.StateOf(Unwrap(r.Match))
	person := devdrive.Picker(kit.CharEngineer)
	var ab awayAndBack
	var p *rules.Picture
	pickLeft, checked := 0, false
	for range 4 * 60 * sim.TPS {
		r.Step(map[game.SeatID]rules.Input{0: person.Next(p, 0)})
		p = &r.State
		if err := s.CheckSolid(); err != nil {
			t.Fatalf("tick %d: %v", p.Tick, err)
		}
		if p.Phase == rules.PhasePick {
			pickLeft = int(p.PhaseLeft)
		}
		if p.Phase == rules.PhaseLineup && !checked {
			checked = true
			checkPracticePicks(t, p.Pick, pickLeft)
		}
		ab.step(t, r)
		if p.Phase == rules.PhaseFight && p.Clock >= 1300 {
			t.Logf("2:10 of the fight at tick %d; the Pick ended with %.1f s on its timer", p.Tick, float64(pickLeft)/sim.TPS)
			if ab.stage != 4 {
				t.Errorf("the away and back checks reached stage %d", ab.stage)
			}
			return
		}
	}
	t.Fatal("the practice match did not reach 2:10")
}

// checkPracticePicks: the person has 工程師, every seat locked, and no
// 社畜 twice; the Pick ended with left ticks still on its timer, so the
// seats locked themselves rather than the timer for them.
func checkPracticePicks(t *testing.T, picks []rules.PickPic, left int) {
	t.Helper()
	if picks[0].Char != int8(kit.CharEngineer) {
		t.Errorf("the person got %d, not 工程師", picks[0].Char)
	}
	if left <= sim.TPS {
		t.Errorf("the Pick ended with %d ticks on its timer: the timer locked for the seats", left)
	}
	seen := map[int8]bool{}
	for i, pp := range picks {
		if !pp.Locked || seen[pp.Char] {
			t.Errorf("seat %d: locked %v, 社畜 %d (taken twice: %v)", i, pp.Locked, pp.Char, seen[pp.Char])
		}
		seen[pp.Char] = true
	}
	if len(picks) != 6 {
		t.Errorf("%d seats picked", len(picks))
	}
}

// practice plays setup through the wrapper until it is over, the person
// at seat 0 standing still (and away for a few seconds at 2:00), and
// returns the hashes.
func practice(t *testing.T, setup game.MatchSetup) []uint64 {
	t.Helper()
	r := gametest.NewRealtime[rules.Picture, rules.Input, rules.Event](t, Wrap(rules.New()), setup)
	s := rules.StateOf(Unwrap(r.Match))
	c := CrewOf(r.Match)
	if c == nil || !slices.Equal(c.Seats(), []game.SeatID{1, 2, 3, 4, 5}) || c.seats[0].str != StrengthOf(StrengthNormal) {
		t.Fatalf("the crew plays %v", c.Seats())
	}
	var out []uint64
	var ab awayAndBack
	for range 22 * 60 * sim.TPS {
		if done, res := r.Match.Over(); done {
			if _, err := rules.DecodeResult(res); err != nil {
				t.Fatal(err)
			}
			if ab.stage != 4 {
				t.Errorf("the away and back checks reached stage %d", ab.stage)
			}
			return out
		}
		in := map[game.SeatID]rules.Input{0: {}, 3: {Up: true, Ab1: true}} // seat 3 is the computer's: ignored
		r.Step(in)
		if err := s.CheckSolid(); err != nil {
			t.Fatalf("tick %d: %v", r.State.Tick, err)
		}
		ab.step(t, r)
		out = append(out, s.Hash())
	}
	t.Fatal("the practice match did not end by 22:00")
	return nil
}

// awayAndBack drops the person at 2:00 and brings it back 5 s later,
// checking in between that the picture shows a stand-in on the seat (and
// never 去開會), and after it that the seat is the person's again.
type awayAndBack struct{ stage int }

func (a *awayAndBack) step(t *testing.T, r *gametest.Realtime[rules.Picture, rules.Input, rules.Event]) {
	t.Helper()
	clock := r.State.Clock
	switch {
	case a.stage == 0 && clock >= 1200 && r.State.Phase == rules.PhaseFight:
		r.Match.Away(0)
		a.stage++
	case a.stage == 1 && clock >= 1230:
		if f := r.State.Heroes[0].Flags; f&FlagStandIn == 0 || f&rules.HeroAway != 0 {
			t.Errorf("3 s after Away the seat's flags are %08b: no stand-in", f)
		}
		a.stage++
	case a.stage == 2 && clock >= 1250:
		r.Match.Back(0)
		a.stage++
	case a.stage == 3 && clock >= 1260:
		if f := r.State.Heroes[0].Flags; f&(FlagStandIn|rules.HeroAway) != 0 {
			t.Errorf("after Back the seat's flags are %08b", f)
		}
		a.stage++
	}
}

// TestComputerSeatsIgnoreCallersKeys: keys a caller sends for a computer
// seat never reach the match, so only the crew plays it.
func TestComputerSeatsIgnoreCallersKeys(t *testing.T) {
	setup := gametest.Setup(rules.Info.ID, []string{"me"}, 1)
	m, err := Wrap(rules.New(rules.Picks(kit.CharSales, kit.CharIntern))).NewMatch(setup)
	if err != nil {
		t.Fatal(err)
	}
	w := m.(*match)
	w.Step(map[game.SeatID]rules.Input{0: {Left: true}, 1: {Up: true, Ab3: true}})
	if got := w.in[1]; got != (rules.Input{}) {
		t.Errorf("the computer seat was sent the caller's %+v", got)
	}
	if got := w.in[0]; got != (rules.Input{Left: true}) {
		t.Errorf("the person's keys became %+v", got)
	}
}

// TestStrengthFromTheRoom: the room option picks the preset, an unknown
// value is Easy, and WithStrength overrides the room.
func TestStrengthFromTheRoom(t *testing.T) {
	cases := []struct {
		name string
		opt  game.Options
		with []Option
		want int
	}{
		{"none set: 簡單", nil, nil, StrengthEasy},
		{"普通", game.Options{OptStrength: StrengthNormal}, nil, StrengthNormal},
		{"out of range: 簡單", game.Options{OptStrength: 7}, nil, StrengthEasy},
		{"forced", game.Options{OptStrength: StrengthEasy}, []Option{WithStrength(StrengthNormal)}, StrengthNormal},
	}
	for _, c := range cases {
		setup := gametest.Setup(rules.Info.ID, []string{"me"}, 1)
		setup.Options = c.opt
		m, err := Wrap(rules.New(), c.with...).NewMatch(setup)
		if err != nil {
			t.Fatal(err)
		}
		if got := CrewOf(m).seats[0].str; got != StrengthOf(c.want) {
			t.Errorf("%s: strength %+v", c.name, got)
		}
	}
}

// TestTheOptionKeyAgrees: the rules' room option under OptStrength has
// the label and choices here, so the wrapper reads what the room set; and
// the rules take computer seats (Info.Bots) with the option there, or
// Info.Resolve would drop the key and every match would play 簡單.
func TestTheOptionKeyAgrees(t *testing.T) {
	o, ok := rules.Info.Option(OptStrength)
	if !ok || !rules.Info.Bots {
		t.Fatalf("rules.Info: computer seats %v, option %q present %v; want both", rules.Info.Bots, OptStrength, ok)
	}
	if o.Label != StrengthLabel || !slices.Equal(o.Choices, StrengthChoices) || o.Default != StrengthEasy {
		t.Errorf("the rules' %q is %q %v (default %d), the wrapper reads %q %v (default %d)",
			OptStrength, o.Label, o.Choices, o.Default, StrengthLabel, StrengthChoices, StrengthEasy)
	}
}

// adjustingRules are rules with option linking of their own.
type adjustingRules struct{ Rules }

func (adjustingRules) Adjust(o game.Options, changed string) game.Options {
	o["linked"] = len(changed)
	return o
}

// TestAdjustPassesThrough: wrapping rules keeps their option linking, and
// rules without one get the options back as they were.
func TestAdjustPassesThrough(t *testing.T) {
	a, ok := Wrap(adjustingRules{rules.New()}).(game.Adjuster)
	if !ok {
		t.Fatal("the wrapped rules are no game.Adjuster")
	}
	if got := a.Adjust(game.Options{}, "abc"); got["linked"] != 3 {
		t.Errorf("the inner Adjust was not called: %v", got)
	}
	plain := Wrap(rules.New()).(game.Adjuster)
	if got := plain.Adjust(game.Options{"pick": 1}, "pick"); len(got) != 1 || got["pick"] != 1 {
		t.Errorf("rules without Adjust: options became %v", got)
	}
}

// TestNames: people keep their names; computer seats are 電腦 1, 2 …
func TestNames(t *testing.T) {
	setup := gametest.Setup(rules.Info.ID, []string{"小明"}, 3)
	if got, want := Names(setup), []string{"小明", "電腦 1", "電腦 2", "電腦 3"}; !slices.Equal(got, want) {
		t.Errorf("names %v, want %v", got, want)
	}
}

// TestAPeerNameCannotClash: a person whose peer is what the wrapper would
// give a computer seat does not share a seat with it.
func TestAPeerNameCannotClash(t *testing.T) {
	setup := gametest.Setup(rules.Info.ID, []string{"computer-1"}, 1)
	in := asPlayers(setup)
	if err := in.Validate(); err != nil {
		t.Fatal(err)
	}
	if in.Seats[1].Peer == "computer-1" || in.Seats[1].Bot || !setup.Seats[1].Bot {
		t.Errorf("seats %+v (the setup's %+v)", in.Seats, setup.Seats)
	}
}

// TestStrengthsForTheScreens: the strengths the screens show, from the
// room's option and who sits where.
func TestStrengthsForTheScreens(t *testing.T) {
	cases := []struct {
		name              string
		people, bots, opt int
		foes, mates       int
		has               bool
	}{
		{"practice at 簡單: teammates 普通", 1, 5, StrengthEasy, StrengthEasy, StrengthNormal, true},
		{"practice at 普通", 1, 5, StrengthNormal, StrengthNormal, StrengthNormal, true},
		{"people on both sides at 簡單", 2, 4, StrengthEasy, StrengthEasy, StrengthEasy, true},
		{"no computer seats", 2, 0, StrengthEasy, StrengthEasy, StrengthEasy, false},
	}
	for _, k := range cases {
		names := []string{"a", "b", "c"}[:k.people]
		s := gametest.Setup(rules.Info.ID, names, k.bots)
		s.Options = game.Options{OptStrength: k.opt}
		foes, mates, has := Strengths(s)
		if foes != k.foes || mates != k.mates || has != k.has {
			t.Errorf("%s: %d %d %v, want %d %d %v", k.name, foes, mates, has, k.foes, k.mates, k.has)
		}
	}
}
