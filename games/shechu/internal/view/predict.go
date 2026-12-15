package view

import (
	"math"
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// Predictor draws the own 社畜 ahead of the pictures: the newest pictured
// point moved by phys.SlideFrom with the held direction, against the masks
// and the live copier and clock boxes, so the prediction obeys the same
// walls as the host (architecture 6.4).
//
// It walks the way the host does, one SlideFrom per tick of walkStep, so a
// straight walk or a wall slide predicted from a picture lands where the
// host's next pictures put it. When a new picture still disagrees with what
// was drawn by more than EaseOwnPx, the drawn point eases to the new one over
// EaseOwn, every eased point through the guard; a warp snaps.
type Predictor struct {
	walls  walls
	have   bool
	base   world.Pt // the newest pictured point
	warp   uint8
	speed  float64 // px/s
	frozen bool    // no nudge: dead, away, or (from M3) stunned, rooted, taunted, dashing
	tick   uint32
	at     time.Duration // when the newest picture arrived
	held   Dir8          // the direction of the last At, for the ease's start point
	lastX  float64       // the point the last At drew
	lastY  float64

	easing bool
	fromX  float64 // the drawn point when the ease began, map px
	fromY  float64
	easeAt time.Duration
}

// NewPredictor is a predictor over the walls of w.
func NewPredictor(w *world.World) *Predictor { return newPredictor(newWalls(w)) }

func newPredictor(ws walls) *Predictor { return &Predictor{walls: ws, held: DirNone} }

// Ready is whether a picture has been pushed, so At means something.
func (p *Predictor) Ready() bool { return p.have }

// Push takes the own 社畜's newest picture and the dynamic boxes live in it.
// A picture not newer than the last one is ignored.
func (p *Predictor) Push(h rules.HeroPic, tick uint32, dyn []world.Box, now time.Duration) {
	if p.have && tick <= p.tick {
		return
	}
	var ox, oy float64
	keep := p.have && h.Warp == p.warp
	if keep {
		ox, oy = p.drawn(p.held, now)
	}
	setDyn(p.walls, dyn)
	p.have, p.base, p.warp, p.tick, p.at = true, picPt(h.X, h.Y), h.Warp, tick, now
	p.speed, p.frozen = float64(h.Speed), noNudge(h)
	if !keep || p.frozen {
		// First picture or a warp: snap. Frozen (a dash, a knockback, a
		// control): drawn where pictured, every picture, so a 600 px/s
		// dash is not eased behind by EaseOwn.
		p.easing = false
		return
	}
	nx, ny := p.target(p.held, now)
	if math.Hypot(nx-ox, ny-oy) > EaseOwnPx {
		p.easeFrom(ox, oy, now) // from the point drawn now, so the ease starts where the eye is
	}
}

// noNudge is whether the own 社畜 must be drawn where pictured, without
// prediction: away, dead, held by a control (stunned, rooted, seized, or
// taunted: its feet walk to the taunter, not where the keys say) or on a
// forced move (its own dash, a knockback, a pull, a swap), where the
// host moves it and the keys do nothing.
func noNudge(h rules.HeroPic) bool {
	return h.Flags&(heroAway|heroDead|rules.HeroForced) != 0 || h.Status&heldStatus != 0
}

// heldStatus is the statuses under which the keys do not walk (a seize
// only stops the normal attack: design.md, so a seized 社畜 is predicted).
const heldStatus = StatusStun | StatusRoot | StatusTaunt

// easeFrom starts an ease from (x, y) at now toward the moving target.
func (p *Predictor) easeFrom(x, y float64, now time.Duration) {
	p.easing, p.fromX, p.fromY, p.easeAt = true, x, y, now
}

// At is where to draw the own 社畜 at now with held, in map px. Letting go
// of a key or turning takes back up to PredictMaxTks of predicted walking;
// that is eased too, so the 社畜 does not twitch backwards.
func (p *Predictor) At(held Dir8, now time.Duration) (x, y float64) {
	if p.have && p.held != DirNone && held != p.held {
		p.easeFrom(p.lastX, p.lastY, now)
	}
	p.held = held
	p.lastX, p.lastY = p.drawn(held, now)
	return p.lastX, p.lastY
}

// drawn is At without remembering held.
func (p *Predictor) drawn(held Dir8, now time.Duration) (x, y float64) {
	tx, ty := p.target(held, now)
	if !p.easing {
		return tx, ty
	}
	s := float64(now-p.easeAt) / float64(EaseOwn)
	if s >= 1 || s < 0 {
		p.easing = false
		return tx, ty
	}
	e := world.PX(p.fromX+(tx-p.fromX)*s, p.fromY+(ty-p.fromY)*s)
	if !p.walls.Free(world.LayerWalk, world.FootOf(world.KindHero), e) {
		guardFallbacks.Add(1)
		return tx, ty
	}
	return e.PxF()
}

// target is the newest pictured point walked ahead by held for the
// picture's age plus one tick, at most PredictMaxTks ticks: whole ticks one
// SlideFrom each, as the host walks, then the part tick.
func (p *Predictor) target(held Dir8, now time.Duration) (x, y float64) {
	if !p.have {
		return 0, 0
	}
	at := p.base
	l, f := world.LayerWalk, world.FootOf(world.KindHero)
	step := walkStep(held, p.speed)
	if p.frozen || step == (world.Pt{}) || !p.walls.Free(l, f, at) {
		return at.PxF()
	}
	age := max(float64(now-p.at)/float64(time.Second), 0)
	ahead := min(age*tps+1, PredictMaxTks)
	whole := int(ahead)
	for range whole {
		at = p.walls.SlideFrom(l, f, at, step)
	}
	if part := ahead - float64(whole); part > 0 {
		if d := scaleStep(step, part); d != (world.Pt{}) {
			at = p.walls.SlideFrom(l, f, at, d)
		}
	}
	return at.PxF()
}
