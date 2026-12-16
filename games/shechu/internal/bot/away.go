package bot

import (
	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
)

// A person who drops is stood in for by a computer player until they come
// back, and for the rest of the match if they never do (the owner's rule,
// 2026-12-16). The framework's Away and Back therefore stop at the
// wrapper once the Gather is over: the rules never send the 社畜 去開會,
// count anyone short-handed, or forfeit a team for a dropped link. (Their
// own handling of Away and Back stays, and is tested in the rules, for the
// framework's contract; the Gather still hears both, because it is where
// the room waits for everyone to arrive.)

// absence is one person's seat as the wrapper sees it.
type absence struct {
	away    bool        // the framework said Away, and not Back since
	inner   bool        // the rules were told too (it went away during the Gather)
	early   bool        // it went away during the Gather: no grace after it
	since   int         // the step it went away
	standIn bool        // a stand-in plays it now
	back    bool        // it came back after the Gather: a missing input repeats its last
	fresh   bool        // it has just come back: the keys it holds are not presses
	hold    rules.Input // keys held as it came back, kept from the rules until let go
	last    rules.Input // its last input since it came back
}

// gathering is whether the match is still in the Gather (or not yet
// started).
func (m *match) gathering() bool { return !m.have || m.last.Phase == rules.PhaseGather }

// seat is person seat's absence, or nil for a seat past the match or one
// the room gave the computer.
func (m *match) seat(seat game.SeatID) *absence {
	if seat < 0 || int(seat) >= m.n || int(seat) >= maxSeats {
		return nil
	}
	if a := &m.abs[seat]; a.standIn || !m.crew.Plays(seat) {
		return a
	}
	return nil
}

// absent is whether the framework has the person at seat away.
func (m *match) absent(seat game.SeatID) bool {
	a := m.seat(seat)
	return a != nil && a.away
}

// Away: the person at seat dropped (or has not arrived yet).
func (m *match) Away(seat game.SeatID) {
	a := m.seat(seat)
	if a == nil || a.away {
		return
	}
	*a = absence{away: true, since: m.steps, standIn: a.standIn}
	if m.gathering() {
		a.inner, a.early = true, true
		m.inner.Away(seat)
	}
}

// Back: the person at seat is back. Their stand-in stops at once, and
// from the next step their own keys play the seat; keys they already
// hold as they return never count as presses (as the rules' own Back).
func (m *match) Back(seat game.SeatID) {
	a := m.seat(seat)
	if a == nil || !a.away {
		return
	}
	if a.inner {
		*a = absence{}
		m.inner.Back(seat)
		return
	}
	if a.standIn {
		m.crew.Release(seat)
	}
	*a = absence{back: true, fresh: true}
}

// settle runs before each step once the Gather is over: a seat the Gather
// gave up waiting for is handed back to the rules as present, and every
// seat away long enough gets its stand-in.
func (m *match) settle() {
	if m.gathering() {
		return
	}
	for i := range min(m.n, maxSeats) {
		a := &m.abs[i]
		if a.inner {
			a.inner = false
			m.inner.Back(game.SeatID(i))
		}
		if a.away && !a.standIn && (a.early || m.steps-a.since >= dropGrace) {
			a.standIn = m.crew.TakeOver(game.SeatID(i))
		}
	}
}

// fillAbsent gives the inputs the seats the people's map leaves out: a
// seat in its grace stands still (holding nothing), and a person who came
// back but sent nothing this step keeps holding what they last held, never
// what their stand-in held.
func (m *match) fillAbsent() {
	for i := range min(m.n, maxSeats) {
		a := &m.abs[i]
		id := game.SeatID(i)
		switch {
		case a.away && !a.standIn && !a.inner:
			m.in[id] = rules.Input{}
		case a.back:
			if _, ok := m.in[id]; !ok {
				m.in[id] = a.last
			}
		}
	}
}

// own is person seat's input as the rules get it: as sent, except that
// after a return the keys held at that moment are kept back until let go
// (in the Pick every key, which all move or lock; in the fight the
// ability keys, as moving and attacking are held keys and play at once).
func (m *match) own(seat game.SeatID, in rules.Input) rules.Input {
	a := m.seat(seat)
	if a == nil || !a.back {
		return in
	}
	if a.fresh {
		a.fresh = false
		a.hold = in
		if !m.have || m.last.Phase != rules.PhasePick {
			a.hold.Up, a.hold.Down, a.hold.Left, a.hold.Right, a.hold.Attack = false, false, false, false, false
		}
	}
	a.hold = both(a.hold, in)
	out := minus(in, a.hold)
	a.last = out
	return out
}

// both is the keys held in a and in b.
func both(a, b rules.Input) rules.Input {
	return rules.Input{Up: a.Up && b.Up, Down: a.Down && b.Down, Left: a.Left && b.Left, Right: a.Right && b.Right,
		Attack: a.Attack && b.Attack, Ab1: a.Ab1 && b.Ab1, Ab2: a.Ab2 && b.Ab2, Ab3: a.Ab3 && b.Ab3}
}

// minus is in without the keys of k.
func minus(in, k rules.Input) rules.Input {
	return rules.Input{Up: in.Up && !k.Up, Down: in.Down && !k.Down, Left: in.Left && !k.Left, Right: in.Right && !k.Right,
		Attack: in.Attack && !k.Attack, Ab1: in.Ab1 && !k.Ab1, Ab2: in.Ab2 && !k.Ab2, Ab3: in.Ab3 && !k.Ab3}
}

// mark sets FlagStandIn on every seat a stand-in plays, in the picture
// every guest is sent (its Heroes are built fresh every step).
func (m *match) mark(p *rules.Picture) {
	for i := range min(m.n, maxSeats, len(p.Heroes)) {
		if m.abs[i].standIn {
			p.Heroes[i].Flags |= FlagStandIn
		}
	}
}

// StandIns is which seats of m a stand-in plays now (devplay, the tests).
func StandIns(m Match) []game.SeatID {
	w, ok := m.(*match)
	if !ok {
		return nil
	}
	var out []game.SeatID
	for i := range min(w.n, maxSeats) {
		if w.abs[i].standIn {
			out = append(out, game.SeatID(i))
		}
	}
	return out
}
