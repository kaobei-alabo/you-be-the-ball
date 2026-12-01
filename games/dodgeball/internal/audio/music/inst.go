package music

import (
	"math"
	"math/rand/v2"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/audio/synth"
)

// Instruments ported (as approximations of the Web Audio graphs) from
// pokesurvivor js/core/audio.js, Copyright 2026 JPTER78, PolyForm
// Noncommercial 1.0.0. Envelope times/peaks/filters follow the original.

const (
	floor     = 0.0001 // silence target of the original envelopes
	tauToTail = 6.0    // a voice is cut after this many release time constants
)

// canvas is the circular mix the voices are added to. Writes wrap around the
// end so notes that ring past the loop point continue at its start, which
// makes the loop seamless.
type canvas struct {
	dry, wet []float64
	rng      *rand.Rand
}

func newCanvas(n int, seed uint64) *canvas {
	return &canvas{
		dry: make([]float64, n),
		wet: make([]float64, n),
		rng: rand.New(rand.NewPCG(seed, 0x9e3779b97f4a7c15)),
	}
}

// play adds a voice of `length` seconds starting at sample `start`. fn gives
// the voice output at time t; send is its reverb send amount.
func (c *canvas) play(start int, length, send float64, fn func(t float64) float64) {
	n := len(c.dry)
	cnt := int(length * SampleRate)
	for i := 0; i < cnt; i++ {
		v := fn(float64(i) / SampleRate)
		j := (start + i) % n
		c.dry[j] += v
		c.wet[j] += v * send
	}
}

func (c *canvas) noise() float64 { return c.rng.Float64()*2 - 1 }

// envelope reproduces gainEnv(): linear attack to peak, exponential settle
// to peak*sus (time constant max(0.02, dur*0.4)), then release.
func envelope(a, peak, dur, rel, sus float64) func(t float64) float64 {
	tc := math.Max(0.02, dur*0.4)
	target := peak * sus
	settle := func(t float64) float64 { return target + (peak-target)*math.Exp(-(t-a)/tc) }
	atRel := settle(math.Max(dur, a))
	return func(t float64) float64 {
		switch {
		case t < a:
			return floor + (peak-floor)*t/a
		case t < dur:
			return settle(t)
		default:
			return atRel * math.Exp(-(t-dur)/(rel/3))
		}
	}
}

// expDecay is a linear attack followed by an exponential ramp to end at tEnd.
func expDecay(a, peak, end, tEnd float64) func(t float64) float64 {
	return func(t float64) float64 {
		if t < a {
			return floor + (peak-floor)*t/a
		}
		if t >= tEnd {
			return end
		}
		return peak * math.Pow(end/peak, (t-a)/(tEnd-a))
	}
}

// osc is a phase-accumulating oscillator.
type osc struct {
	w     synth.Wave
	phase float64
}

func (o *osc) next(freq float64) float64 {
	v := synth.WaveAt(o.w, o.phase)
	o.phase += freq / SampleRate
	o.phase -= math.Floor(o.phase)
	return v
}

func filter(t synth.Filter, freq, q float64) *synth.Biquad {
	b := &synth.Biquad{}
	b.Configure(t, freq, q)
	return b
}

// lowQ / highQ: Web Audio's Q for low/high-pass filters is in dB.
func lowpass(freq, qdB float64) *synth.Biquad {
	return filter(synth.Lowpass, freq, synth.DBToQ(qdB))
}

type instrument func(c *canvas, start int, e Event, dur float64)

var instruments = map[string]instrument{
	"flute":  flute,
	"bell":   bell,
	"pluck":  pluck,
	"bass":   bass,
	"pad":    pad,
	"lead":   lead,
	"kick":   kick,
	"snare":  snare,
	"hat":    hat,
	"shaker": shaker,
}

// vibrato returns a frequency deviation generator: depth f*rate ramps in over
// `ramp` seconds, LFO at hz.
func vibrato(depth, hz, ramp float64) func(t float64) float64 {
	return func(t float64) float64 {
		return depth * math.Min(1, t/ramp) * math.Sin(2*math.Pi*hz*t)
	}
}

func flute(c *canvas, start int, e Event, d float64) {
	v := e.Vel
	env := envelope(0.045, 0.2*v, d, 0.14, 0.82)
	lp := lowpass(3600, 0.5)
	o1, o2 := &osc{w: synth.Triangle}, &osc{w: synth.Sine}
	vib := vibrato(e.Freq*0.007, 5.3, math.Min(0.35, d))
	bp := filter(synth.Bandpass, e.Freq*2.2, 2)
	c.play(start, d+0.3, 0.35, func(t float64) float64 {
		dev := vib(t)
		s := o1.next(e.Freq+dev) + 0.18*o2.next(e.Freq*2+dev)
		if t < 0.09 {
			s += bp.Process(c.noise() * 0.25 * math.Pow(0.004, t/0.08))
		}
		return lp.Process(env(t) * s)
	})
}

func bell(c *canvas, start int, e Event, d float64) {
	end := math.Min(d, 0.45) + 0.45
	env := expDecay(0.004, 0.22*e.Vel, 0.0008, end)
	hi := expDecay(0.0001, 0.35, 0.001, 0.09)
	o1, o2 := &osc{w: synth.Sine}, &osc{w: synth.Sine}
	c.play(start, end+0.05, 0.3, func(t float64) float64 {
		s := env(t) * o1.next(e.Freq)
		if t < 0.12 {
			s += env(t) * hi(t) * o2.next(e.Freq*4)
		}
		return s
	})
}

func pluck(c *canvas, start int, e Event, d float64) {
	end := math.Min(d, 0.35) + 0.25
	env := expDecay(0.005, 0.11*e.Vel, 0.0008, end)
	o := &osc{w: synth.Sawtooth}
	lp := lowpass(3200, 2)
	f1 := math.Max(300, e.Freq*1.8)
	c.play(start, end+0.05, 0.2, func(t float64) float64 {
		if t < 0.22 { // exponential cutoff sweep, updated in blocks
			cut := 3200 * math.Pow(f1/3200, t/0.22)
			if int(t*SampleRate)%32 == 0 {
				lp.Configure(synth.Lowpass, cut, synth.DBToQ(2))
			}
		}
		return lp.Process(env(t) * o.next(e.Freq))
	})
}

func bass(c *canvas, start int, e Event, d float64) {
	env := envelope(0.008, 0.34*e.Vel, d*0.9, 0.08, 0.65)
	lp := lowpass(900, 0.7)
	tri, sq := &osc{w: synth.Triangle}, &osc{w: synth.Square}
	c.play(start, d+0.2, 0, func(t float64) float64 {
		return lp.Process(env(t) * (tri.next(e.Freq) + 0.25*sq.next(e.Freq)))
	})
}

func pad(c *canvas, start int, e Event, d float64) {
	env := envelope(0.35, 0.05*e.Vel, d, 0.7, 0.9)
	lp := lowpass(1100, 0.6)
	a, b := &osc{w: synth.Sawtooth}, &osc{w: synth.Sawtooth}
	c.play(start, d+1, 0.5, func(t float64) float64 {
		return lp.Process(env(t) * (a.next(e.Freq*1.004) + b.next(e.Freq*0.996)))
	})
}

func lead(c *canvas, start int, e Event, d float64) {
	env := envelope(0.01, 0.075*e.Vel, d, 0.08, 0.75)
	lp := lowpass(2600, 1)
	a, b := &osc{w: synth.Square}, &osc{w: synth.Square}
	vib := vibrato(e.Freq*0.008, 6, 0.2)
	c.play(start, d+0.2, 0.2, func(t float64) float64 {
		dev := vib(t)
		return lp.Process(env(t) * (a.next(e.Freq+dev) + b.next(e.Freq*1.006+dev)))
	})
}

func kick(c *canvas, start int, e Event, _ float64) {
	o := &osc{w: synth.Sine}
	c.play(start, 0.25, 0, func(t float64) float64 {
		f := 42.0
		if t < 0.13 {
			f = 150 * math.Pow(42.0/150, t/0.13)
		}
		g := 0.55 * e.Vel * math.Pow(0.001/(0.55*e.Vel), math.Min(t, 0.22)/0.22)
		return g * o.next(f)
	})
}

func snare(c *canvas, start int, e Event, _ float64) {
	hp := filter(synth.Highpass, 1300, synth.DBToQ(0.7))
	tri := &osc{w: synth.Triangle}
	c.play(start, 0.15, 0.15, func(t float64) float64 {
		s := 0.0
		if t < 0.13 {
			s = hp.Process(c.noise() * 0.22 * e.Vel * math.Pow(0.001/(0.22*e.Vel), t/0.13))
		}
		if t < 0.08 {
			s += 0.12 * e.Vel * math.Pow(0.001/(0.12*e.Vel), t/0.08) * tri.next(190)
		}
		return s
	})
}

func hat(c *canvas, start int, e Event, _ float64) {
	hp := filter(synth.Highpass, 7500, synth.DBToQ(0.7))
	c.play(start, 0.05, 0, func(t float64) float64 {
		return hp.Process(c.noise() * 0.08 * e.Vel * math.Pow(0.001/(0.08*e.Vel), math.Min(t, 0.045)/0.045))
	})
}

func shaker(c *canvas, start int, e Event, _ float64) {
	bp := filter(synth.Bandpass, 5200, 1.2)
	env := expDecay(0.012, 0.07*e.Vel, 0.001, 0.07)
	c.play(start, 0.08, 0, func(t float64) float64 {
		return bp.Process(c.noise() * env(t))
	})
}
