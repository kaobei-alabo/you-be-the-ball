package sim

import (
	"fmt"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/phys"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// New starts a match in Gather. cfg must have an even number of seats from
// 2 to MaxSeats and a team for each (package rules checks both before it
// calls New); anything else is a bug in the caller and panics.
//
// Every 社畜 gets its seat's fixed pick at once (M1 has no Pick phase); its
// body joins the world when the Countdown starts.
func New(cfg Config) *State {
	if cfg.Seats < 2 || cfg.Seats > MaxSeats || cfg.Seats%2 != 0 || len(cfg.Team) != cfg.Seats {
		panic(fmt.Sprintf("sim: %d seats with %d teams", cfg.Seats, len(cfg.Team)))
	}
	s := &State{
		Phase: PhaseGather, PhaseT: Ticks(GatherMax),
		Space: phys.NewSpace(world.Get()), RNG: NewRNG(cfg.Seed ^ seedSalt),
		Cfg: cfg, NHeroes: cfg.Seats,
	}
	for i := range cfg.Seats {
		t := cfg.Team[i]
		if t > world.TeamRed {
			panic(fmt.Sprintf("sim: seat %d on team %d", i, t))
		}
		h := &s.Heroes[i]
		h.ID, h.Kind, h.BK, h.Team = HeroID(i), UnitHero, world.KindHero, t
		h.Seat, h.Char, h.Level = int8(i), fixedPick[i], 1
		h.MaxHP = kit.Get(h.Char).HP
		h.HP = h.MaxHP
		h.Facing = homeFacing[t]
	}
	for i := range s.Bldg {
		s.Bldg[i].ID = uint8(i)
	}
	return s
}

// Step runs one tick with every seat's held keys (in) and whether the seat
// sent any this tick (present), and returns the tick's events. A seat that
// sent nothing keeps holding what it held: a missing input repeats the
// last. The order of a tick is architecture 4.3; M1 has the phases, the
// meetings and walking.
//
// The returned slice is the caller's: nothing in it is touched again.
func (s *State) Step(in *[6]Keys, present *[6]bool) []Event {
	if s.over {
		return nil
	}
	s.Tick++
	s.readKeys(in, present)
	switch s.Phase {
	case PhaseGather:
		s.stepGather()
	case PhaseCountdown:
		s.stepCountdown()
	case PhaseFight:
		s.stepFight()
	case PhaseEnding:
		s.stepEnding()
	}
	return s.takeEvents()
}

// readKeys takes in the held keys, seats in order 0..5 (step 0 of 4.3).
// Presses are edges against the previous tick and only count when PrevOK,
// so keys already held when a seat comes back never cast. M1 has nothing
// to press yet, so the presses are found and dropped.
func (s *State) readKeys(in *[6]Keys, present *[6]bool) {
	for i := range s.NHeroes {
		h := &s.Heroes[i]
		if present[i] && !h.Away {
			h.Keys = in[i]
		}
		_ = h.pressed()
		h.Prev, h.PrevOK = h.Keys, true
	}
}

// pressed is the keys pressed this tick: held now, not held the tick before.
func (h *Hero) pressed() Keys {
	if !h.PrevOK || h.Away || h.Meeting {
		return 0
	}
	return h.Keys &^ h.Prev
}

// emit queues an event of this tick.
func (s *State) emit(e Event) { s.ev = append(s.ev, e) }

// takeEvents hands the queued events to the caller in a slice of their
// own (nil when there are none), so the framework may keep them while the
// next tick reuses the queue.
func (s *State) takeEvents() []Event {
	if len(s.ev) == 0 {
		return nil
	}
	out := make([]Event, len(s.ev))
	copy(out, s.ev)
	s.ev = s.ev[:0]
	return out
}

// stepGather waits for every seat to be Back, at most GatherMax.
func (s *State) stepGather() {
	s.PhaseT--
	all := true
	for i := range s.NHeroes {
		all = all && !s.Heroes[i].Away
	}
	if all || s.PhaseT <= 0 {
		s.startCountdown()
	}
}

// startCountdown puts every 社畜 at its team's respawn point (through
// phys, as every move) and counts 3-2-1. A seat still away is put there
// too, already 去開會.
func (s *State) startCountdown() {
	s.Phase, s.PhaseT = PhaseCountdown, Ticks(CountdownTime)
	for i := range s.NHeroes {
		h := &s.Heroes[i]
		s.Space.Spawn(&h.Body, world.KindHero, world.LayerWalk, s.homeOf(i), s.Tick)
		h.Meeting = h.Away
		h.Keys, h.Act = 0, ActIdle
	}
	s.emit(Event{K: EvCountdown, N: int16(CountdownTime)})
}

// stepCountdown ignores the keys and counts down; at 0 the fight starts.
func (s *State) stepCountdown() {
	s.meetings()
	s.PhaseT--
	switch {
	case s.PhaseT <= 0:
		s.Phase, s.PhaseT = PhaseFight, 0
		s.Clock = Ticks(s.Cfg.StartAt)
		s.emit(Event{K: EvGo})
	case s.PhaseT%TPS == 0:
		s.emit(Event{K: EvCountdown, N: int16(s.PhaseT / TPS)})
	}
}

// stepFight is one tick of the fight: in M1 the clock, the meetings,
// walking and the 20:00 end.
func (s *State) stepFight() {
	s.Clock++
	s.meetings()
	s.moveHeroes()
	s.endRules()
}

// stepEnding lets the Ending run out, keys ignored; then Over is true.
func (s *State) stepEnding() {
	s.meetings()
	s.PhaseT--
	if s.PhaseT <= 0 {
		s.PhaseT, s.over = 0, true
	}
}
