package bot

import (
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The Pick phase (sim/pick.go): a 7x2 grid of the 14 社畜, card i being
// kit.CharID i. A computer seat waits until the people of its team have
// locked (and a seeded moment more), or until the timer is nearly out,
// then chooses a free 社畜 nobody is hovering over that fits its team, and
// walks its cursor there by presses and locks it, as a person does. The
// computer seats of a team choose one after another, so each sees the
// others' choice.

// picks is the Pick-phase memory of a crew.
type picks struct {
	started bool
	start   uint32           // the tick the phase was first seen
	ready   [2]uint32        // per team: when its people had all locked (0: not yet)
	delay   [maxSeats]uint32 // per seat: its seeded wait after that
	want    [maxSeats]int8   // per seat: the card it is going for, -1 none
}

// pickInput is computer seat c.seats[k]'s keys this tick of the Pick.
func (c *Crew) pickInput(k int) rules.Input {
	b := c.seats[k]
	s := &c.sight
	me := int(b.id)
	if me >= s.nPick || s.pick[me].Locked || !c.pickTurn(k) {
		return rules.Input{}
	}
	if b.prev != (rules.Input{}) {
		return rules.Input{} // let go first: every key the rules see must be a press
	}
	w := c.picks.want[me]
	if w < 0 || c.cardTaken(w) || c.humanHovers(w) {
		w = c.choose(me)
		c.picks.want[me] = w
	}
	return cursorKey(s.pick[me].Cursor, w)
}

// pickTurn is whether computer seat k may go for its card now: its team's
// people have locked and its wait is over, or the timer is nearly out;
// and no computer seat of its team before it is still choosing. A
// stand-in for an absent person waits for the timer alone, and no seat
// waits for it.
func (c *Crew) pickTurn(k int) bool {
	b := c.seats[k]
	s := &c.sight
	if b.standIn {
		return s.phaseLeft <= pickLate // the person may yet come back and choose
	}
	for _, o := range c.seats[:k] {
		if o.team == b.team && !o.standIn && int(o.id) < s.nPick && !s.pick[o.id].Locked && s.phaseLeft > pickLate/2 {
			return false
		}
	}
	if s.phaseLeft <= pickLate {
		return true
	}
	r := c.picks.ready[b.team]
	return r != 0 && s.tick >= r+c.picks.delay[b.id]
}

// pickWatch keeps the phase's memory: when it started, and when each
// team's people have all locked.
func (c *Crew) pickWatch() {
	s := &c.sight
	p := &c.picks
	if !p.started {
		p.started, p.start = true, s.tick
		for i := range p.want {
			p.want[i] = -1
			span := uint32(pickAfterMax - pickAfterMin + 1)
			p.delay[i] = uint32(pickAfterMin) + uint32(c.rng.Uint64()%uint64(span))
		}
	}
	for t := range world.Team(2) {
		if p.ready[t] != 0 {
			continue
		}
		all := true
		for i := range min(s.nPick, len(c.human)) {
			all = all && (!c.human[i] || c.teams[i] != t || s.pick[i].Locked)
		}
		if all {
			p.ready[t] = s.tick
		}
	}
}

// cursorKey is the one press that moves a cursor at cur toward card want,
// or locks it there. With no cursor yet any press shows it.
func cursorKey(cur, want int8) rules.Input {
	switch {
	case cur < 0:
		return rules.Input{Down: true}
	case cur/pickCols != want/pickCols:
		return rules.Input{Down: true} // two rows: either arrow goes to the other
	case cur == want:
		return rules.Input{Attack: true}
	}
	if (int(want)-int(cur)+pickCols)%pickCols <= pickCols/2 {
		return rules.Input{Right: true}
	}
	return rules.Input{Left: true}
}

// cardTaken is whether some seat has locked card w.
func (c *Crew) cardTaken(w int8) bool {
	s := &c.sight
	for i := range s.nPick {
		if s.pick[i].Locked && s.pick[i].Char == w {
			return true
		}
	}
	return false
}

// humanHovers is whether a person still choosing has its cursor on w.
func (c *Crew) humanHovers(w int8) bool {
	s := &c.sight
	for i := range min(s.nPick, len(c.human)) {
		if c.human[i] && !s.pick[i].Locked && s.pick[i].Cursor == w {
			return true
		}
	}
	return false
}

// choose is the card computer seat me goes for: the free card nobody
// hovers over and no other computer seat is going for that best fits its
// team, ties broken by the seeded generator.
func (c *Crew) choose(me int) int8 {
	team := c.mix(me)
	best, bs := int8(-1), -1e9
	for card := range int8(kit.NChars) {
		if c.cardTaken(card) || c.humanHovers(card) || c.wantedByOther(me, card) {
			continue
		}
		sc := team.score(kit.Get(kit.CharID(card))) + c.rng.Float64()
		if sc > bs {
			best, bs = card, sc
		}
	}
	if best < 0 {
		return int8(c.rng.IntN(kit.NChars)) // cannot happen with 14 社畜 and 6 seats
	}
	return best
}

// wantedByOther is whether another computer seat is going for card.
func (c *Crew) wantedByOther(me int, card int8) bool {
	for _, o := range c.seats {
		if int(o.id) != me && c.picks.want[o.id] == card && !c.sight.pick[o.id].Locked {
			return true
		}
	}
	return false
}

// teamMix is what a team has so far (its locks, and the cards its people
// still choosing hover over, as what they mean to take) and its size.
type teamMix struct {
	size                 int
	tough, damage, alone bool
	supports             int
}

// mix is seat me's team as it stands, me left out.
func (c *Crew) mix(me int) teamMix {
	s := &c.sight
	var m teamMix
	for i := range min(s.nPick, len(c.teams)) {
		if c.teams[i] != c.teams[me] {
			continue
		}
		m.size++
		card := int8(-1)
		switch {
		case i == me:
		case s.pick[i].Locked:
			card = s.pick[i].Char
		case c.human[i]:
			card = s.pick[i].Cursor
		}
		if card < 0 {
			continue
		}
		ch := kit.Get(kit.CharID(card))
		m.tough = m.tough || tough(ch)
		m.damage = m.damage || dealer(ch)
		if ch.Support {
			m.supports++
		}
	}
	m.alone = m.size == 1
	return m
}

// score is how well ch fits the team: a 社畜 that needs teammates never
// alone, at most one support, someone tough and someone who deals damage
// first.
func (m teamMix) score(ch *kit.Char) float64 {
	switch {
	case ch.NeedsTeammate && m.alone:
		return -100
	case ch.Support && m.supports >= 1:
		return -100
	}
	sc := 0.0
	if !m.tough && tough(ch) {
		sc += 2
	}
	if !m.damage && dealer(ch) {
		sc += 2
	}
	if ch.Support && m.size >= 3 && m.tough && m.damage {
		sc += 1.5 // the third of a full team may look after the other two
	}
	return sc
}

// tough is a 社畜 that can stand in front: a tank or a fighter.
func tough(ch *kit.Char) bool { return ch.Role == kit.RoleTank || ch.Role == kit.RoleFighter }

// dealer is a 社畜 whose job is damage.
func dealer(ch *kit.Char) bool {
	return ch.Role == kit.RoleMarksman || ch.Role == kit.RoleMage || ch.Role == kit.RoleAssassin
}
