package sim

import "github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"

// endRules is step 12 of 4.3 (architecture 4.13):
//   - a 總公司 has fallen: its team loses (both on one tick: a draw);
//   - a team whose every player has been away ForfeitAfter loses
//     (EndForfeit; both teams at once: a draw);
//   - 20:00 大樓熄燈: the team with the higher share of its building
//     health left wins; on an exact tie the one with more 社畜 kills; else
//     a draw.
func (s *State) endRules() {
	blue, red := s.Bldg[world.HQ(world.TeamBlue)].Fallen, s.Bldg[world.HQ(world.TeamRed)].Fallen
	switch {
	case blue && red:
		s.end(EndDraw, world.TeamNeutral)
		return
	case blue:
		s.end(EndHQ, world.TeamBlue)
		return
	case red:
		s.end(EndHQ, world.TeamRed)
		return
	}
	if l, ok := s.forfeitLoser(); ok {
		if l == world.TeamNeutral {
			s.end(EndDraw, l)
		} else {
			s.end(EndForfeit, l)
		}
		return
	}
	if s.Clock < Ticks(LightsOut) {
		return
	}
	if l, ok := s.lightsLoser(); ok {
		s.end(EndLights, l)
		return
	}
	s.end(EndDraw, world.TeamNeutral)
}

// lightsLoser is the team that loses at 大樓熄燈, if one does: the lower
// share of building health, then the fewer kills.
func (s *State) lightsLoser() (world.Team, bool) {
	b, r := s.bldgShare(world.TeamBlue), s.bldgShare(world.TeamRed)
	switch {
	case b > r:
		return world.TeamRed, true
	case r > b:
		return world.TeamBlue, true
	case s.Kills[world.TeamBlue] > s.Kills[world.TeamRed]:
		return world.TeamRed, true
	case s.Kills[world.TeamRed] > s.Kills[world.TeamBlue]:
		return world.TeamBlue, true
	}
	return world.TeamNeutral, false
}

// end starts the Ending: 10 s with keys ignored, then Over is true. What
// is in flight is dropped, so nothing lands after the end.
func (s *State) end(r EndReason, loser world.Team) {
	s.End = EndInfo{Reason: r, Loser: loser, Clock: s.Clock}
	s.Phase, s.PhaseT = PhaseEnding, Ticks(EndingTime)
	for i := range s.NHeroes {
		h := &s.Heroes[i]
		h.Act, h.ActT = ActIdle, 0
	}
	clear(s.Missiles)
	s.Missiles = s.Missiles[:0]
	s.emit(Event{K: EvEnd, N: int16(r), T: uint8(loser)})
}

// forfeitLoser is the team that forfeits, if one does: every seat of it
// away for ForfeitAfter or more. Both teams at once give TeamNeutral (a
// draw).
func (s *State) forfeitLoser() (world.Team, bool) {
	var out [2]bool
	for t := range out {
		out[t] = true
		for i := range s.NHeroes {
			if h := &s.Heroes[i]; h.Team == world.Team(t) && (!h.Away || h.AwayFor < Ticks(ForfeitAfter)) {
				out[t] = false
			}
		}
	}
	switch {
	case out[0] && out[1]:
		return world.TeamNeutral, true
	case out[0]:
		return world.TeamBlue, true
	case out[1]:
		return world.TeamRed, true
	}
	return world.TeamNeutral, false
}
