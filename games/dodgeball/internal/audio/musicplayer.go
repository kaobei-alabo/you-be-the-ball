package audio

import (
	"fmt"
	"math"
	"sync"
	"time"

	ebaudio "github.com/hajimehoshi/ebiten/v2/audio"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/audio/music"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/audio/synth"
	"github.com/kaobei-alabo/you-be-the-ball/shell/sound"
)

const (
	// musicVolume is constant and below masterVolume so effects stay on top.
	musicVolume = 0.35
	// crossfade is the length of a theme change.
	crossfade = 500 * time.Millisecond
	// musicSeed makes the pre-rendered drums deterministic.
	musicSeed = 7
)

// themeSong maps a Theme to its song in internal/audio/music.
//
// ThemeMenu is pokesurvivor's calm "village". ThemeMatch is "forest": D minor
// at 122 bpm with a driving bass/kick/snare/hat groove and a 16-bar (about
// 31 s) loop that repeats about once or twice in a 45 s match; it is energetic and
// slightly tense without the manic 164 bpm of "rift" or the short 8-bar
// "volcano" loop that would grate over a whole match.
var themeSong = map[Theme]string{
	ThemeMenu:  "village",
	ThemeMatch: "forest",
}

// loop is a lazily rendered theme loop.
type loop struct {
	once sync.Once
	pcm  []byte
	err  error
}

func (l *loop) get(name string) ([]byte, error) {
	l.once.Do(func() {
		song, ok := music.Lookup(name)
		if !ok {
			l.err = fmt.Errorf("audio: unknown song %q", name)
			return
		}
		samples, err := music.RenderSong(song, musicSeed)
		if err != nil {
			l.err = fmt.Errorf("audio: render %s: %w", name, err)
			return
		}
		l.pcm = synth.PCM(samples)
	})
	return l.pcm, l.err
}

// musicEngine owns the looping, crossfading background track.
type musicEngine struct {
	mixer *music.Mixer
	loops [themeCount]loop

	pl *ebaudio.Player // nil when the stream could not start

	mu      sync.Mutex
	wanted  Theme
	user    float64 // user music volume 0..1
	applied float64 // the gain last set on pl
}

// newMusicEngine starts the (initially silent) music stream and pre-renders
// both themes in background goroutines so New returns immediately.
func newMusicEngine(c *ebaudio.Context) *musicEngine {
	frames := int(crossfade.Seconds() * synth.SampleRate)
	e := &musicEngine{mixer: music.NewMixer(frames), user: 1}
	pl, err := c.NewPlayer(e.mixer)
	if err == nil {
		e.pl = pl
		e.applied = e.gain()
		pl.SetVolume(e.applied)
		pl.Play()
	}
	for t := range themeSong {
		go e.loops[t].get(themeSong[t]) //nolint:errcheck // error surfaces on use
	}
	return e
}

// set switches to t; rendering happens off the caller's goroutine.
func (e *musicEngine) set(t Theme) {
	if t < 0 || t >= themeCount {
		return
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if t == e.wanted {
		return
	}
	e.wanted = t
	if t == ThemeNone {
		e.mixer.Stop()
		return
	}
	go e.start(t)
}

func (e *musicEngine) start(t Theme) {
	pcm, err := e.loops[t].get(themeSong[t])
	if err != nil {
		return // music is optional; the game keeps running without it
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.wanted == t { // not superseded while rendering
		e.mixer.Switch(int(t), pcm)
	}
}

// PlayMusic switches the looping background track, cross-fading (~0.5 s)
// from the current one. ThemeNone fades out; playing the theme that is
// already playing does nothing. It never blocks on rendering and is safe to
// call concurrently with Play.
//
// It also follows the app's music volume, which the player may change in
// the app's settings at any time.
func (p *Player) PlayMusic(t Theme) {
	if p == nil || p.mus == nil {
		return
	}
	p.mus.set(t)
	p.mus.follow()
}

// gain is the music's: the master gain, this game's music volume and the
// app's. Called with mu held, or before the engine is shared.
func (e *musicEngine) gain() float64 { return gain(musicVolume, e.user*sound.Music()) }

// follow sets the gain again if the app's music volume changed.
func (e *musicEngine) follow() {
	e.mu.Lock()
	g := e.gain()
	changed := g != e.applied
	e.applied = g
	e.mu.Unlock()
	if changed && e.pl != nil {
		e.pl.SetVolume(g)
	}
}

// SetMusicVolume sets the user music volume (0..1) on top of the master
// music gain. It takes effect immediately, also while music plays, and is
// safe to call concurrently.
func (p *Player) SetMusicVolume(v float64) {
	if p == nil || p.mus == nil {
		return
	}
	p.mus.setUserVolume(v)
}

func (e *musicEngine) setUserVolume(v float64) {
	e.mu.Lock()
	e.user = math.Max(0, math.Min(1, v))
	g := e.gain()
	e.applied = g
	e.mu.Unlock()
	if e.pl != nil {
		e.pl.SetVolume(g)
	}
}
