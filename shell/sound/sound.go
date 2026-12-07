// Package sound is the app's one audio output and its volumes [spec Q18]:
// Ebitengine allows a single audio context per program, and the player sets
// the music and effect volumes once, in the app's settings, for every game.
// A game keeps its own effects and plays them through Context, scaled by
// SFX; the music is shared (PlayMusic).
package sound

import (
	"math"
	"sync"

	"github.com/hajimehoshi/ebiten/v2/audio"

	"github.com/kaobei-alabo/you-be-the-ball/shell/sound/synth"
)

// SampleRate is the rate every game's sounds are made at.
const SampleRate = synth.SampleRate

var (
	ctxOnce sync.Once
	ctx     *audio.Context

	mu               sync.Mutex
	musicVol, sfxVol = 1.0, 1.0
)

// Context is the program's audio context.
func Context() *audio.Context {
	ctxOnce.Do(func() { ctx = audio.NewContext(SampleRate) })
	return ctx
}

// SetVolumes sets the music and effects volumes, each 0 (off) to 1. The
// music playing follows at once.
func SetVolumes(m, s float64) {
	mu.Lock()
	musicVol, sfxVol = clamp(m), clamp(s)
	mu.Unlock()
	if p := playing(); p != nil {
		p.follow()
	}
}

// Music is the music volume, 0 to 1.
func Music() float64 {
	mu.Lock()
	defer mu.Unlock()
	return musicVol
}

// SFX is the effects volume, 0 to 1.
func SFX() float64 {
	mu.Lock()
	defer mu.Unlock()
	return sfxVol
}

func clamp(v float64) float64 { return math.Max(0, math.Min(1, v)) }
