package bot

import (
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// help is a team's call for a computer teammate to come to a person.
// Spread one to a lane, a person would spend the whole match in a duel
// with teammates out of sight; so when a person is losing a fight on a
// lane (hurt with an enemy 社畜 near) or has just fallen there, one
// computer teammate from a lane that is not under attack walks home and
// out along the person's lane, and fights beside the person for helpSecs
// before going back to its own lane on its next trip home.
type help struct {
	lane  int    // the lane it was called to, -1 none
	until uint32 // the tick the call ends
	rest  uint32 // no new call before this tick
	by    *seat  // the teammate answering it
}

// call raises team t's call when a person of the team is losing a fight
// on a lane or has just fallen on one; it is looked at once a second
// with the lane plan.
func (p *plan) call(c *Crew, t world.Team) {
	h := &p.help[t]
	s := &c.sight
	if h.lane >= 0 && s.tick >= h.until {
		h.lane, h.by, h.rest = -1, nil, s.tick+helpRest*tps
	}
	if p.quiet || h.lane >= 0 || s.tick < h.rest || s.clock < helpFrom || s.clock >= lateClock {
		return
	}
	for i := range min(s.nHeroes, len(c.human)) {
		if !c.human[i] || c.teams[i] != t {
			continue
		}
		hs := &s.heroes[i]
		l, ok := p.personLane(i, hs)
		if !ok {
			continue
		}
		fell := !hs.in && p.wasIn[i]
		losing := hs.in && hs.share < helpAt && s.foeHeroNear(t, hs.at, sightR)
		if fell || losing {
			h.lane, h.until = l, s.tick+helpSecs*tps
			return
		}
	}
}

// personLane is the lane person i is on (or, dead, was last on).
func (p *plan) personLane(i int, hs *heroSeen) (int, bool) {
	if hs.in && hs.lane >= 0 && progOf(hs.team, int(hs.lane), hs.d) > gateProg {
		p.lastLane[i] = int(hs.lane)
	} else if hs.in {
		return 0, false
	}
	return p.lastLane[i], p.lastLane[i] >= 0
}

// answer gives team t's call to a teammate: the one off the called lane
// whose own lane is not under attack and that is nearest its base (so it
// is there soonest), unless one is already answering.
func (p *plan) answer(c *Crew, t world.Team) {
	h := &p.help[t]
	if h.lane < 0 || h.by != nil {
		return
	}
	var best *seat
	bestD := 0.0
	for _, b := range c.seats {
		if b.team != t || b.want() == h.lane || b.lane < 0 || c.underAttack(t, b.lane) {
			continue
		}
		d := world.DistPx(c.sight.heroes[b.id].at, world.Get().Respawn[t])
		if best == nil || d < bestD {
			best, bestD = b, d
		}
	}
	if best != nil {
		h.by = best
		best.helping = true
	}
}

// helper is whether b answers its team's call, and the lane it goes to.
func (p *plan) helper(b *seat) (int, bool) {
	h := &p.help[b.team]
	if h.by == b && h.lane >= 0 {
		return h.lane, true
	}
	b.helping = false
	return 0, false
}

// underAttack is whether one of team t's buildings on lane l was hit
// lately with an enemy near it.
func (c *Crew) underAttack(t world.Team, l int) bool {
	w := world.Get()
	for i := range w.Buildings {
		wb := &w.Buildings[i]
		if wb.Team == t && int(wb.Lane) == l && !c.sight.bldg[i].Fallen && c.sight.bldg[i].HitRecent &&
			c.sight.foeNearBox(t, wb.Box, defendR) {
			return true
		}
	}
	return false
}

// foeHeroNear is whether an enemy 社畜 of team t in play is within r px
// of at.
func (s *sight) foeHeroNear(t world.Team, at world.Pt, r float64) bool {
	for i := range s.nHeroes {
		if h := &s.heroes[i]; h.in && h.team != t && world.DistPx(h.at, at) <= r {
			return true
		}
	}
	return false
}

// nearPerson is the progress on the seat's lane of the person it came to
// help, when that person is in play out on the lane; the helper stands by
// them rather than with its wave.
func (c *Crew) nearPerson(b *seat) (float64, bool) {
	s := &c.sight
	for i := range min(s.nHeroes, len(c.human)) {
		h := &s.heroes[i]
		if !c.human[i] || c.teams[i] != b.team || !h.in || int(h.lane) != b.lane {
			continue
		}
		if p := progOf(b.team, b.lane, h.d); p > gateProg {
			return p - helpBack, true // out on the street, not standing about in the base
		}
	}
	return 0, false
}
