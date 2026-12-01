package sim

// Step advances the game by one tick [spec 3–6]. It never modifies s: all
// work happens on a clone, and all randomness is drawn from the clone's RNG.
func Step(s State, f Frame) (State, []Event) {
	next := s.Clone()
	next.Tick++
	var evs []Event
	switch next.Phase {
	case PhaseCountdown:
		evs = stepCountdown(&next, f)
	case PhasePlaying:
		evs = stepPlaying(&next, f)
	case PhaseHitStop:
		evs = stepHitStop(&next, f)
	case PhaseCinematic:
		evs = stepCinematic(&next, f)
	}
	return next, evs
}

// stepCountdown shows 3-2-1 and lets everyone walk; nobody may fire [3.2].
func stepCountdown(s *State, f Frame) []Event {
	var evs []Event
	if s.PhaseTicks > 0 && s.PhaseTicks%TPS == 0 {
		evs = append(evs, EvCountdown{N: s.PhaseTicks / TPS})
	}
	evs = append(evs, moveActors(s, f, false)...)
	s.PhaseTicks--
	if s.PhaseTicks <= 0 {
		s.Phase, s.PhaseTicks = PhasePlaying, 0
		evs = append(evs, EvGo{})
	}
	return evs
}

// stepPlaying runs one tick of play. A hit this tick takes priority over the
// deadline [3.4]; the deadline is then re-checked after the cinematic.
func stepPlaying(s *State, f Frame) []Event {
	evs := moveActors(s, f, true)
	s.PlayTicks++
	flightEvs, hit := flyBalls(s)
	evs = append(evs, flightEvs...)
	if !hit && s.PlayTicks >= GameTicks {
		evs = append(evs, endGame(s, ResultInnerWin))
	}
	return evs
}

// stepHitStop freezes the court for HitStopTicks, then starts the cinematic.
func stepHitStop(s *State, f Frame) []Event {
	freeze(s, f)
	s.PhaseTicks--
	if s.PhaseTicks > 0 {
		return nil
	}
	s.Phase, s.PhaseTicks = PhaseCinematic, CinematicTicks
	return []Event{EvCinematic{Hit: s.LastHit, Skippable: s.CinematicsShown > 0}}
}

// stepCinematic plays the dog cinematic; only later ones can be skipped [6.2].
func stepCinematic(s *State, f Frame) []Event {
	freeze(s, f)
	skippable := s.CinematicsShown > 0
	s.PhaseTicks--
	if s.PhaseTicks > 0 && !(f.Skip && skippable) {
		return nil
	}
	s.CinematicsShown++
	return afterCinematic(s)
}

// afterCinematic ends the game or redistributes the outfield [6.3, 3.4].
func afterCinematic(s *State) []Event {
	switch {
	case s.InnerCount() == 0:
		return []Event{endGame(s, ResultOuterWin)}
	case s.PlayTicks >= GameTicks:
		return []Event{endGame(s, ResultInnerWin)}
	default:
		return []Event{reassign(s)}
	}
}

// endGame moves s to PhaseOver with result r.
func endGame(s *State, r Result) Event {
	s.Phase, s.PhaseTicks, s.Result = PhaseOver, 0, r
	return EvGameOver{Result: r}
}

// freeze is a tick in which nothing moves; only key edges are tracked.
func freeze(s *State, f Frame) {
	for i := range s.Actors {
		s.Actors[i].Moving = false
		s.Actors[i].PrevFire = f.InputFor(ActorID(i)).Fire
	}
}
