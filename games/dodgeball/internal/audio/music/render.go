package music

import (
	"fmt"
	"math"
)

const (
	// musicGain is pokesurvivor's music bus level before the master volume.
	musicGain = 0.7
	// reverbLevel scales the (cheap Schroeder-style) reverb return.
	reverbLevel  = 0.55
	combFeedback = 0.84
)

// Comb delays in samples at 48 kHz (classic Freeverb tunings scaled).
var combDelays = [...]int{1214, 1292, 1389, 1476}

// RenderSong renders one seamless loop of the song to mono float samples in
// [-1, 1]. Notes ringing past the loop end wrap into its start, so the loop
// point has no click. The seed drives the noise-based drums.
func RenderSong(s Song, seed uint64) ([]float32, error) {
	c, err := Compile(s)
	if err != nil {
		return nil, err
	}
	n := c.Frames()
	cv := newCanvas(n, seed)
	sd := c.StepSeconds()
	for i := 0; i < c.Steps; i++ {
		t := float64(i) * sd
		if i%4 == 2 { // swing: delay the off-beat eighths
			t += c.Swing * sd
		}
		start := int(math.Round(t * SampleRate))
		for _, e := range c.Events[i] {
			inst, ok := instruments[e.Inst]
			if !ok {
				return nil, fmt.Errorf("music: song %q: unknown instrument %q", s.Name, e.Inst)
			}
			inst(cv, start, e, float64(e.Len)*sd)
		}
	}
	rev := reverb(cv.wet)
	out := make([]float32, n)
	for i := range out {
		out[i] = float32(math.Tanh((cv.dry[i] + reverbLevel*rev[i]) * musicGain))
	}
	return out, nil
}

// reverb runs parallel feedback combs over x treated as a circular signal
// (two passes, so the tail of the loop's end reaches its start).
func reverb(x []float64) []float64 {
	n := len(x)
	out := make([]float64, n)
	for _, d := range combDelays {
		if d >= n {
			continue
		}
		y := make([]float64, n)
		for pass := 0; pass < 2; pass++ {
			for i := 0; i < n; i++ {
				prev := y[(i-d+n)%n]
				y[i] = x[i] + combFeedback*prev
			}
		}
		for i := range out {
			out[i] += y[i] / float64(len(combDelays)) * (1 - combFeedback)
		}
	}
	return out
}
