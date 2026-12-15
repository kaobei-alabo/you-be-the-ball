package devdrive

import (
	"math"
	"math/rand/v2"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// Drivers that use the abilities: Caster closes on the nearest enemy 社畜
// and casts everything as soon as it is ready; Bully does the same from
// where its pushes, pulls, dashes and swaps put units into walls. Both read
// the cooldowns off the picture (HeroPic.CD: 0 is ready, rules.CDLocked an
// ability 3 not yet unlocked) and press on every other frame, so each
// press is an edge.

// Caster walks out along a lane (seed mod 3) until an enemy 社畜 is
// within sight, then at the nearest one, holds Attack and presses every
// ability as soon as its cooldown shows ready; near the enemy it strafes
// a random way now and then, so fights move about.
func Caster(seed uint64) Driver {
	return &caster{r: newRand(seed), lane: Lane(int(seed % 3)).(*laneDriver)}
}

type caster struct {
	r      *rand.Rand
	lane   *laneDriver
	teams  teamBook
	frame  int
	strafe int // the way it strafes, while left > 0
	left   int
}

func (c *caster) Next(p *rules.Picture, me game.SeatID) rules.Input {
	c.teams.see(p)
	h, ok := own(p, me)
	if !ok {
		return rules.Input{}
	}
	c.frame++
	at := pxPt(h.X, h.Y)
	in := rules.Input{Attack: true}
	foe, seen := c.teams.nearestFoe(p, me, at)
	switch {
	case !seen || world.DistPx(at, foe) > bullySight:
		in = c.lane.Next(p, me)
		in.Ab1, in.Ab2, in.Ab3 = false, false, false
	case c.left > 0:
		c.left--
		in = with(in, c.strafe)
	case seen && world.DistPx(at, foe) > casterClose:
		in = with(in, dirToward(at, foe))
	case c.r.IntN(casterStrafe) == 0:
		c.strafe, c.left = c.r.IntN(8), 10+c.r.IntN(30)
	}
	pressReady(&in, h, c.frame)
	return in
}

// pressReady presses every ability h shows ready, each key once every
// pressGap frames (staggered), so a key with no target yet is not pressed
// every frame: each press is an edge, and a refused press (EvNoTarget)
// is rare enough not to crowd the frame's events.
//
// A 限時動態 marker waiting (HeroRecast) is gone back to once it is
// returnAfter frames old or so: the key of the row with the recast is
// pressed again on the frames its slot would be, every returnAfter.
func pressReady(in *rules.Input, h rules.HeroPic, frame int) {
	keys := [3]*bool{&in.Ab1, &in.Ab2, &in.Ab3}
	for k, key := range keys {
		due := frame%pressGap == k*pressGap/3
		*key = h.CD[k] == 0 && due
		if h.Flags&rules.HeroRecast != 0 && h.Char >= 0 && kit.Get(kit.CharID(h.Char)).Ab[k].Recast != nil {
			*key = due && frame%returnAfter < pressGap
		}
	}
}

// Bully is the driver that looks for ghosts with abilities: it walks out
// along a lane (seed mod 3) until an enemy 社畜 is in sight, takes the
// nearest one, finds the solid nearest it, and stands where its abilities
// send the enemy into that solid — on the far side, so a knockback or
// charge throws it at the wall; or between it and the wall, so a pull
// drags it along the wall and a swap leaves it at the wall — then casts
// everything ready; or it walks into the nearest wall and dashes at it.
// Modes change every few seconds.
func Bully(seed uint64) Driver {
	return &bully{r: newRand(seed), w: world.Get(), lane: Lane(int(seed % 3)).(*laneDriver)}
}

type bully struct {
	r     *rand.Rand
	w     *world.World
	lane  *laneDriver
	teams teamBook
	frame int
	mode  int // 0 far side, 1 wall side, 2 dash into a wall
	left  int
}

func (b *bully) Next(p *rules.Picture, me game.SeatID) rules.Input {
	b.teams.see(p)
	h, ok := own(p, me)
	if !ok {
		return rules.Input{}
	}
	b.frame++
	if b.left--; b.left <= 0 {
		b.mode, b.left = b.r.IntN(3), bullyMin+b.r.IntN(bullyMax-bullyMin)
	}
	at := pxPt(h.X, h.Y)
	foe, seen := b.teams.nearestFoe(p, me, at)
	if !seen || world.DistPx(at, foe) > bullySight {
		in := b.lane.Next(p, me)
		in.Ab1, in.Ab2, in.Ab3 = false, false, false
		return in
	}
	if b.mode == 2 {
		return b.intoWall(h, at)
	}
	d, n := nearestWall(b.w, foe)
	u := unitOf(d)
	goal := foe
	if n <= hugLook {
		if b.mode == 0 {
			goal = foe.Add(world.PX(-u[0]*bullyGap, -u[1]*bullyGap))
		} else {
			goal = foe.Add(world.PX(u[0]*float64(max(n-14, 0)), u[1]*float64(max(n-14, 0))))
		}
	}
	in := rules.Input{Attack: true}
	if world.DistPx(at, goal) > bullyClose {
		in = with(in, dirToward(at, goal))
	}
	pressReady(&in, h, b.frame)
	return in
}

// intoWall walks at the nearest wall, presses its abilities against it
// (a dash with no target goes along the facing, into the wall).
func (b *bully) intoWall(h rules.HeroPic, at world.Pt) rules.Input {
	d, _ := nearestWall(b.w, at)
	in := with(rules.Input{}, d)
	pressReady(&in, h, b.frame)
	return in
}

// nearestWall is the one of 8 directions in which a 社畜's foot at at
// first meets closed ground, and how far (more than hugLook if nowhere
// near).
func nearestWall(w *world.World, at world.Pt) (int, int) {
	best, bestN := 0, math.MaxInt
	for d := range 8 {
		if n := reachPx(w, at, d); n < bestN {
			best, bestN = d, n
		}
	}
	return best, bestN
}

// reachPx is how far, in px, a 社畜's foot can go from at in direction d
// before it touches closed ground (more than hugLook if it is that free).
func reachPx(w *world.World, at world.Pt, d int) int {
	f := world.FootOf(world.KindHero)
	u := unitOf(d)
	m := &w.Masks[world.LayerWalk]
	for n := hugProbe; n <= hugLook; n += hugProbe {
		if !m.FreeBox(f.Box(at.Add(world.PX(u[0]*float64(n), u[1]*float64(n))))) {
			return n
		}
	}
	return hugLook + 1
}

// unitOf is direction d (0..7 from east counter-clockwise, y south) as a
// unit vector.
func unitOf(d int) [2]float64 {
	a := float64(d) * math.Pi / 4
	return [2]float64{math.Cos(a), -math.Sin(a)}
}

// teamBook is which team each seat is on, as a driver can tell from the
// pictures alone: every 社畜 stands by its own team's respawn point in the
// 3-2-1, so the first Countdown picture says; until one is seen, seats
// alternate (the default 輪流).
type teamBook struct {
	team [game.MaxSeats]world.Team
	ok   bool
}

func (t *teamBook) see(p *rules.Picture) {
	if t.ok || p == nil {
		return
	}
	w := world.Get()
	for i, h := range p.Heroes {
		t.team[i] = world.Team(i % 2)
		if p.Phase == rules.PhaseCountdown && h.Char >= 0 {
			at := pxPt(h.X, h.Y)
			t.team[i] = world.TeamBlue
			if world.DistPx(at, w.Respawn[world.TeamRed]) < world.DistPx(at, w.Respawn[world.TeamBlue]) {
				t.team[i] = world.TeamRed
			}
		}
	}
	t.ok = p.Phase == rules.PhaseCountdown
}

// nearestFoe is the point of the nearest enemy 社畜 in play, if any.
func (t *teamBook) nearestFoe(p *rules.Picture, me game.SeatID, at world.Pt) (world.Pt, bool) {
	var best world.Pt
	bestD, found := math.Inf(1), false
	for i := range p.Heroes {
		if t.team[i] == t.team[me] {
			continue
		}
		if h, ok := own(p, game.SeatID(i)); ok {
			q := pxPt(h.X, h.Y)
			if d := world.DistPx(at, q); d < bestD {
				best, bestD, found = q, d, true
			}
		}
	}
	return best, found
}
