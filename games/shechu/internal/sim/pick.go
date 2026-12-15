package sim

import (
	"fmt"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
)

// The phases before the fight (architecture 4.2): Gather → Pick → Lineup →
// Countdown.
//
// Pick (design.md "Flow"): everyone picks at once on the 7x2 grid of the
// 14 社畜 (card i is kit.CharID i, row by row). A cursor appears on the
// first free card at a seat's first press; arrows move it by presses
// (wrapping round the grid), Attack locks the card under it, and a lock is
// final. Each 社畜 is taken once in the whole match: the first lock the
// host receives wins, and two seats locking one 社畜 on the same tick go
// to the lower seat. One timer runs for the whole phase; it ends early
// once every seat has locked. At the end every seat still unlocked, in
// seat order, gets the card it hovers if that 社畜 is free and allowed,
// else a seeded random one of the allowed free ones (timeoutPick).

// startPick begins the Pick phase, or skips it when the match was given
// its picks. A PickTicks of 0 or less times out on the first tick.
func (s *State) startPick() {
	s.Phase, s.PhaseT = PhasePick, max(1, s.Cfg.PickTicks)
	for i := range s.Pick {
		s.Pick[i] = PickSlot{Cursor: -1}
	}
	if s.Cfg.Picks != nil {
		for i := range s.NHeroes {
			s.Pick[i] = PickSlot{Cursor: int8(s.Cfg.Picks[i]), Locked: true, Char: s.Cfg.Picks[i]}
		}
		s.endPick()
	}
}

// stepPick is one tick of the Pick phase: every seat's presses in seat
// order (moves first, then the lock), then the end when all have locked
// or the timer has run out.
func (s *State) stepPick() {
	for i := range s.NHeroes {
		s.pickPress(i, s.press[i])
	}
	s.PhaseT--
	if s.allLocked() {
		s.endPick()
		return
	}
	if s.PhaseT <= 0 {
		for i := range s.NHeroes {
			if !s.Pick[i].Locked {
				s.lock(i, s.timeoutPick(i), true)
			}
		}
		s.endPick()
	}
}

// pickPress is seat i's presses on the grid. The first press of anything
// only shows the cursor (on the first free card), so a stray Attack can
// never lock a card the player has not seen highlighted.
func (s *State) pickPress(i int, k Keys) {
	ps := &s.Pick[i]
	if ps.Locked || k == 0 {
		return
	}
	if ps.Cursor < 0 {
		ps.Cursor = s.firstFree()
		s.emit(Event{K: EvPickMove, A: HeroID(i), N: int16(ps.Cursor)})
		return
	}
	col, row := int(ps.Cursor)%PickCols, int(ps.Cursor)/PickCols
	if k&KeyLeft != 0 {
		col = (col + PickCols - 1) % PickCols
	}
	if k&KeyRight != 0 {
		col = (col + 1) % PickCols
	}
	if k&(KeyUp|KeyDown) != 0 && (k&KeyUp == 0) != (k&KeyDown == 0) {
		row = (row + 1) % PickRows // two rows: up and down both go to the other one
	}
	if c := int8(row*PickCols + col); c != ps.Cursor {
		ps.Cursor = c
		s.emit(Event{K: EvPickMove, A: HeroID(i), N: int16(c)})
	}
	if k&KeyAttack != 0 && !s.taken(kit.CharID(ps.Cursor)) {
		s.lock(i, kit.CharID(ps.Cursor), false)
	}
}

// lock gives seat i the 社畜 c for the match, final; byTimer says it was
// the timeout's choice (EvPickLock's T).
func (s *State) lock(i int, c kit.CharID, byTimer bool) {
	s.Pick[i].Locked, s.Pick[i].Char, s.Pick[i].Cursor = true, c, int8(c)
	var t uint8
	if byTimer {
		t = 1
	}
	s.emit(Event{K: EvPickLock, A: HeroID(i), N: int16(c), T: t})
}

// taken is whether some seat has locked c.
func (s *State) taken(c kit.CharID) bool {
	for i := range s.NHeroes {
		if s.Pick[i].Locked && s.Pick[i].Char == c {
			return true
		}
	}
	return false
}

// firstFree is the first card no seat has locked (there are 14 社畜 and
// at most 6 seats, so there always is one).
func (s *State) firstFree() int8 {
	for c := range kit.CharID(kit.NChars) {
		if !s.taken(c) {
			return int8(c)
		}
	}
	return 0
}

// allLocked is whether every seat has its 社畜.
func (s *State) allLocked() bool {
	for i := range s.NHeroes {
		if !s.Pick[i].Locked {
			return false
		}
	}
	return true
}

// timeoutPick is the 社畜 seat i gets when the timer runs out unlocked:
// the hovered one if it is free and allowed, else a seeded random one of
// the free allowed ones (architecture 4.2, owner question 8).
func (s *State) timeoutPick(i int) kit.CharID {
	if c := s.Pick[i].Cursor; c >= 0 && !s.taken(kit.CharID(c)) && s.allowed(i, kit.CharID(c)) {
		return kit.CharID(c)
	}
	var free [kit.NChars]kit.CharID
	n := 0
	for c := range kit.CharID(kit.NChars) {
		if !s.taken(c) && s.allowed(i, c) {
			free[n] = c
			n++
		}
	}
	if n == 0 {
		return kit.CharID(s.firstFree()) // cannot happen with 14 社畜; never leave a seat empty
	}
	return free[s.RNG.IntN(n)]
}

// allowed is whether the timeout may give seat i the 社畜 c (design.md
// "Flow"): in 1v1 never one marked 需要隊友 (主管, 人資, 專案經理, 秘書);
// in 2v2 never a second support for a team. Locking by hand is never
// limited by it.
func (s *State) allowed(i int, c kit.CharID) bool {
	ch := kit.Get(c)
	switch s.NHeroes {
	case 2:
		return !ch.NeedsTeammate
	case 4:
		if !ch.Support {
			return true
		}
		for j := range s.NHeroes {
			if j != i && s.Heroes[j].Team == s.Heroes[i].Team && s.Pick[j].Locked && kit.Get(s.Pick[j].Char).Support {
				return false
			}
		}
	}
	return true
}

// endPick gives every seat its locked 社畜 and starts the Lineup.
func (s *State) endPick() {
	for i := range s.NHeroes {
		s.SetChar(i, s.Pick[i].Char)
	}
	s.startLineup()
}

// SetChar gives seat its 社畜 for the match: its level-1 health. The Pick
// phase calls it once per seat; nothing checks here that a 社畜 is taken
// once (the pick rules do).
func (s *State) SetChar(seat int, c kit.CharID) {
	if seat < 0 || seat >= s.NHeroes || c >= kit.NChars {
		panic(fmt.Sprintf("sim: seat %d gets 社畜 %d", seat, c))
	}
	h := &s.Heroes[seat]
	h.Char, h.Level, h.XP = c, 1, 0
	h.MaxHP = kit.Get(c).HPAt(1)
	h.HP = h.MaxHP
}

// startLineup shows the teams for LineupTime, keys ignored.
func (s *State) startLineup() { s.Phase, s.PhaseT = PhaseLineup, Ticks(LineupTime) }

// stepLineup counts the Lineup down; then the 3-2-1.
func (s *State) stepLineup() {
	s.meetings()
	if s.PhaseT--; s.PhaseT <= 0 {
		s.startCountdown()
	}
}
