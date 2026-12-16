package bot

import (
	"slices"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
)

// A stand-in is a computer player on a person's seat while that person is
// away (the owner's rule of 2026-12-16: a computer fills in for any
// missing person, and keeps playing if they never come back). It is an
// ordinary crew seat in every way but two: it plays at the strength the
// crew's computer teammates play at (Strength.Mates, 普通 at both room
// strengths), because it stands in for a person and the room agreed to
// play people, not the beginner's 簡單 opponents; and on the pick screen
// it chooses only when the timer is nearly out (pickLate), so a person who
// comes back in time still chooses for themselves.

// FlagStandIn is the bit of rules.HeroPic.Flags the wrapper sets on a seat
// a stand-in plays, so every screen can say so. The rules use the low six
// bits; this one is the wrapper's alone and the rules never see it.
const FlagStandIn uint8 = 1 << 7

// TakeOver starts a stand-in for person id, from the last picture the
// crew read: the same 社畜, where it stands, on the lane it was on (or,
// off every lane, the first lane no computer teammate holds). It
// reports whether it did (not for a seat the crew already plays or one
// past the match).
func (c *Crew) TakeOver(id game.SeatID) bool {
	if id < 0 || int(id) >= len(c.human) || int(id) >= maxSeats || !c.human[id] {
		return false
	}
	c.human[id] = false
	b := newSeat(id, c.teams[id], StrengthOf(c.str.Mates), c.seed)
	b.standIn = true
	switch {
	case c.sight.heroes[id].lane >= 0:
		b.lane = int(c.sight.heroes[id].lane)
	case c.plan.lastLane[id] >= 0:
		b.lane = c.plan.lastLane[id]
	default:
		// Dropped off every lane (a camp, the river, a base path) by a
		// person the plan never watched: the first lane no computer
		// teammate holds, so the seat plays at once; the plan's next look
		// moves it if a person turns out to hold that lane.
		b.lane = c.plan.firstFree(b.team, [3]bool{}, c.heldBy(b, [3]bool{}), -1)
	}
	c.picks.want[id] = -1
	c.out[id] = rules.Input{}
	k, _ := slices.BinarySearchFunc(c.seats, id, func(s *seat, id game.SeatID) int { return int(s.id) - int(id) })
	c.seats = slices.Insert(c.seats, k, b)
	return true
}

// Release stops seat id's stand-in at once: the person is back. It reports
// whether there was one (a seat the room gave the computer is never
// released).
func (c *Crew) Release(id game.SeatID) bool {
	k := slices.IndexFunc(c.seats, func(s *seat) bool { return s.id == id && s.standIn })
	if k < 0 {
		return false
	}
	b := c.seats[k]
	if h := &c.plan.help[b.team]; h.by == b {
		h.by = nil // the call stays: another teammate answers it
	}
	c.seats = slices.Delete(c.seats, k, k+1)
	c.human[id] = true
	c.plan.seen[id] = [3]int{}
	c.out[id] = rules.Input{}
	return true
}

// StandIn is whether a stand-in plays seat id now.
func (c *Crew) StandIn(id game.SeatID) bool {
	for _, b := range c.seats {
		if b.id == id {
			return b.standIn
		}
	}
	return false
}
