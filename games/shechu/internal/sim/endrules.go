package sim

import "github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"

// endRules is step 12 of 4.3. M1 has one: at 20:00 大樓熄燈 the match
// ends. With no building damage and no kills yet the teams cannot be told
// apart, so it is a draw; M2 adds the building-HP share and the kills, the
// 總公司 falls, and M6 the forfeit.
func (s *State) endRules() {
	if s.Clock < Ticks(LightsOut) {
		return
	}
	s.end(EndDraw, world.TeamNeutral)
}

// end starts the Ending: 10 s with keys ignored, then Over is true.
func (s *State) end(r EndReason, loser world.Team) {
	s.End = EndInfo{Reason: r, Loser: loser, Clock: s.Clock}
	s.Phase, s.PhaseT = PhaseEnding, Ticks(EndingTime)
	for i := range s.NHeroes {
		s.Heroes[i].Act = ActIdle
	}
	s.emit(Event{K: EvEnd, N: int16(r), T: uint8(loser)})
}
