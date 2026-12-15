package devdrive

import (
	"math"
	"math/rand/v2"

	"github.com/kaobei-alabo/you-be-the-ball/framework/game"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/kit"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// newRand is a driver's own seeded generator, apart from the match's.
func newRand(seed uint64) *rand.Rand { return rand.New(rand.NewPCG(seed, 0x64726976)) } // "driv"

// Chaos holds random keys, changed every 3-30 ticks, every ability included.
func Chaos(seed uint64) Driver { return &chaos{r: newRand(seed)} }

type chaos struct {
	r    *rand.Rand
	held rules.Input
	left int
}

func (c *chaos) Next(*rules.Picture, game.SeatID) rules.Input {
	if c.left > 0 {
		c.left--
		return c.held
	}
	b := c.r.Uint32()
	bit := func(i uint) bool { return b>>i&1 != 0 }
	c.held = rules.Input{Up: bit(0), Down: bit(1), Left: bit(2), Right: bit(3), Attack: bit(4), Ab1: bit(5), Ab2: bit(6), Ab3: bit(7)}
	c.left = chaosMin + c.r.IntN(chaosMax-chaosMin+1) - 1
	return c.held
}

// Lane walks out along lane (0 上路, 1 中路, 2 下路) toward the enemy base,
// holding Attack and pressing an ability now and then. Which way is "out"
// is decided at the first sight of the 社畜: away from whichever end of the
// lane it is nearer, which is its own base.
func Lane(lane int) Driver { return &laneDriver{l: &world.Get().Lanes[max(0, min(lane, 2))]} }

type laneDriver struct {
	l     *world.Lane
	way   float64 // +1 blue to red, -1 red to blue, 0 not yet known
	frame int
}

func (d *laneDriver) Next(p *rules.Picture, me game.SeatID) rules.Input {
	h, ok := own(p, me)
	if !ok {
		return rules.Input{}
	}
	d.frame++
	at := pxPt(h.X, h.Y)
	along, _ := d.l.Project(at)
	if d.way == 0 {
		d.way = 1
		if along > d.l.Len/2 {
			d.way = -1
		}
	}
	goal, _ := d.l.At(max(0, min(along+d.way*laneAhead, d.l.Len)))
	in := with(rules.Input{Attack: true}, dirToward(at, goal))
	switch d.frame % lanePress {
	case 0:
		in.Ab1 = true
	case lanePress / 3:
		in.Ab2 = true
	case 2 * lanePress / 3:
		in.Ab3 = true
	}
	return in
}

// Picker moves the pick cursor to char and locks it (the Pick phase: a
// 7x2 grid, cursor index = CharID, the first press shows the cursor,
// arrows move it by presses, Attack locks). Outside the Pick phase it
// holds nothing. If another seat takes char first it keeps pressing
// Attack in vain, and the timer picks for it.
func Picker(char kit.CharID) Driver { return &picker{want: int(char)} }

type picker struct {
	want  int
	frame int
}

func (k *picker) Next(p *rules.Picture, me game.SeatID) rules.Input {
	k.frame++
	if p == nil || p.Phase != rules.PhasePick || int(me) >= len(p.Pick) || p.Pick[me].Locked || k.frame%2 == 0 {
		return rules.Input{} // every other frame nothing, so each hold is a press
	}
	at := int(p.Pick[me].Cursor)
	switch col, want := at%pickCols, k.want%pickCols; {
	case at/pickCols < k.want/pickCols:
		return rules.Input{Down: true}
	case at/pickCols > k.want/pickCols:
		return rules.Input{Up: true}
	case col < want:
		return rules.Input{Right: true}
	case col > want:
		return rules.Input{Left: true}
	}
	return rules.Input{Attack: true}
}

// pxPt is a pictured whole-pixel point as a world.Pt.
func pxPt(x, y int16) world.Pt { return world.Pt{X: int32(x) * world.Sub, Y: int32(y) * world.Sub} }

// dirToward is the one of the 8 directions nearest the way from a to b.
func dirToward(a, b world.Pt) int {
	if a == b {
		return -1
	}
	ang := math.Atan2(-float64(b.Y-a.Y), float64(b.X-a.X))
	return (int(math.Round(ang/(math.Pi/4))) + 8) % 8
}
