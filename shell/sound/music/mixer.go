package music

import (
	"encoding/binary"
	"math"
	"sync"
)

const frameBytes = 4 // 16-bit stereo

// FadeGains returns equal-power crossfade gains for progress p in [0,1]:
// the incoming track's gain and the outgoing track's gain.
func FadeGains(p float64) (in, out float64) {
	p = math.Max(0, math.Min(1, p))
	return math.Sin(p * math.Pi / 2), math.Cos(p * math.Pi / 2)
}

// layer is one looping track inside the mixer. level in [0,1] is the fade
// progress; dir is +1 while fading in, -1 while fading out.
type layer struct {
	id    int
	pcm   []byte
	pos   int // frame position
	level float64
	dir   float64
}

// Mixer is an infinite io.Reader of 16-bit stereo little-endian PCM that
// loops tracks and crossfades between them. Silent when nothing plays.
// Safe for concurrent use.
type Mixer struct {
	mu         sync.Mutex
	fadeFrames float64
	layers     []*layer
	current    int
}

// NewMixer creates a mixer whose crossfades last fadeFrames frames.
func NewMixer(fadeFrames int) *Mixer {
	if fadeFrames < 1 {
		fadeFrames = 1
	}
	return &Mixer{fadeFrames: float64(fadeFrames), current: -1}
}

// Current is the id of the track being faded in / playing, or -1.
func (m *Mixer) Current() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.current
}

// Layers is the number of tracks still audible (for tests).
func (m *Mixer) Layers() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.layers)
}

// Switch crossfades to the track id with the given PCM loop. The same id
// again, or empty PCM, is ignored.
func (m *Mixer) Switch(id int, pcm []byte) {
	if len(pcm) < frameBytes {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.current == id {
		return
	}
	m.fadeOutAll()
	m.layers = append(m.layers, &layer{id: id, pcm: pcm[:len(pcm)/frameBytes*frameBytes], dir: 1})
	m.current = id
}

// Stop fades everything out.
func (m *Mixer) Stop() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.fadeOutAll()
	m.current = -1
}

func (m *Mixer) fadeOutAll() {
	for _, l := range m.layers {
		l.dir = -1
	}
}

// Read fills p with whole frames (len(p) rounded down to a multiple of 4)
// and never returns an error.
func (m *Mixer) Read(p []byte) (int, error) {
	n := len(p) / frameBytes * frameBytes
	m.mu.Lock()
	defer m.mu.Unlock()
	for f := 0; f < n/frameBytes; f++ {
		var l, r float64
		for _, ly := range m.layers {
			g, _ := FadeGains(ly.level)
			o := ly.pos * frameBytes
			l += g * float64(int16(binary.LittleEndian.Uint16(ly.pcm[o:])))
			r += g * float64(int16(binary.LittleEndian.Uint16(ly.pcm[o+2:])))
			ly.pos = (ly.pos + 1) % (len(ly.pcm) / frameBytes)
			ly.level = math.Max(0, math.Min(1, ly.level+ly.dir/m.fadeFrames))
		}
		binary.LittleEndian.PutUint16(p[f*frameBytes:], uint16(clip16(l)))
		binary.LittleEndian.PutUint16(p[f*frameBytes+2:], uint16(clip16(r)))
	}
	m.prune()
	return n, nil
}

// prune drops fully faded-out layers.
func (m *Mixer) prune() {
	kept := m.layers[:0:0]
	for _, ly := range m.layers {
		if ly.dir < 0 && ly.level <= 0 {
			continue
		}
		kept = append(kept, ly)
	}
	m.layers = kept
}

func clip16(v float64) int16 {
	return int16(math.Max(-32768, math.Min(32767, math.Round(v))))
}
