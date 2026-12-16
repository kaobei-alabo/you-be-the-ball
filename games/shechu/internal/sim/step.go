package sim

import (
	"fmt"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/phys"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// New starts a match in Gather. cfg must have an even number of seats from
// 2 to MaxSeats and a team for each, and Picks nil or one 社畜 per seat
// (package rules checks all of it before it calls New); anything else is a
// bug in the caller and panics.
//
// Every seat holds a 社畜 from the start (its fixed pick, so the state is
// always whole) until the Pick phase gives the real one; the bodies join
// the world when the Countdown starts.
func New(cfg Config) *State {
	if cfg.Seats < 2 || cfg.Seats > MaxSeats || cfg.Seats%2 != 0 || len(cfg.Team) != cfg.Seats ||
		cfg.Picks != nil && len(cfg.Picks) != cfg.Seats {
		panic(fmt.Sprintf("sim: %d seats with %d teams and %d picks", cfg.Seats, len(cfg.Team), len(cfg.Picks)))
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
		h.Seat = int8(i)
		s.SetChar(i, fixedPick[i])
		h.Facing, h.Walked = homeFacing[t], homeFacing[t]
	}
	s.initBuildings()
	s.initCamps()
	return s
}

// Step runs one tick with every seat's held keys (in) and whether the seat
// sent any this tick (present), and returns the tick's events. A seat that
// sent nothing keeps holding what it held: a missing input repeats the
// last. The order of a tick is architecture 4.3.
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
	case PhasePick:
		s.stepPick()
	case PhaseLineup:
		s.stepLineup()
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
// so keys already held when a seat comes back never cast. They are kept
// for this tick in s.press: the Pick phase moves cursors and locks on
// them; the fight casts on the ability keys' presses (cast.go), and
// Attack works on the held key. Presses outside Pick and Fight (Lineup,
// Countdown, Ending) are dropped.
func (s *State) readKeys(in *[6]Keys, present *[6]bool) {
	for i := range s.NHeroes {
		h := &s.Heroes[i]
		if present[i] && !h.Away {
			h.Keys = in[i]
		}
		s.press[i] = 0
		if s.Phase == PhasePick || s.Phase == PhaseFight && !h.Dead {
			s.press[i] = h.pressed()
		}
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
		s.startPick()
	}
}

// startCountdown puts every 社畜 at its team's respawn point (through
// phys, as every move) at full health and counts 3-2-1. A seat still away
// is put there too, already 去開會.
func (s *State) startCountdown() {
	s.Phase, s.PhaseT = PhaseCountdown, Ticks(CountdownTime)
	for i := range s.NHeroes {
		h := &s.Heroes[i]
		s.Space.Spawn(&h.Body, world.KindHero, world.LayerWalk, s.homeOf(i), s.Tick)
		h.Meeting = h.Away
		h.Keys, h.Act = 0, ActIdle
		h.HP = h.MaxHP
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
		for i := range s.Bldg {
			s.Bldg[i].Locked = s.lockedNow(i)
		}
		s.updateProtection()
		s.emit(Event{K: EvGo})
	case s.PhaseT%TPS == 0:
		s.emit(Event{K: EvCountdown, N: int16(s.PhaseT / TPS)})
	}
}

// stepFight is one tick of the fight, in the order of architecture 4.3
// (step 0, the keys, is Step's). The minion seams are wave.go's, the
// camps' camp.go's and creature.go's.
func (s *State) stepFight() {
	s.Clock++               // 1
	s.clockEvents()         // 1: 14:00, 15:00, 19:00
	s.meetings()            // 2: away 社畜 go to their meeting
	s.waves()               // 2
	s.campSpawns()          // 2: camps appear once nothing stands in their way
	s.respawns()            // 2
	s.statusTicks()         // 3: statuses, control, cooldowns, zones, last tick's pans
	s.heals()               // 3: regeneration, 總公司 and 人資
	s.heroCasts()           // 4: presses, wind-ups, releases
	s.heroAttacks()         // 4
	s.minions()             // 5
	s.creatures()           // 6: camps think, creatures fade home or strike
	s.buildings()           // 7
	s.moveHeroes()          // 8
	s.moveMinions()         // 8
	s.moveCreatures()       // 8
	s.arrivals()            // 8: the ends of the 社畜's own moves
	s.flights()             // 9: shots …
	s.drops()               // 9: … and the areas that land later
	s.resolveHits()         // 10
	s.deaths()              // 11
	s.endRules()            // 12
	s.settleDisplacements() // any asked for after step 8 move from the next tick's
}

// clockEvents is the clock's alerts: the 末班捷運 countdown at 14:00,
// 末班捷運 at 15:00 (both 總公司 open at once; the rules that change read
// the clock) and the 熄燈倒數 at 19:00. Event.N is the Alert.
func (s *State) clockEvents() {
	switch s.Clock {
	case Ticks(TrainSoon):
		s.emit(Event{K: EvAlert, N: int16(AlertTrainSoon)})
	case Ticks(LastTrain):
		s.emit(Event{K: EvAlert, N: int16(AlertLastTrain)})
	case Ticks(LightsSoon):
		s.emit(Event{K: EvAlert, N: int16(AlertLightsSoon)})
	}
}

// stepEnding lets the Ending run out, keys ignored; then Over is true.
func (s *State) stepEnding() {
	s.meetings()
	s.PhaseT--
	if s.PhaseT <= 0 {
		s.PhaseT, s.over = 0, true
	}
}
