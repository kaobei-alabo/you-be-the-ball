package sim

import (
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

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
// of every search; a dead one's meeting begins at once too (its body
// waits for its respawn). It also counts how long each seat has been away
// (not in the Lineup: the clock starts with the 3-2-1), and sets every
// 社畜's short-handed bonus from that.
func (s *State) meetings() {
	for i := range s.NHeroes {
		h := &s.Heroes[i]
		if !h.Away {
			continue
		}
		if s.Phase != PhaseLineup {
			h.AwayFor++
		}
		switch {
		case h.Meeting:
		case h.Dead:
			// Dead: there is no body to move, but the meeting begins now
			// all the same, so its decoy and zones go and every screen
			// says so; it respawns straight into the meeting.
			h.Meeting = true
			s.toMeeting(h)
			x, y := pxOf(s.homeOf(i))
			s.emit(Event{K: EvMeeting, A: h.ID, X: x, Y: y})
		case h.Body.Live():
			s.Space.Place(&h.Body, s.homeOf(i), h.Body.Pos(), s.Tick)
			h.Meeting = true
			s.toMeeting(h)
			x, y := pxOf(h.Body.Pos())
			s.emit(Event{K: EvMeeting, A: h.ID, X: x, Y: y})
		}
	}
	s.shortHanded()
}

// toMeeting ends everything h had going as it leaves for its meeting
// (design.md: it does nothing): what dying ends (leavePlay: statuses,
// wind-up, forced move, marker, flags, held-back effects), and also what
// outlives a death but not a meeting: its decoy and every zone it laid
// (its missiles and areas waiting to land are called off as they arrive:
// gone). Its cooldowns run on, as while dead.
func (s *State) toMeeting(h *Hero) {
	s.leavePlay(h)
	if d := &s.Decoy[h.Team]; d.Body.Live() && d.Owner == h.ID {
		s.dropDecoy(d)
	}
	s.dropZones(func(z *Zone) bool { return z.Owner == h.ID })
}

// shortHanded sets each 社畜's short-handed bonus: one ShortBonus step
// per teammate away longer than ShortAfter (design.md "Flow": a team
// playing one short). The bonus is in its most health at once (its health
// keeps its share) and in every hit it deals (resolveHits).
func (s *State) shortHanded() {
	for i := range s.NHeroes {
		n := int8(0)
		for j := range s.NHeroes {
			o := &s.Heroes[j]
			if !s.noShort && j != i && o.Team == s.Heroes[i].Team && o.Away && o.AwayFor > Ticks(ShortAfter) {
				n++
			}
		}
		s.setShort(&s.Heroes[i], n)
	}
}

// setShort gives h the bonus of n missing teammates: its most health is
// its level's times shortMult(n), and its health keeps its share of it.
func (s *State) setShort(h *Hero, n int8) {
	if n == h.Short {
		return
	}
	old := h.MaxHP
	h.Short = n
	h.MaxHP = kit.Get(h.Char).HPAt(int(h.Level)) * shortMult(n)
	if old > 0 {
		h.HP = min(h.MaxHP, h.HP*h.MaxHP/old)
	}
}

// shortMult is the short-handed factor of n missing teammates.
func shortMult(n int8) float64 { return 1 + ShortBonus*float64(n) }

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
