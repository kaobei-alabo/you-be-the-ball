package view

import (
	"math"
	"time"

	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/rules"
	"github.com/kaobei-alabo/you-be-the-ball/games/shechu/internal/world"
)

// Predictor draws the own 社畜 ahead of the pictures: the newest pictured
// point walked on by phys.SlideFrom, against the masks and the live copier
// and clock boxes, so the prediction obeys the same walls as the host
// (architecture 6.4).
//
// The host has not yet applied the keys of the last moments when a
// picture arrives: they are still on the wire. So the predictor keeps a log
// of what was held and when, measures how long a change of direction takes
// to come back in the pictures (the lag), and walks the newest pictured
// point on with each tick's own held direction from the log, one SlideFrom
// per tick as the host walks. A key pressed therefore moves the 社畜 at
// once, and a release does not take back steps the host will still make.
// When a new picture disagrees with what was drawn by more than EaseOwnPx
// (a push by another unit, a lag misjudged), the drawn point eases to the
// new one over EaseOwn, every eased point through the guard; a warp snaps.
type Predictor struct {
	walls   walls
	have    bool
	base    world.Pt // the newest pictured point
	warp    uint8
	speed   float64 // px/s
	frozen  bool    // no nudge: dead, away, stunned, rooted, taunted, a forced move
	tick    uint32
	at      time.Duration // when the newest picture arrived, steadied (arrivals)
	arrival arrivals
	held    Dir8    // the direction of the last At
	lastX   float64 // the point the last At drew
	lastY   float64
	log     heldLog
	lag     lagMeter

	easing bool
	fromX  float64 // the drawn point when the ease began, map px
	fromY  float64
	easeAt time.Duration
}

// NewPredictor is a predictor over the walls of w.
func NewPredictor(w *world.World) *Predictor { return newPredictor(newWalls(w)) }

func newPredictor(ws walls) *Predictor {
	p := &Predictor{walls: ws, held: DirNone}
	p.lag.reset()
	return p
}

// Ready is whether a picture has been pushed, so At means something.
func (p *Predictor) Ready() bool { return p.have }

// Lag is the measured delay from a key to the pictures, in ticks.
func (p *Predictor) Lag() float64 { return p.lag.ticks }

// Push takes the own 社畜's newest picture and the dynamic boxes live in it.
// A picture not newer than the last one is ignored.
func (p *Predictor) Push(h rules.HeroPic, tick uint32, dyn []world.Box, now time.Duration) {
	if p.have && tick <= p.tick {
		return
	}
	var ox, oy float64
	keep := p.have && h.Warp == p.warp
	if keep {
		ox, oy = p.drawn(now)
	}
	setDyn(p.walls, dyn)
	pt := picPt(h.X, h.Y)
	at := p.arrival.of(tick, now)
	p.lag.picture(h.Facing, p.have && pt != p.base, at)
	p.have, p.base, p.warp, p.tick, p.at = true, pt, h.Warp, tick, at
	was := p.frozen
	p.speed, p.frozen = float64(h.Speed), noNudge(h)
	if !keep || p.frozen && was {
		// First picture or a warp: snap. Frozen (a dash, a knockback, a
		// control): drawn where pictured, every picture, so a 600 px/s
		// dash is not eased behind by EaseOwn; only the change into it
		// and out of it is eased, below, since the walk drawn ahead
		// meets the pictured point there.
		p.easing = false
		return
	}
	nx, ny := p.target(now)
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

// At is where to draw the own 社畜 at now with held, in map px. Every call
// logs what is held, so it should be called each frame. Letting go takes
// back the part of a tick already drawn ahead; that is eased from the point
// drawn, so the 社畜 stops where it is instead of twitching backwards. A
// new direction is not eased: it must answer at once.
func (p *Predictor) At(held Dir8, now time.Duration) (x, y float64) {
	if held != p.held {
		p.lag.pressed(held, now)
		if p.have && p.held != DirNone && held == DirNone {
			p.easeFrom(p.lastX, p.lastY, now)
		}
	}
	p.held = held
	p.log.add(held, now)
	p.lastX, p.lastY = p.drawn(now)
	return p.lastX, p.lastY
}

// drawn is the point to draw at now: the target, or the ease toward it.
func (p *Predictor) drawn(now time.Duration) (x, y float64) {
	tx, ty := p.target(now)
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

// target is the newest pictured point walked ahead for the ticks the host
// has not shown yet: the picture's age plus the lag, at most PredictMaxTks.
// Tick k ahead walks the direction held at (arrival − lag + k ticks), when
// the host was given the keys of that tick; whole ticks one SlideFrom
// each, as the host walks, then the part tick.
func (p *Predictor) target(now time.Duration) (x, y float64) {
	if !p.have {
		return 0, 0
	}
	at := p.base
	l, f := world.LayerWalk, world.FootOf(world.KindHero)
	if p.frozen || p.speed == 0 || !p.walls.Free(l, f, at) {
		return at.PxF()
	}
	age := max(float64(now-p.at)/float64(time.Second), 0)
	ahead := min(age*tps+p.lag.ticks, PredictMaxTks)
	from := p.at - ticksDur(p.lag.ticks)
	whole := int(ahead)
	for k := 1; k <= whole; k++ {
		if step := walkStep(p.log.at(from+ticksDur(float64(k))), p.speed); step != (world.Pt{}) {
			at = p.walls.SlideFrom(l, f, at, step)
		}
	}
	if part := ahead - float64(whole); part > 0 {
		step := walkStep(p.log.at(from+ticksDur(ahead)), p.speed)
		if d := scaleStep(step, part); d != (world.Pt{}) {
			at = p.walls.SlideFrom(l, f, at, d)
		}
	}
	return at.PxF()
}

// ticksDur is n ticks as a duration.
func ticksDur(n float64) time.Duration { return time.Duration(n / tps * float64(time.Second)) }
