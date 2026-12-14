package devdrive

import (
	"math"
	"math/rand/v2"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// WallHug walks diagonally into the nearest solid edge and keeps pushing:
// the driver that looks for ghosts. It finds the edge on the Walk mask
// (the one definition of what is solid), walks the diagonal that meets it
// soonest, and once the 社畜 stops moving it keeps pressing for a while,
// now and then tilted 45° so it also slides along the edge into the
// corners. Then it wanders off a random way and looks for the next edge.
func WallHug(seed uint64) Driver { return &hugger{r: newRand(seed), w: world.Get()} }

// hugMode is what the hugger is doing.
type hugMode uint8

const (
	hugSeek   hugMode = iota // walking toward the edge it chose
	hugPush                  // stopped against it, pushing on
	hugWander                // walking off a random way
)

type hugger struct {
	r     *rand.Rand
	w     *world.World
	mode  hugMode
	dir   int // the way it walks or pushes
	left  int // frames left in this mode (push and wander)
	still int // frames without moving
	last  world.Pt
	seen  bool
}

func (g *hugger) Next(p *rules.Picture, me game.SeatID) rules.Input {
	h, ok := own(p, me)
	if !ok {
		g.seen = false
		return rules.Input{}
	}
	at := pxPt(h.X, h.Y)
	if g.seen && at == g.last {
		g.still++
	} else {
		g.still = 0
	}
	if !g.seen {
		g.seek(at)
	}
	g.seen, g.last = true, at
	switch g.mode {
	case hugSeek:
		if g.still >= hugStuck {
			g.mode, g.left = hugPush, hugPushMin+g.r.IntN(hugPushMax-hugPushMin+1)
		}
	case hugPush:
		if g.left--; g.left <= 0 {
			g.mode, g.left = hugWander, hugWanderMin+g.r.IntN(hugWanderMax-hugWanderMin+1)
			g.dir = (g.dir + 2 + g.r.IntN(5)) % 8 // a way off the edge
		}
	case hugWander:
		if g.left--; g.left <= 0 {
			g.seek(at)
		}
	}
	d := g.dir
	if g.mode == hugPush && g.left%hugTilt < hugTilt/4 {
		d = (d + 7 + 2*(g.left/hugTilt%2)) % 8 // tilt 45° one way, then the other
	}
	return with(rules.Input{}, d)
}

// seek picks the diagonal along which the foot first meets closed ground
// (a random one if none is within hugLook), and starts walking it.
func (g *hugger) seek(at world.Pt) {
	g.mode, g.still = hugSeek, 0
	best, bestD := -1, math.MaxInt
	start := g.r.IntN(4) // ties go to a random diagonal
	for k := range 4 {
		d := 1 + 2*((start+k)%4)
		if n := g.reach(at, d); n < bestD {
			best, bestD = d, n
		}
	}
	if bestD > hugLook {
		best = 1 + 2*g.r.IntN(4)
	}
	g.dir = best
}

// reach is how far, in px, a 社畜's foot can go from at in direction d
// before it touches closed ground (more than hugLook if it is that free).
func (g *hugger) reach(at world.Pt, d int) int {
	f := world.FootOf(world.KindHero)
	ux, uy := math.Cos(float64(d)*math.Pi/4), -math.Sin(float64(d)*math.Pi/4)
	m := &g.w.Masks[world.LayerWalk]
	for n := hugProbe; n <= hugLook; n += hugProbe {
		q := at.Add(world.PX(ux*float64(n), uy*float64(n)))
		if !m.FreeBox(f.Box(q)) {
			return n
		}
	}
	return hugLook + 1
}
