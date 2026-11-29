package synth

import "math"

// Exported building blocks reused by the music engine
// (internal/audio/music).

// WaveAt evaluates a unit oscillator of shape w at phase p in [0, 1).
func WaveAt(w Wave, p float64) float64 { return waveAt(w, p) }

// Biquad is a filter with the same coefficients the effect synth uses.
type Biquad struct{ b biquad }

// Configure sets the filter type, cutoff in Hz and linear Q.
func (f *Biquad) Configure(t Filter, freq, q float64) { f.b.configure(t, freq, q) }

// Process filters one sample.
func (f *Biquad) Process(x float64) float64 { return f.b.process(x) }

// DBToQ converts Web Audio's lowpass/highpass Q (given in dB) to linear Q.
func DBToQ(db float64) float64 { return math.Pow(10, db/20) }
