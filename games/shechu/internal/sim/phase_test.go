package sim

import (
	"encoding/json"
	"testing"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// kinds is the kinds of evs, in order.
func kinds(evs []Event) []EvKind {
	var out []EvKind
	for _, e := range evs {
		out = append(out, e.K)
	}
	return out
}

func TestPhasesOfAWalkingMatch(t *testing.T) {
	s := newT(6, 1)
	if s.Phase != PhaseGather {
		t.Fatalf("starts in %d", s.Phase)
	}
	var seen []Event
	seen = append(seen, stepT(t, s, [6]Keys{})...)
	if s.Phase != PhasePick {
		t.Fatalf("everyone is here, but the phase is %d", s.Phase)
	}
	stepT(t, s, [6]Keys{})
	lineup := 0
	for s.Phase == PhaseLineup {
		lineup++
		seen = append(seen, stepT(t, s, [6]Keys{KeyUp, KeyUp, KeyUp, KeyUp, KeyUp, KeyUp})...)
	}
	if lineup != int(Ticks(LineupTime)) || s.Phase != PhaseCountdown {
		t.Fatalf("the Lineup took %d ticks into phase %d", lineup, s.Phase)
	}
	var taken [kit.NChars]bool
	for i := range 6 {
		h := &s.Heroes[i]
		if !h.Body.Live() || h.Body.Pos() != s.homeOf(i) || taken[h.Char] || h.HP != kit.Get(h.Char).HP {
			t.Errorf("seat %d: live %v at %v char %d (twice: %v) HP %v", i, h.Body.Live(), h.Body.Pos(), h.Char, taken[h.Char], h.HP)
		}
		taken[h.Char] = true
	}
	countdown := 0
	for s.Phase == PhaseCountdown {
		countdown++
		seen = append(seen, stepT(t, s, [6]Keys{KeyUp, KeyUp, KeyUp, KeyUp, KeyUp, KeyUp})...)
	}
	if countdown != int(Ticks(CountdownTime)) || s.Phase != PhaseFight {
		t.Errorf("the countdown took %d ticks into phase %d", countdown, s.Phase)
	}
	for i := range 6 {
		if h := &s.Heroes[i]; h.Body.Pos() != s.homeOf(i) {
			t.Errorf("seat %d walked during the countdown", i)
		}
	}
	var ns []int16
	for _, e := range seen {
		if e.K == EvCountdown {
			ns = append(ns, e.N)
		}
	}
	if len(ns) != 3 || ns[0] != 3 || ns[1] != 2 || ns[2] != 1 || seen[len(seen)-1].K != EvGo {
		t.Errorf("events %v, countdown %v", kinds(seen), ns)
	}
}

// TestGatherWaitsForEveryone: a seat that has not joined holds Gather
// until it is Back, at most GatherMax; one still away then starts at its
// meeting.
func TestGatherWaitsForEveryone(t *testing.T) {
	s := newT(4, 1)
	s.Away(1)
	s.Away(3)
	for range 60 {
		stepT(t, s, [6]Keys{})
	}
	if s.Phase != PhaseGather {
		t.Fatalf("phase %d with two seats away", s.Phase)
	}
	s.Back(1)
	for s.Phase == PhaseGather {
		stepT(t, s, [6]Keys{})
	}
	if s.Tick != uint32(Ticks(GatherMax)) {
		t.Errorf("Gather ended at tick %d, want %d", s.Tick, Ticks(GatherMax))
	}
	for s.Phase != PhaseCountdown {
		stepT(t, s, [6]Keys{})
	}
	if !s.Heroes[3].Meeting || s.Heroes[1].Meeting {
		t.Errorf("meeting: seat 1 %v, seat 3 %v", s.Heroes[1].Meeting, s.Heroes[3].Meeting)
	}
}

func TestAwayAndBack(t *testing.T) {
	s := newT(2, 1)
	toFight(t, s)
	for range TPS {
		stepT(t, s, [6]Keys{0: KeyUp | KeyRight})
	}
	h := &s.Heroes[0]
	warp := h.Body.WarpN()
	s.Away(0)
	evs := stepT(t, s, [6]Keys{0: KeyUp | KeyRight})
	if !h.Meeting || h.Body.Pos() != world.Get().Respawn[0] || h.Body.WarpN() != warp+1 {
		t.Fatalf("away: meeting %v at %v warp %d", h.Meeting, h.Body.Pos(), h.Body.WarpN())
	}
	if len(evs) != 1 || evs[0].K != EvMeeting || evs[0].A != h.ID {
		t.Errorf("events %+v", evs)
	}
	for range 30 {
		in := [6]Keys{0: KeyRight}
		present := [6]bool{false, true}
		s.Step(&in, &present) // an away seat sends nothing
	}
	if h.Body.Pos() != world.Get().Respawn[0] {
		t.Error("an away 社畜 walked")
	}
	s.Back(0)
	if h.Away || h.Meeting || h.PrevOK {
		t.Errorf("back: away %v meeting %v prevOK %v", h.Away, h.Meeting, h.PrevOK)
	}
	evs = stepT(t, s, [6]Keys{0: KeyAttack | KeyRight})
	if len(evs) != 1 || evs[0].K != EvBack {
		t.Errorf("events %+v", evs)
	}
	if h.pressed() != 0 {
		t.Error("a key held when coming back counts as pressed")
	}
	if h.Body.Pos() == world.Get().Respawn[0] {
		t.Error("back, but not walking")
	}
}

// TestAMissingInputRepeatsTheLast: a seat that sends nothing for a tick
// keeps holding its keys.
func TestAMissingInputRepeatsTheLast(t *testing.T) {
	s := newT(2, 1)
	toFight(t, s)
	in := [6]Keys{0: KeyRight}
	s.Step(&in, &allPresent)
	p := s.Heroes[0].Body.Pos()
	none := [6]Keys{}
	s.Step(&none, &[6]bool{})
	if got := s.Heroes[0].Body.Pos(); got.X <= p.X {
		t.Errorf("stopped on a missing input: %v then %v", p, got)
	}
	s.Step(&none, &allPresent)
	q := s.Heroes[0].Body.Pos()
	s.Step(&none, &[6]bool{})
	if got := s.Heroes[0].Body.Pos(); got != q || s.Heroes[0].Act != ActIdle {
		t.Errorf("an empty input did not stop it: %v then %v", q, got)
	}
}

// TestLightsOutEndsInADraw: at 20:00 the match goes to the 10 s Ending,
// then Over gives the result.
func TestLightsOutEndsInADraw(t *testing.T) {
	s := New(Config{Seats: 2, Team: alternate(2), Seed: 3, StartAt: LightsOut - 1, Picks: []kit.CharID{kit.CharSales, kit.CharIntern}})
	toFight(t, s)
	for s.Phase == PhaseFight {
		stepT(t, s, [6]Keys{KeyRight, KeyLeft})
	}
	if s.Clock != Ticks(LightsOut) || s.End.Reason != EndDraw || s.End.Loser != world.TeamNeutral {
		t.Fatalf("ended at clock %d: %+v", s.Clock, s.End)
	}
	ending := 0
	for {
		if done, _ := s.Over(); done {
			break
		}
		ending++
		stepT(t, s, [6]Keys{KeyRight, KeyLeft})
		if ending > 10000 {
			t.Fatal("the Ending never ends")
		}
	}
	if ending != int(Ticks(EndingTime)) {
		t.Errorf("Ending took %d ticks, want %d", ending, Ticks(EndingTime))
	}
	_, r := s.Over()
	b, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"winner":"","reason":"draw","seconds":1200,"teams":["blue","red"],"seats":[` +
		`{"seat":0,"char":2,"team":"blue","kills":0,"deaths":0,"assists":0,"damage":0,"building_damage":0,"healing":0,"xp":0,"level":1},` +
		`{"seat":1,"char":4,"team":"red","kills":0,"deaths":0,"assists":0,"damage":0,"building_damage":0,"healing":0,"xp":0,"level":1}],"mvp":-1}` // nobody scored: 本月從缺
	if string(b) != want {
		t.Errorf("result\n%s\nwant\n%s", b, want)
	}
	if evs := s.Step(&[6]Keys{}, &allPresent); evs != nil || s.Phase != PhaseEnding {
		t.Error("a Step after the end changed something")
	}
}

// TestTeammatesStartApart: in 2v2 and 3v3 every 社畜 starts (and goes to
// its meetings) on a spot of its own, feet apart, so two teammates walking
// out the same way are never drawn as one capsule; red's spots are blue's
// turned half round.
func TestTeammatesStartApart(t *testing.T) {
	for _, n := range []int{2, 4, 6} {
		s := newT(n, 1)
		for s.Phase != PhaseCountdown {
			stepT(t, s, [6]Keys{})
		}
		f := world.FootOf(world.KindHero)
		for i := range s.NHeroes {
			a := s.Heroes[i].Body.Pos()
			if a != s.homeOf(i) {
				t.Errorf("%d seats: seat %d spawned at %v, not its home %v", n, i, a, s.homeOf(i))
			}
			for j := range i {
				if b := s.Heroes[j].Body.Pos(); overlap(f.Box(a), f.Box(b)) {
					t.Errorf("%d seats: seats %d and %d start overlapping at %v and %v", n, j, i, a, b)
				}
			}
			if s.Heroes[i].Team == world.TeamBlue && i+1 < s.NHeroes {
				if b := s.Heroes[i+1].Body.Pos(); a.Mirror() != b {
					t.Errorf("%d seats: seat %d at %v is not the twin of seat %d at %v", n, i+1, b, i, a)
				}
			}
		}
	}
}
