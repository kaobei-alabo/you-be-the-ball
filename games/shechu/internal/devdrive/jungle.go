package devdrive

import (
	"math/rand/v2"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// The jungle drivers (M5): scripted seats that play the neutral camps, so
// tests and devplay see camps cleared between waves and camps reset when
// kited. They read the camps off the picture's creature records
// (rules.CampOf) and walk the jungle on flow fields (paths.go).

// Jungler clears its own half's camps (the copier, the mugs, its half's
// clock, and from level jungleMeetLvl the meeting, which map.md says wants
// level 3-4), nearest first by path, holding Attack and pressing every
// ready ability there (and only there: walking through another camp's
// area with Attack held would open it); with none of them up (between their respawns) it
// walks 中路 with its wave. Below jungleLow of its health it walks home and
// stays by its 總公司 until it is back above jungleWell.
func Jungler(seed uint64) Driver { return &jungler{r: newRand(seed), lane: Lane(int(world.LaneMid))} }

type jungler struct {
	r     *rand.Rand
	lane  Driver
	team  world.Team
	known bool
	heal  bool // walking home to heal
	frame int
	press pressing
	// last, still and nudge: where it stood, how many frames it has not
	// moved while walking, and how many frames of a sideways step are left
	// (a 社畜 caught on a block's corner the flow grid thinks it fits by).
	last  world.Pt
	still int
	nudge int
	way   int
}

func (j *jungler) Next(p *rules.Picture, me game.SeatID) rules.Input {
	h, ok := own(p, me)
	if !ok {
		return rules.Input{}
	}
	j.frame++
	at := pxPt(h.X, h.Y)
	if !j.known {
		j.team, j.known = teamAt(at), true
	}
	pct := int(h.HP) * 100 / max(1, int(h.MaxHP))
	j.heal = pct < jungleLow || j.heal && pct < jungleWell
	if j.heal {
		return walkTo(world.Get().Respawn[j.team], at, rules.Input{})
	}
	// The clock rings everyone near it: it is opened only near full health
	// (one already fighting is finished), else the nearest other camp.
	// The meeting, the hardest, only once the clock is down.
	clockUp, clockAwake := campState(p, 6+int(j.team))
	c, ok := nearestUpCamp(p, j.team, at, int(h.Lvl) >= jungleMeetLvl && !clockUp, pct >= jungleClockHP || clockAwake)
	if !ok && clockUp {
		j.heal = true // only the clock is left: heal for it rather than wander off
		return walkTo(world.Get().Respawn[j.team], at, rules.Input{})
	}
	if !ok {
		return j.lane.Next(p, me)
	}
	home := world.Get().Camps[c].Home
	if world.DistPx(at, home) > jungleNear {
		return j.unstuck(at, walkTo(home, at, rules.Input{})) // no Attack on the way: it would open every camp it passes
	}
	j.still = 0
	// Into reach of the nearest of its creatures, not its home: a solid one
	// is walked into until its face (reach to it is to its box), a mug
	// that wandered is followed.
	in := walkTo(nearestMember(p, c, at, home), at, rules.Input{Attack: true})
	return j.press.next(h, in, j.frame)
}

// unstuck is in, unless the Jungler has walked without moving for
// jungleStuck frames: then a sideways step (a quarter turn from its way)
// for jungleNudge frames.
func (j *jungler) unstuck(at world.Pt, in rules.Input) rules.Input {
	if j.nudge > 0 {
		j.nudge--
		return with(in, j.way)
	}
	if at == j.last {
		j.still++
	} else {
		j.still, j.last = 0, at
	}
	if j.still < jungleStuck {
		return in
	}
	j.still, j.nudge = 0, jungleNudge
	j.way = (dirOf(in) + 2 + 4*j.r.IntN(2)) % 8 // left or right of its way
	return with(in, j.way)
}

// dirOf is the 8-way direction in's arrows hold (0 east, counter-
// clockwise), 0 with none.
func dirOf(in rules.Input) int {
	for d := range 8 {
		if a := Dir(d); a.Up == in.Up && a.Down == in.Down && a.Left == in.Left && a.Right == in.Right {
			return d
		}
	}
	return 0
}

// nearestMember is the point of camp c's creature nearest at in p (not
// fading), or home with none.
func nearestMember(p *rules.Picture, c int, at, home world.Pt) world.Pt {
	best, bd := home, 1e18
	for i := range p.NCreatures() {
		r := p.Creature(i)
		if cc, _, ok := rules.CampOf(r.ID); ok && cc == c && !r.Fade {
			q := pxPt(r.X, r.Y)
			if d := world.DistPx(at, q); d < bd {
				best, bd = q, d
			}
		}
	}
	return best
}

// Kiter opens one of its half's camps that walk after it (the mugs or the
// meeting), and as soon as the camp is awake walks away home, out of its
// 220 px leash, so the camp resets (map.md section 6); once the camp is
// idle again it waits kiteRest frames and goes back for another.
func Kiter(seed uint64) Driver { return &kiter{r: newRand(seed)} }

type kiter struct {
	r     *rand.Rand
	team  world.Team
	known bool
	camp  int
	mode  uint8 // 0 going in, 1 running, 2 resting
	rest  int
}

func (k *kiter) Next(p *rules.Picture, me game.SeatID) rules.Input {
	h, ok := own(p, me)
	if !ok {
		return rules.Input{}
	}
	at := pxPt(h.X, h.Y)
	if !k.known {
		k.team, k.known = teamAt(at), true
		k.camp = 2 + 2*k.r.IntN(2) + int(k.team) // the mugs or the meeting of its half
	}
	up, awake := campState(p, k.camp)
	home := world.Get().Camps[k.camp].Home
	switch {
	case k.mode == 0 && awake:
		k.mode = 1
	case k.mode == 1 && !awake:
		k.mode, k.rest = 2, kiteRest
	case k.mode == 2:
		if k.rest--; k.rest <= 0 {
			k.mode = 0
		}
		return rules.Input{}
	}
	if k.mode == 1 || !up {
		return walkTo(world.Get().Respawn[k.team], at, rules.Input{})
	}
	return walkTo(home, at, rules.Input{Attack: world.DistPx(at, home) <= jungleNear})
}

// pressing presses each ability key once in pressGap frames, in turn, so
// every press is an edge.
type pressing struct{}

func (pressing) next(h rules.HeroPic, in rules.Input, frame int) rules.Input {
	switch frame % (3 * pressGap) {
	case 0:
		in.Ab1 = h.CD[0] == 0
	case pressGap:
		in.Ab2 = h.CD[1] == 0
	case 2 * pressGap:
		in.Ab3 = h.CD[2] == 0
	}
	return in
}

// teamAt is the team whose respawn is nearer p (a 社畜 is first seen at
// its own).
func teamAt(p world.Pt) world.Team {
	w := world.Get()
	if world.DistPx(p, w.Respawn[world.TeamRed]) < world.DistPx(p, w.Respawn[world.TeamBlue]) {
		return world.TeamRed
	}
	return world.TeamBlue
}

// walkTo is in with the arrows of the way from at toward goal along the
// walkable ground.
func walkTo(goal, at world.Pt, in rules.Input) rules.Input {
	if d := flowDir(flowTo(goal), at); d >= 0 {
		return with(in, d)
	}
	return with(in, dirToward(at, goal))
}

// campState is whether camp c has creatures on the map in p (not fading)
// and whether any of them is awake.
func campState(p *rules.Picture, c int) (up, awake bool) {
	for i := range p.NCreatures() {
		r := p.Creature(i)
		if cc, _, ok := rules.CampOf(r.ID); ok && cc == c && !r.Fade {
			up = true
			awake = awake || r.Status&rules.UnitAwake != 0
		}
	}
	return up, awake
}

// nearestUpCamp is the camp of team t's half (its three and its clock;
// the meeting only with meeting set, the clock only with clock set) that is up and nearest at along the
// ground.
func nearestUpCamp(p *rules.Picture, t world.Team, at world.Pt, meeting, clock bool) (int, bool) {
	best, bd := -1, int32(1<<30)
	for _, c := range [...]int{0, 2, 4, 6} {
		if c == 4 && !meeting || c == 6 && !clock {
			continue
		}
		c += int(t)
		if up, _ := campState(p, c); !up {
			continue
		}
		if d := pathLen(flowTo(world.Get().Camps[c].Home), at); d < bd {
			best, bd = c, d
		}
	}
	return best, best >= 0
}
