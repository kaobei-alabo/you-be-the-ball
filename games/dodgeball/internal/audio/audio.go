// Package audio plays the game's sound effects [spec 11]. Effects are
// synthesised in Go from parameters ported from pokesurvivor
// (PolyForm Noncommercial — see CREDITS.md); there are no audio files.
package audio

import (
	"fmt"
	"math"
	"sync"
	"time"

	ebaudio "github.com/hajimehoshi/ebiten/v2/audio"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/audio/synth"
)

// Sound names a sound effect. The comment gives the pokesurvivor effect it
// is ported from.
type Sound int

const (
	SoundCountdown Sound = iota // select  — 3, 2, 1
	SoundGo                     // confirm — GO
	SoundLaunch                 // ball
	SoundHit                    // hurt
	SoundDog                    // boss    — dog cinematic starts
	SoundLand                   // shake   — landing / out-of-bounds respawn
	SoundWin                    // levelup — employees survive the deadline
	SoundLose                   // gameover
	SoundMenuMove               // click
	SoundMenuOK                 // confirm
	SoundMenuBack               // back
	SoundPause                  // pause
	SoundCinematic              // legend + judge sting — dog cinematic (optional, UI may switch to it)
	soundCount
)

const (
	// masterVolume scales every effect (0..1).
	masterVolume = 0.8
	// minGap is the minimum time between two plays of the same sound.
	minGap = 40 * time.Millisecond
	// noiseSeed makes the pre-rendered noise deterministic.
	noiseSeed = 1
)

var recipes = map[Sound]synth.Recipe{
	SoundCountdown: synth.Select,
	SoundGo:        synth.Confirm,
	SoundLaunch:    synth.Ball,
	SoundHit:       synth.Hurt,
	SoundDog:       synth.Boss,
	SoundLand:      synth.Shake,
	SoundWin:       synth.LevelUp,
	SoundLose:      synth.GameOver,
	SoundMenuMove:  synth.Click,
	SoundMenuOK:    synth.Confirm,
	SoundMenuBack:  synth.Back,
	SoundPause:     synth.Pause,
	SoundCinematic: synth.Cinematic,
}

// renderAll pre-renders every sound to 16-bit stereo LE PCM.
func renderAll() [soundCount][]byte {
	var out [soundCount][]byte
	for s, r := range recipes {
		out[s] = synth.PCM(synth.Render(r, noiseSeed))
	}
	return out
}

// limiter drops repeats of the same sound that arrive too quickly.
type limiter struct {
	gap  time.Duration
	last [soundCount]time.Time
}

func newLimiter(gap time.Duration) *limiter { return &limiter{gap: gap} }

// allow reports whether s may play at now, recording it if so.
func (l *limiter) allow(s Sound, now time.Time) bool {
	if s < 0 || s >= soundCount {
		return false
	}
	if !l.last[s].IsZero() && now.Sub(l.last[s]) < l.gap {
		return false
	}
	l.last[s] = now
	return true
}

var (
	ctxOnce sync.Once
	ctx     *ebaudio.Context
)

// sharedContext returns the process-wide audio context (ebiten allows one).
func sharedContext() *ebaudio.Context {
	ctxOnce.Do(func() { ctx = ebaudio.NewContext(synth.SampleRate) })
	return ctx
}

// Player plays sound effects.
type Player struct {
	ctx  *ebaudio.Context
	bufs [soundCount][]byte
	mu   sync.Mutex
	lim  *limiter
	mus  *musicEngine
	sfx  float64 // user effects volume 0..1, guarded by mu
}

// New creates the audio player and pre-renders every sound.
func New() (*Player, error) {
	c := sharedContext()
	if c.SampleRate() != synth.SampleRate {
		return nil, fmt.Errorf("audio: context sample rate %d, want %d", c.SampleRate(), synth.SampleRate)
	}
	p := &Player{ctx: c, bufs: renderAll(), lim: newLimiter(minGap), mus: newMusicEngine(c), sfx: 1}
	for s := Sound(0); s < soundCount; s++ {
		if len(p.bufs[s]) == 0 {
			return nil, fmt.Errorf("audio: no samples rendered for sound %d", s)
		}
	}
	return p, nil
}

// Play starts s without blocking. Unknown sounds are ignored, as are repeats
// of the same sound within 40 ms.
func (p *Player) Play(s Sound) {
	if p == nil || p.ctx == nil || s < 0 || s >= soundCount {
		return
	}
	p.mu.Lock()
	ok := p.lim.allow(s, time.Now())
	user := p.sfx
	p.mu.Unlock()
	if !ok {
		return
	}
	pl := p.ctx.NewPlayerFromBytes(p.bufs[s])
	pl.SetVolume(gain(masterVolume, user))
	pl.Play()
}

// Theme names a background music track [spec 11]. Tracks are sequenced and
// synthesised in Go, ported from pokesurvivor's music engine.
type Theme int

const (
	ThemeNone  Theme = iota // silence
	ThemeMenu               // title / settings / results
	ThemeMatch              // during a match
	themeCount
)

// gain is a master gain scaled by a user volume; the user volume is clamped
// into 0..1.
func gain(master, user float64) float64 {
	return master * math.Max(0, math.Min(1, user))
}

// SetSFXVolume sets the user effects volume (0..1) on top of the master
// gain. It applies to effects started afterwards and is safe to call
// concurrently with Play.
func (p *Player) SetSFXVolume(v float64) {
	if p == nil {
		return
	}
	p.mu.Lock()
	p.sfx = math.Max(0, math.Min(1, v))
	p.mu.Unlock()
}
