package sim

import "github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"

// Away: the seat's player dropped; their 社畜 goes 去開會 (architecture
// 4.13). It is hidden and stops walking at once; its body is Placed at the
// team's respawn point on the next Step, because the framework calls Away
// between Steps, when the body may already have used this tick's move.
// Away on a seat out of range, or one already away, does nothing.
func (s *State) Away(seat int) {
	if seat < 0 || seat >= s.NHeroes || s.Heroes[seat].Away {
		return
	}
	h := &s.Heroes[seat]
	h.Away, h.Keys, h.Act = true, 0, ActIdle
	h.AwayFor = 0
}

// Back: the seat's player is back. The 社畜 returns from the meeting where
// it stands (its respawn point once the meeting has begun), and PrevOK is
// cleared so keys already held when the player comes back never cast.
func (s *State) Back(seat int) {
	if seat < 0 || seat >= s.NHeroes || !s.Heroes[seat].Away {
		return
	}
	h := &s.Heroes[seat]
	h.Away, h.PrevOK, h.AwayFor = false, false, 0
	if h.Meeting {
		h.Meeting = false
		s.emit(Event{K: EvBack, A: h.ID})
	}
}

// meetings sends every away 社畜 whose body is still out to its meeting:
// Placed at its respawn point from where it stands (a warp), hidden, out
// of every search. It also counts how long each seat has been away.
func (s *State) meetings() {
	for i := range s.NHeroes {
		h := &s.Heroes[i]
		if !h.Away {
			continue
		}
		h.AwayFor++
		if h.Meeting || !h.Body.Live() {
			continue
		}
		s.Space.Place(&h.Body, s.homeOf(i), h.Body.Pos(), s.Tick)
		h.Meeting = true
		s.leavePlay(h)
		x, y := pxOf(h.Body.Pos())
		s.emit(Event{K: EvMeeting, A: h.ID, X: x, Y: y})
	}
}

// pxOf is p in whole map pixels, rounded to the nearest, for events and
// the Picture. Rounding a free point keeps it free (architecture 3.3).
func pxOf(p world.Pt) (x, y int16) {
	return int16(roundDiv(p.X, world.Sub)), int16(roundDiv(p.Y, world.Sub))
}

// roundDiv is a/b rounded half away from zero (b > 0), so a point and its
// mirror round to mirrored pixels.
func roundDiv(a, b int32) int32 {
	if a < 0 {
		return -((-a + b/2) / b)
	}
	return (a + b/2) / b
}

// homeOf is where hero i spawns and goes to its meetings: its team's
// respawn point moved by homeSpread for its place within the team (seat
// order), so teammates never start on one spot, where phys.Push cannot
// part them and two capsules would be drawn as one. Red's offsets are
// blue's turned half round, so the halves stay exact mirrors; Spawn and
// Place keep the spot legal whatever the offset.
func (s *State) homeOf(i int) world.Pt {
	team := s.Heroes[i].Team
	k := 0
	for j := range i {
		if s.Heroes[j].Team == team {
			k++
		}
	}
	d := homeSpread[k%len(homeSpread)]
	if team == world.TeamRed {
		d = world.Pt{X: -d.X, Y: -d.Y}
	}
	return world.Get().Respawn[team].Add(d)
}
