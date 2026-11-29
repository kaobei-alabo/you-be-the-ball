package sim

// reassign redistributes every outfield actor (boss, dogs, the new victim)
// to random points on both sides with counts differing by at most one,
// cancelling any wind-up, flight or recovery, then restarts the countdown
// [6.3]. Employees keep their positions.
func reassign(s *State) Event {
	var outer []ActorID
	for i, a := range s.Actors {
		if a.Zone == ZoneOuter {
			outer = append(outer, ActorID(i))
		}
	}
	shuffle(outer, &s.RNG)
	first := Side(s.RNG.IntN(2))
	for k, id := range outer {
		side := first
		if k%2 == 1 {
			side = first.Other()
		}
		s.Actors[id] = placeOuter(s.Actors[id], side, &s.RNG)
	}
	s.Phase, s.PhaseTicks = PhaseCountdown, CountdownTicks
	return EvReassign{}
}

// shuffle permutes ids in place (Fisher–Yates) using rng.
func shuffle(ids []ActorID, rng *RNG) {
	for i := len(ids) - 1; i > 0; i-- {
		j := rng.IntN(i + 1)
		ids[i], ids[j] = ids[j], ids[i]
	}
}
