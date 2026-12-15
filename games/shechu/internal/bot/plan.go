package bot

import (
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// plan is how a team's computer seats share the lanes. They spread over
// the three (中路 first, the shortest, then the side streets in an order
// chosen by the seed, the same for both teams so that lane opponents
// meet), keep off a lane a
// person of their team has been on for a few seconds when another lane is
// empty, leave a lane whose enemy buildings have held for stallSecs for a
// free one, and from 15:00 all go for the lane with the fewest enemy
// buildings left, the shortest way to the enemy 總公司. A seat changes lane
// only near its base (or while dead), so it never crosses the map for it.
type plan struct {
	order   [2][3]int        // per team: the lanes in the order they are taken
	seen    [maxSeats][3]int // seconds each person has lately been on each lane
	last    uint32           // the tick the plan was last looked at
	started bool
	// hp[t][l] is the health team t's enemy has left in its buildings on
	// lane l, and since[t][l] how many seconds it has not gone down: a
	// lane that has not given way for stallSecs is left for a free one.
	hp    [2][3]int
	since [2][3]int
	// help is each team's call for a teammate to come to a person
	// (help.go); wasIn and lastLane are each person's last look: in play,
	// and the lane it was last seen on (-1 none).
	help     [2]help
	wasIn    [maxSeats]bool
	lastLane [maxSeats]int
	quiet    bool // never calls for help (a test's stand-in person)
}

// init chooses the lane order from the crew's generator. Both teams get
// the same one: the lanes are shared streets, so with one computer seat
// on a side street per team (a 2v2 with the person on 中路) the two meet
// instead of each pushing an empty street.
func (p *plan) init(c *Crew) {
	side := int(world.LaneTop)
	if c.rng.IntN(2) == 1 {
		side = int(world.LaneBot)
	}
	for t := range p.order {
		p.order[t] = [3]int{int(world.LaneMid), side, int(world.LaneTop+world.LaneBot) - side}
		p.help[t].lane = -1
	}
	for i := range p.lastLane {
		p.lastLane[i] = -1
	}
}

// update looks at the lanes once a second.
func (p *plan) update(c *Crew) {
	s := &c.sight
	if p.started && s.tick < p.last+laneEvery {
		return
	}
	p.started, p.last = true, s.tick
	for i := range min(s.nHeroes, len(c.human)) {
		if !c.human[i] {
			continue
		}
		h := &s.heroes[i]
		if !h.in {
			continue // a dead (or away) person comes back to its lane: it stays theirs
		}
		for l := range 3 {
			if int(h.lane) == l && progOf(h.team, l, h.d) > gateProg-seenSlack {
				p.seen[i][l] = min(p.seen[i][l]+1, 2*humanSeen)
			} else {
				p.seen[i][l] = max(p.seen[i][l]-1, 0)
			}
		}
	}
	for t := range world.Team(2) {
		p.call(c, t)
		p.watchLanes(c, t)
		p.answer(c, t)
		p.assign(c, t)
	}
	for i := range min(s.nHeroes, len(p.wasIn)) {
		p.wasIn[i] = s.heroes[i].in
	}
}

// watchLanes counts how long each lane's enemy buildings have held.
func (p *plan) watchLanes(c *Crew, t world.Team) {
	w := world.Get()
	for l := range 3 {
		hp := 0
		for i := range w.Buildings {
			if b := &w.Buildings[i]; b.Team != t && int(b.Lane) == l && !c.sight.bldg[i].Fallen {
				hp += int(c.sight.bldg[i].HP)
			}
		}
		if hp < p.hp[t][l] || c.sight.clock < stallFrom {
			p.since[t][l] = 0
		} else {
			p.since[t][l]++
		}
		p.hp[t][l] = hp
	}
}

// assign gives team t's computer seats their lanes: each keeps its lane
// unless a person or an earlier seat has it, or it has stalled, and a
// lane nobody holds is free. A seat about to switch holds both the lane
// it stands on and the one it is going to until it takes the new one, so
// no teammate walks onto a lane that is still manned and leaves its own
// empty, and a stalled lane is left only by a seat that can switch now
// (near its base, dead, or in the first minute), never by one that would
// leave its lane empty for minutes on its way home.
func (p *plan) assign(c *Crew, t world.Team) {
	var taken [3]bool // the people's lanes, then the lanes the earlier seats chose
	for i := range min(c.sight.nHeroes, len(c.human)) {
		for l := range 3 {
			if c.human[i] && c.teams[i] == t && p.seen[i][l] >= humanSeen {
				taken[l] = true
			}
		}
	}
	late, weak := c.sight.clock >= lateClock, p.weakest(c, t)
	for _, b := range c.seats {
		if b.team != t {
			continue
		}
		cur := b.want()
		l := cur
		hl, helping := p.helper(b)
		switch {
		case late:
			l = weak
		case helping:
			l = hl
		case cur < 0 || taken[cur]:
			l = p.firstFree(t, taken, c.heldBy(b, taken), cur)
		case p.since[t][cur] >= stallSecs && b.canSwitch(&c.sight):
			l = p.nextFree(t, c.heldBy(b, taken), cur)
		}
		if l >= 0 {
			taken[l] = true
		}
		b.setLane(l)
	}
}

// heldBy is taken with the lanes every other computer seat of b's team
// stands on or is going to.
func (c *Crew) heldBy(b *seat, taken [3]bool) [3]bool {
	for _, o := range c.seats {
		if o == b || o.team != b.team {
			continue
		}
		for _, l := range [2]int{o.lane, o.pending} {
			if l >= 0 {
				taken[l] = true
			}
		}
	}
	return taken
}

// firstFree is the first lane of team t's order nobody holds, else the
// first nobody has taken, else cur (else 中路).
func (p *plan) firstFree(t world.Team, taken, held [3]bool, cur int) int {
	for _, free := range [2][3]bool{held, taken} {
		for _, l := range p.order[t] {
			if !free[l] {
				return l
			}
		}
	}
	if cur >= 0 {
		return cur
	}
	return p.order[t][0]
}

// nextFree is the lane after cur in team t's order that nobody holds, else
// cur: a stalled lane is left for the next free one in turn. Its clock
// starts again, so the seat gives the new lane as long.
func (p *plan) nextFree(t world.Team, held [3]bool, cur int) int {
	k := 0
	for i, l := range p.order[t] {
		if l == cur {
			k = i
		}
	}
	for n := 1; n < 3; n++ {
		if l := p.order[t][(k+n)%3]; !held[l] {
			p.since[t][l] = 0
			return l
		}
	}
	return cur
}

// weakest is the lane with the fewest standing enemy buildings for team t
// (ties: the order's first).
func (p *plan) weakest(c *Crew, t world.Team) int {
	w := world.Get()
	best, bn := p.order[t][0], 99
	for _, l := range p.order[t] {
		n := 0
		for i := range w.Buildings {
			if b := &w.Buildings[i]; b.Team != t && int(b.Lane) == l && !c.sight.bldg[i].Fallen {
				n++
			}
		}
		if n < bn {
			best, bn = l, n
		}
	}
	return best
}
