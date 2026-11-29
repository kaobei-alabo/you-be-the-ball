package sim

// registerHit records ball by hitting employee victim and starts the
// hit-stop [5.3, 6.1]. The victim joins the outfield immediately (its side
// is decided at reassignment); its Pos stays where it was hit.
func registerHit(s *State, by, victim ActorID) Event {
	hit := HitInfo{Victim: victim, By: by, Day: s.DaysLeft(), Dog: s.RNG.IntN(2)}
	s.LastHit, s.HasHit = hit, true
	v := s.Actors[victim]
	v.Zone, v.Side, v.OutDay, v.Moving = ZoneOuter, s.Actors[by].Side, hit.Day, false
	s.Actors[victim] = v
	s.Actors[by].Hits++
	s.Phase, s.PhaseTicks = PhaseHitStop, HitStopTicks
	return EvHit{Hit: hit}
}

// land resolves ball id leaving the inner court at exit: it lands on the
// outfield the exit point belongs to, or respawns if it went through a gap.
func land(s *State, id ActorID, exit Vec) Event {
	side, out := Court.ClassifyExit(exit)
	if out {
		return respawn(s, id)
	}
	path := Court.Out[side].Path
	a := s.Actors[id]
	a.Side, a.PathS = side, path.Nearest(exit)
	a.Pos, a.Facing = path.At(a.PathS), facingOf(path.Normal(a.PathS))
	s.Actors[id] = recovering(a)
	return EvLand{Actor: id, Side: side}
}

// respawn puts an out-of-bounds ball at a random point of the side opposite
// the one it launched from [5.3].
func respawn(s *State, id ActorID) Event {
	side := s.Actors[id].Side.Other()
	s.Actors[id] = recovering(placeOuter(s.Actors[id], side, &s.RNG))
	return EvOutOfBounds{Actor: id, Respawn: side}
}
