package sim

import (
	"reflect"
	"testing"
)

func TestCountdownEventsAndTimerPause(t *testing.T) {
	s, _ := New(Setup{Seed: 5, Roles: roles(3), P1: 1})
	want := map[int]Event{
		0:                  EvCountdown{N: 3},
		TPS:                EvCountdown{N: 2},
		2 * TPS:            EvCountdown{N: 1},
		CountdownTicks - 1: EvGo{},
	}
	for i := 0; i < CountdownTicks; i++ {
		var evs []Event
		s, evs = Step(s, Frame{})
		var got Event
		if len(evs) > 0 {
			got = evs[0]
		}
		if !reflect.DeepEqual(got, want[i]) {
			t.Fatalf("tick %d: events %v, want %v", i, evs, want[i])
		}
		if s.PlayTicks != 0 {
			t.Fatalf("tick %d: PlayTicks = %d during countdown", i, s.PlayTicks)
		}
	}
	if s.Phase != PhasePlaying {
		t.Fatalf("phase = %v after countdown, want Playing", s.Phase)
	}
	s, _ = Step(s, Frame{})
	if s.PlayTicks != 1 {
		t.Errorf("PlayTicks = %d after first playing tick, want 1", s.PlayTicks)
	}
}

func TestDeadlineEndsGame(t *testing.T) {
	s := playing(outerAt(RoleBoss, SideLeft, 10), emp(200, 100))
	s.PlayTicks = GameTicks - 1
	next, evs := Step(s, Frame{})
	if next.Phase != PhaseOver || next.Result != ResultInnerWin {
		t.Fatalf("phase/result = %v/%v, want Over/InnerWin", next.Phase, next.Result)
	}
	if !reflect.DeepEqual(evs, []Event{EvGameOver{Result: ResultInnerWin}}) {
		t.Errorf("events = %v", evs)
	}
}

func TestOverIsNoOpExceptTick(t *testing.T) {
	s := playing(ball(SideLeft, Vec{100, 100}, Vec{1, 0}, true), emp(300, 100))
	s.Phase, s.Result, s.Tick = PhaseOver, ResultInnerWin, 7
	next, evs := Step(s, inputs(2, 1, Input{Right: true}))
	want := s.Clone()
	want.Tick = 8
	if !reflect.DeepEqual(next, want) || len(evs) != 0 {
		t.Errorf("Over step changed state or emitted %v", evs)
	}
}

// hitSetup returns a state where actor 0 (a ball) hits actor 1 next tick.
// extra actors are appended after the victim.
func hitSetup(extra ...Actor) State {
	actors := append([]Actor{
		ball(SideLeft, Vec{80, 100}, Vec{1, 0}, true),
		emp(95, 100),
	}, extra...)
	s := playing(actors...)
	s.PlayTicks = 10 * TicksPerDay
	return s
}

func TestHitStopAndCinematicDurations(t *testing.T) {
	s := hitSetup(outerAt(RoleBoss, SideRight, 30), emp(300, 150))
	s, evs := Step(s, Frame{})
	if s.Phase != PhaseHitStop || countType[EvHit](evs) != 1 {
		t.Fatalf("after hit: phase %v events %v", s.Phase, evs)
	}
	play := s.PlayTicks
	frozen := s.Clone()
	for i := 1; i < HitStopTicks; i++ {
		s, evs = Step(s, inputs(4, 3, Input{Right: true}))
		if s.Phase != PhaseHitStop || len(evs) != 0 {
			t.Fatalf("hit-stop tick %d: phase %v events %v", i, s.Phase, evs)
		}
	}
	if s.Actors[3].Pos != frozen.Actors[3].Pos {
		t.Error("inner actor moved during hit-stop")
	}
	s, evs = Step(s, Frame{})
	if s.Phase != PhaseCinematic || countType[EvCinematic](evs) != 1 {
		t.Fatalf("after hit-stop: phase %v events %v", s.Phase, evs)
	}
	for i := 1; i < CinematicTicks; i++ {
		s, _ = Step(s, Frame{})
		if s.Phase != PhaseCinematic {
			t.Fatalf("cinematic ended early at tick %d", i)
		}
	}
	s, evs = Step(s, Frame{})
	if s.Phase != PhaseCountdown || countType[EvReassign](evs) != 1 {
		t.Fatalf("after cinematic: phase %v events %v", s.Phase, evs)
	}
	if s.PlayTicks != play {
		t.Errorf("PlayTicks advanced from %d to %d while frozen", play, s.PlayTicks)
	}
	if s.CinematicsShown != 1 {
		t.Errorf("CinematicsShown = %d, want 1", s.CinematicsShown)
	}
}

func TestCinematicSkip(t *testing.T) {
	tests := []struct {
		name      string
		shown     int
		skippable bool
	}{
		{"first cinematic is unskippable", 0, false},
		{"later cinematics are skippable", 1, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := hitSetup(emp(300, 150))
			s.CinematicsShown = tt.shown
			s, _ = run(s, HitStopTicks, Frame{})
			s, evs := Step(s, Frame{})
			var ev EvCinematic
			for _, e := range evs {
				if c, ok := e.(EvCinematic); ok {
					ev = c
				}
			}
			if ev.Skippable != tt.skippable {
				t.Errorf("Skippable = %v, want %v", ev.Skippable, tt.skippable)
			}
			s, _ = Step(s, Frame{Skip: true})
			ended := s.Phase != PhaseCinematic
			if ended != tt.skippable {
				t.Errorf("skip ended cinematic = %v, want %v", ended, tt.skippable)
			}
			if ended && s.CinematicsShown != tt.shown+1 {
				t.Errorf("CinematicsShown = %d, want %d", s.CinematicsShown, tt.shown+1)
			}
		})
	}
}

func TestHitRecordsInfo(t *testing.T) {
	s := hitSetup(emp(300, 150))
	day := s.DaysLeft()
	next, evs := Step(s, Frame{})
	if !next.HasHit || next.LastHit.Victim != 1 || next.LastHit.By != 0 || next.LastHit.Day != day {
		t.Fatalf("LastHit = %+v HasHit %v", next.LastHit, next.HasHit)
	}
	if d := next.LastHit.Dog; d != 0 && d != 1 {
		t.Errorf("Dog = %d, want 0 or 1", d)
	}
	if !reflect.DeepEqual(evs, []Event{EvHit{Hit: next.LastHit}}) {
		t.Errorf("events = %v", evs)
	}
	v := next.Actors[1]
	if v.Zone != ZoneOuter || v.OutDay != day {
		t.Errorf("victim zone/outday = %v/%d, want Outer/%d", v.Zone, v.OutDay, day)
	}
	if next.Actors[0].Hits != 1 {
		t.Errorf("ball Hits = %d, want 1", next.Actors[0].Hits)
	}
}

// finishCinematic steps a just-hit state through hit-stop and the cinematic.
func finishCinematic(s State) (State, []Event) {
	return run(s, HitStopTicks+CinematicTicks, Frame{})
}

func TestEndConditionsAfterHit(t *testing.T) {
	tests := []struct {
		name       string
		extra      []Actor
		play       int
		wantPhase  Phase
		wantResult Result
	}{
		{"last employee hit: outer wins", nil, 100, PhaseOver, ResultOuterWin},
		{"others remain: play resumes", []Actor{emp(300, 150)}, 100, PhaseCountdown, ResultNone},
		{"hit on deadline tick, last employee: outer wins", nil, GameTicks - 1, PhaseOver, ResultOuterWin},
		{"hit on deadline tick, others remain: inner wins after cinematic", []Actor{emp(300, 150)}, GameTicks - 1, PhaseOver, ResultInnerWin},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := hitSetup(tt.extra...)
			s.PlayTicks = tt.play
			next, evs := Step(s, Frame{})
			if next.Phase != PhaseHitStop {
				t.Fatalf("hit tick: phase %v, want HitStop (hit beats deadline)", next.Phase)
			}
			end, evs2 := finishCinematic(next)
			evs = append(evs, evs2...)
			if end.Phase != tt.wantPhase || end.Result != tt.wantResult {
				t.Errorf("phase/result = %v/%v, want %v/%v", end.Phase, end.Result, tt.wantPhase, tt.wantResult)
			}
			wantOver := 0
			if tt.wantPhase == PhaseOver {
				wantOver = 1
			}
			if n := countType[EvGameOver](evs); n != wantOver {
				t.Errorf("EvGameOver fired %d times, want %d", n, wantOver)
			}
		})
	}
}
