package view

import (
	"math"
	"time"
)

// RenderClock is the tick the screen shows, kept RenderDelay behind the
// newest picture: it runs a little fast or slow to catch up and jumps when
// far off, so pictures arriving in bursts still draw smoothly
// (architecture 6.4).
//
// Its target is the newest tick plus the time since that picture arrived,
// minus RenderDelay, and never past the newest tick: in a stall the clock
// stops on the last picture instead of guessing. Inside ClockSlack it runs
// at the true rate, beyond it ClockRate faster or slower, beyond ClockJump
// it jumps. It never runs backwards, so nothing drawn steps back in time.
type RenderClock struct {
	r      float64 // ticks
	newest uint32
	have   bool
	t      time.Duration // the clock's own time, advanced by Advance
	seen   time.Duration // when the newest picture arrived
}

// resync is how far the clock's own time may drift from the times Observe
// is given before it is set to them again.
const resync = 100 * time.Millisecond

// Observe notes that the picture of tick arrived at now. A tick not newer
// than the newest seen (a repeat) changes nothing.
func (c *RenderClock) Observe(tick uint32, now time.Duration) {
	if !c.have {
		c.have, c.newest, c.t, c.seen = true, tick, now, now
		c.r = math.Max(float64(tick)-RenderDelay.Seconds()*tps, 0)
		return
	}
	if d := c.t - now; d > resync || d < -resync {
		c.t = now
	}
	if tick <= c.newest {
		return
	}
	c.newest, c.seen = tick, now
}

// Target is where the clock is heading now, in ticks.
func (c *RenderClock) Target() float64 {
	since := max(c.t-c.seen, 0).Seconds()
	return math.Min(float64(c.newest)+(since-RenderDelay.Seconds())*tps, float64(c.newest))
}

// Advance moves the clock on by dt seconds and returns it, in ticks.
func (c *RenderClock) Advance(dt float64) float64 {
	if !c.have {
		return 0
	}
	dt = min(max(dt, 0), maxFrameDt)
	c.t += time.Duration(dt * float64(time.Second))
	target := c.Target()
	off := (target - (c.r + dt*tps)) / tps // seconds after a true-rate step, + when behind
	rate := 1.0
	switch {
	case math.Abs(off) > ClockJump.Seconds():
		c.r = math.Max(target, c.r)
		return c.r
	case off > ClockSlack.Seconds():
		rate = 1 + ClockRate
	case off < -ClockSlack.Seconds():
		rate = 1 - ClockRate
	}
	c.r = math.Min(c.r+dt*tps*rate, float64(c.newest))
	return c.r
}

// R is the clock as last advanced, in ticks.
func (c *RenderClock) R() float64 { return c.r }
