// Package synth renders sound effects to float32 PCM, and is the music's
// instruments' building blocks. It has no ebiten dependency, so it is
// fully testable.
//
// LICENCE NOTICE: the sound recipes (waveforms, frequencies, durations,
// volumes, envelopes) in recipes.go are ported from pokesurvivor's
// js/core/audio.js, Copyright 2026 JPTER78
// (https://github.com/JPTER78/pokesurvivor), licensed under the PolyForm
// Noncommercial License 1.0.0. The app and its games must therefore stay
// non-commercial. See shell/sound/CREDITS.md.
package synth

import (
	"math"
	"math/rand/v2"
)

// SampleRate is the output sample rate in Hz.
const SampleRate = 48000

// Master gain: pokesurvivor's sfx bus (0.7 * 2.4) times its output gain 0.9.
const masterGain = 0.7 * 2.4 * 0.9

// Envelope constants from pokesurvivor's tone()/hiss().
const (
	attackTime = 0.006  // linear ramp from silence to Vol
	floorGain  = 0.0005 // exponential decay target
	startGain  = 0.0001
)

// Wave is an oscillator shape.
type Wave int

// Oscillator shapes.
const (
	Sine Wave = iota
	Square
	Triangle
	Sawtooth
)

// Kind selects what a Layer generates.
type Kind int

// Layer kinds.
const (
	Tone  Kind = iota // oscillator
	Noise             // filtered white noise
)

// Filter is a biquad type for noise layers.
type Filter int

// Filter types.
const (
	Lowpass Filter = iota
	Highpass
	Bandpass
)

// Layer is one voice of a recipe. Tones sweep exponentially from F0 to F1
// (F1 == 0 means no sweep); noise layers sweep the filter cutoff the same way.
type Layer struct {
	Kind     Kind
	Wave     Wave
	Filter   Filter
	F0, F1   float64 // Hz
	Dur      float64 // seconds
	Vol      float64 // peak gain
	At       float64 // start offset, seconds
	Q        float64 // filter Q (0 = 1); dB for low/highpass as in Web Audio
	NoAttack bool    // start at Vol instead of ramping up (kick drum)
}

// Recipe is a declarative sound: a set of layers mixed together.
type Recipe struct{ Layers []Layer }

// Duration is the length of the recipe in seconds.
func (r Recipe) Duration() float64 {
	d := 0.0
	for _, l := range r.Layers {
		d = math.Max(d, l.At+l.Dur)
	}
	return d
}

// Arp builds an arpeggio: one constant-pitch note every gap seconds.
func Arp(w Wave, freqs []float64, gap, dur, vol float64) []Layer {
	out := make([]Layer, len(freqs))
	for i, f := range freqs {
		out[i] = Layer{Wave: w, F0: f, F1: f, Dur: dur, Vol: vol, At: float64(i) * gap}
	}
	return out
}

// Render mixes the recipe to mono samples in [-1, 1]. The seed drives the
// noise generator, so the output is deterministic.
func Render(r Recipe, seed uint64) []float32 {
	n := int(math.Round(r.Duration() * SampleRate))
	mix := make([]float64, n)
	rng := rand.New(rand.NewPCG(seed, 0x9e3779b97f4a7c15))
	for _, l := range r.Layers {
		if l.Kind == Noise {
			renderNoise(mix, l, rng)
		} else {
			renderTone(mix, l)
		}
	}
	out := make([]float32, n)
	for i, v := range mix {
		out[i] = float32(math.Tanh(v * masterGain)) // soft clip ~ compressor
	}
	return out
}

// gainAt is the amplitude envelope at time t (seconds since layer start).
func gainAt(l Layer, t float64) float64 {
	if t < 0 || t >= l.Dur {
		return 0
	}
	if l.NoAttack || t >= attackTime {
		at := 0.0
		if !l.NoAttack {
			at = attackTime
		}
		span := l.Dur - at
		if span <= 0 {
			return floorGain
		}
		return l.Vol * math.Pow(floorGain/l.Vol, (t-at)/span)
	}
	return startGain + (l.Vol-startGain)*t/attackTime
}

// freqAt is the exponentially swept frequency at time t.
func freqAt(f0, f1, t, dur float64) float64 {
	if f1 <= 0 || f0 <= 0 || f1 == f0 || dur <= 0 {
		return f0
	}
	return f0 * math.Pow(f1/f0, t/dur)
}

func renderTone(mix []float64, l Layer) {
	start := int(math.Round(l.At * SampleRate))
	cnt := int(math.Round(l.Dur * SampleRate))
	phase := 0.0
	for i := 0; i < cnt && start+i < len(mix); i++ {
		t := float64(i) / SampleRate
		mix[start+i] += waveAt(l.Wave, phase) * gainAt(l, t)
		phase += freqAt(l.F0, l.F1, t, l.Dur) / SampleRate
		phase -= math.Floor(phase)
	}
}

func renderNoise(mix []float64, l Layer, rng *rand.Rand) {
	start := int(math.Round(l.At * SampleRate))
	cnt := int(math.Round(l.Dur * SampleRate))
	q := l.Q
	if q == 0 {
		q = 1
	}
	if l.Filter != Bandpass {
		q = math.Pow(10, q/20) // Web Audio: Q of low/highpass is in dB
	}
	var bq biquad
	for i := 0; i < cnt && start+i < len(mix); i++ {
		t := float64(i) / SampleRate
		bq.configure(l.Filter, freqAt(l.F0, l.F1, t, l.Dur), q)
		x := rng.Float64()*2 - 1
		mix[start+i] += bq.process(x) * gainAt(l, t)
	}
}

// waveAt evaluates a unit oscillator at phase p in [0, 1).
func waveAt(w Wave, p float64) float64 {
	switch w {
	case Sine:
		return math.Sin(2 * math.Pi * p)
	case Square:
		if p < 0.5 {
			return 1
		}
		return -1
	case Triangle:
		return 1 - 4*math.Abs(math.Mod(p+0.25, 1)-0.5)
	case Sawtooth:
		return 2*p - 1
	}
	return 0
}

// biquad is a direct-form-I filter using RBJ cookbook coefficients.
type biquad struct {
	b0, b1, b2, a1, a2 float64
	x1, x2, y1, y2     float64
}

func (b *biquad) configure(f Filter, freq, q float64) {
	freq = math.Min(math.Max(freq, 10), SampleRate*0.45)
	w := 2 * math.Pi * freq / SampleRate
	cw, alpha := math.Cos(w), math.Sin(w)/(2*q)
	var b0, b1, b2 float64
	switch f {
	case Highpass:
		b0, b1, b2 = (1+cw)/2, -(1 + cw), (1+cw)/2
	case Bandpass:
		b0, b1, b2 = alpha, 0, -alpha
	default:
		b0, b1, b2 = (1-cw)/2, 1-cw, (1-cw)/2
	}
	a0 := 1 + alpha
	b.b0, b.b1, b.b2 = b0/a0, b1/a0, b2/a0
	b.a1, b.a2 = -2*cw/a0, (1-alpha)/a0
}

func (b *biquad) process(x float64) float64 {
	y := b.b0*x + b.b1*b.x1 + b.b2*b.x2 - b.a1*b.y1 - b.a2*b.y2
	b.x2, b.x1, b.y2, b.y1 = b.x1, x, b.y1, y
	return y
}

// PCM converts mono float samples to 16-bit signed little-endian stereo
// (L and R identical), clipping to [-1, 1].
func PCM(s []float32) []byte {
	out := make([]byte, 0, len(s)*4)
	for _, v := range s {
		c := math.Max(-1, math.Min(1, float64(v)))
		i := int16(c * 32767)
		lo, hi := byte(uint16(i)), byte(uint16(i)>>8)
		out = append(out, lo, hi, lo, hi)
	}
	return out
}
